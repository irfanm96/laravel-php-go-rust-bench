package main

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"math/rand/v2"
	"net/http"
	"os"
	"reflect"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"
)

type App struct {
	Name    string `json:"name"`
	URL     string `json:"url"`
	version string
}

type Config struct {
	Apps        []App
	Control     string
	Token       string
	Duration    time.Duration
	Warmup      time.Duration
	Concurrency int
	Scenarios   []Scenario
	Out         string
	SkipReset   bool
	HTTP2       bool
	Timeout     time.Duration
	Seed        uint64
}

func newClient(cfg Config) *http.Client {
	transport := &http.Transport{
		Proxy:               http.ProxyFromEnvironment,
		MaxIdleConns:        cfg.Concurrency * 4,
		MaxIdleConnsPerHost: cfg.Concurrency * 2,
		MaxConnsPerHost:     0,
		IdleConnTimeout:     90 * time.Second,
		TLSHandshakeTimeout: 10 * time.Second,
		ForceAttemptHTTP2:   cfg.HTTP2,
	}
	if !cfg.HTTP2 {
		transport.TLSNextProto = map[string]func(string, *tls.Conn) http.RoundTripper{}
	}
	return &http.Client{
		Transport: transport,
		Timeout:   cfg.Timeout,
		// A 409 from Inertia carries a location; never follow redirects silently.
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
}

func send(ctx context.Context, client *http.Client, app App, req Request) (status int, body []byte, err error) {
	r, err := http.NewRequestWithContext(ctx, req.Method, app.URL+req.Path, req.bodyReader())
	if err != nil {
		return 0, nil, err
	}
	r.Header.Set("Accept", "text/html, application/json")
	r.Header.Set("User-Agent", "lbench/1")
	if req.Body != nil {
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("Accept", "application/json")
	}
	if req.Inertia {
		r.Header.Set("X-Inertia", "true")
		r.Header.Set("X-Inertia-Version", app.version)
		r.Header.Set("X-Requested-With", "XMLHttpRequest")
	}
	resp, err := client.Do(r)
	if err != nil {
		return 0, nil, err
	}
	defer resp.Body.Close()
	body, err = io.ReadAll(resp.Body)
	return resp.StatusCode, body, err
}

var pageScript = regexp.MustCompile(`(?s)<script data-page="app" type="application/json">(.*?)</script>`)
var pageAttr = regexp.MustCompile(`data-page="([^"]*)"`)

// inertiaVersion reads the asset version from the app's HTML page (needed for X-Inertia-Version).
func inertiaVersion(client *http.Client, app App) (string, error) {
	status, body, err := send(context.Background(), client, app, Request{Method: http.MethodGet, Path: "/"})
	if err != nil {
		return "", fmt.Errorf("%s: %w", app.Name, err)
	}
	if status != 200 {
		return "", fmt.Errorf("%s: GET / answered %d", app.Name, status)
	}
	raw := ""
	if m := pageScript.FindSubmatch(body); m != nil {
		raw = string(m[1])
	} else if m := pageAttr.FindSubmatch(body); m != nil {
		raw = html.UnescapeString(string(m[1]))
	} else {
		return "", fmt.Errorf("%s: no Inertia page object in GET /", app.Name)
	}
	var page struct {
		Version string `json:"version"`
	}
	if err := json.Unmarshal([]byte(raw), &page); err != nil {
		return "", fmt.Errorf("%s: Inertia page object: %w", app.Name, err)
	}
	return page.Version, nil
}

// reset restores the snapshot through the control app, step by step, seeding it first when it is missing.
func reset(cfg Config, client *http.Client) error {
	var info struct {
		Seeded bool `json:"seeded"`
	}
	req, _ := http.NewRequest(http.MethodGet, cfg.Control+"/bench/info", nil)
	req.Header.Set("X-Bench-Token", cfg.Token)
	req.Header.Set("Accept", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("bench info: %w", err)
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != 200 {
		return fmt.Errorf("bench info: %s/bench/info answered %d (is BENCH_TOKEN right?)", cfg.Control, resp.StatusCode)
	}
	if err := json.Unmarshal(body, &info); err != nil {
		return fmt.Errorf("bench info: %w", err)
	}
	if !info.Seeded {
		fmt.Println("  the snapshot is not seeded yet: generating it (a few minutes, once)")
		if err := steps(cfg, client, "seed"); err != nil {
			return err
		}
	}
	return steps(cfg, client, "reset")
}

// steps calls /bench/<kind>/step until it says done.
func steps(cfg Config, client *http.Client, kind string) error {
	started := time.Now()
	restart := true
	for {
		url := cfg.Control + "/bench/" + kind + "/step"
		if restart {
			url += "?restart=1"
		}
		req, _ := http.NewRequest(http.MethodPost, url, nil)
		req.Header.Set("X-Bench-Token", cfg.Token)
		req.Header.Set("Accept", "application/json")
		long := *client
		long.Timeout = 2 * time.Minute
		resp, err := long.Do(req)
		if err != nil {
			return fmt.Errorf("%s: %w", kind, err)
		}
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		if resp.StatusCode != 200 {
			return fmt.Errorf("%s: %s answered %d: %.200s", kind, url, resp.StatusCode, body)
		}
		var step struct {
			Done     bool    `json:"done"`
			Progress float64 `json:"progress"`
			Step     string  `json:"step"`
		}
		if err := json.Unmarshal(body, &step); err != nil {
			return fmt.Errorf("%s: %w", kind, err)
		}
		fmt.Printf("\r  %s %3.0f%%  %-40s", kind, step.Progress*100, step.Step)
		restart = false
		if step.Done {
			fmt.Printf("\r  %s done in %s%-40s\n", kind, time.Since(started).Round(time.Second), "")
			return nil
		}
	}
}

// check compares the answers of every app to the first one's; differences are listed, not fatal.
func check(cfg Config, client *http.Client) ([]string, error) {
	for i := range cfg.Apps {
		v, err := inertiaVersion(client, cfg.Apps[i])
		if err != nil {
			return nil, err
		}
		cfg.Apps[i].version = v
	}
	var problems []string
	for _, req := range checkRequests {
		var want any
		for i, app := range cfg.Apps {
			status, body, err := send(context.Background(), client, app, req)
			label := fmt.Sprintf("%s %s %s", app.Name, req.Method, req.Path)
			if err != nil {
				problems = append(problems, label+": "+err.Error())
				continue
			}
			if status != req.Expect {
				problems = append(problems, fmt.Sprintf("%s: status %d, want %d", label, status, req.Expect))
				continue
			}
			if status >= 400 {
				continue // error bodies are not compared
			}
			got, err := normalised(body)
			if err != nil {
				problems = append(problems, label+": "+err.Error())
				continue
			}
			if i == 0 {
				want = got
			} else if want != nil && !reflect.DeepEqual(want, got) {
				problems = append(problems, fmt.Sprintf("%s: differs from %s: %s", label, cfg.Apps[0].Name, firstDifference(want, got, "")))
			}
		}
	}
	if len(problems) == 0 {
		fmt.Printf("  check: all %d apps return the same data for %d requests\n", len(cfg.Apps), len(checkRequests))
	} else {
		fmt.Printf("  check: %d differences\n", len(problems))
		for _, p := range problems {
			fmt.Println("   -", p)
		}
	}
	return problems, nil
}

// normalised decodes JSON and drops what legitimately differs between apps (which app, errors, head, version, url;
// key order does not matter once decoded).
func normalised(body []byte) (any, error) {
	var v any
	if err := json.Unmarshal(body, &v); err != nil {
		return nil, fmt.Errorf("not JSON: %.120s", body)
	}
	if m, ok := v.(map[string]any); ok {
		if props, ok := m["props"].(map[string]any); ok {
			delete(props, "app")
			delete(props, "errors")
			delete(props, "head") // Laravel for Go always adds the <title> tags
			m = map[string]any{"component": m["component"], "props": props}
			return m, nil
		}
	}
	return v, nil
}

func firstDifference(a, b any, path string) string {
	switch av := a.(type) {
	case map[string]any:
		bv, ok := b.(map[string]any)
		if !ok {
			return path + ": different types"
		}
		keys := make([]string, 0, len(av))
		for k := range av {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			if !reflect.DeepEqual(av[k], bv[k]) {
				return firstDifference(av[k], bv[k], path+"."+k)
			}
		}
		for k := range bv {
			if _, ok := av[k]; !ok {
				return path + "." + k + ": extra key"
			}
		}
	case []any:
		bv, ok := b.([]any)
		if !ok || len(av) != len(bv) {
			return fmt.Sprintf("%s: list of %d vs %v", path, len(av), lenOf(b))
		}
		for i := range av {
			if !reflect.DeepEqual(av[i], bv[i]) {
				return firstDifference(av[i], bv[i], fmt.Sprintf("%s[%d]", path, i))
			}
		}
	}
	return fmt.Sprintf("%s: %v vs %v", path, short(a), short(b))
}

func lenOf(v any) any {
	if l, ok := v.([]any); ok {
		return len(l)
	}
	return short(v)
}

func short(v any) string {
	s := fmt.Sprint(v)
	if len(s) > 60 {
		return s[:60] + "…"
	}
	return s
}

// sample is one finished request.
type sample struct {
	latency time.Duration
	ok      bool
	status  int
	bytes   int
}

// load runs one scenario against one app for d with n closed-loop clients and returns every sample.
func load(cfg Config, client *http.Client, app App, sc Scenario, d time.Duration, seed uint64) ([]sample, time.Duration, map[string]int) {
	ctx, cancel := context.WithTimeout(context.Background(), d)
	defer cancel()
	results := make([][]sample, cfg.Concurrency)
	errorsSeen := make([]map[string]int, cfg.Concurrency)
	var wg sync.WaitGroup
	started := time.Now()
	for w := 0; w < cfg.Concurrency; w++ {
		wg.Add(1)
		go func(w int) {
			defer wg.Done()
			r := rand.New(rand.NewPCG(seed, uint64(w)))
			local := make([]sample, 0, 4096)
			seen := map[string]int{}
			for ctx.Err() == nil {
				req := sc.Next(r)
				t := time.Now()
				status, body, err := send(ctx, client, app, req)
				lat := time.Since(t)
				if ctx.Err() != nil && err != nil {
					break // cut off by the end of the run: not a real error
				}
				ok := err == nil && status == req.Expect
				if !ok {
					key := fmt.Sprintf("HTTP %d", status)
					if err != nil {
						key = trimError(err)
					}
					seen[key]++
				}
				local = append(local, sample{latency: lat, ok: ok, status: status, bytes: len(body)})
			}
			results[w] = local
			errorsSeen[w] = seen
		}(w)
	}
	wg.Wait()
	elapsed := time.Since(started)
	var all []sample
	errs := map[string]int{}
	for w := range results {
		all = append(all, results[w]...)
		for k, v := range errorsSeen[w] {
			errs[k] += v
		}
	}
	return all, elapsed, errs
}

func trimError(err error) string {
	s := err.Error()
	if errors.Is(err, context.DeadlineExceeded) || strings.Contains(s, "Client.Timeout") {
		return "timeout"
	}
	if i := strings.LastIndex(s, ": "); i >= 0 {
		s = s[i+2:]
	}
	if len(s) > 60 {
		s = s[:60]
	}
	return s
}

// Stats summarise one scenario on one app.
type Stats struct {
	App         string         `json:"app"`
	Scenario    string         `json:"scenario"`
	Requests    int            `json:"requests"`
	Errors      int            `json:"errors"`
	ErrorRate   float64        `json:"error_rate"`
	RPS         float64        `json:"rps"`
	MeanMs      float64        `json:"mean_ms"`
	P50Ms       float64        `json:"p50_ms"`
	P90Ms       float64        `json:"p90_ms"`
	P95Ms       float64        `json:"p95_ms"`
	P99Ms       float64        `json:"p99_ms"`
	MaxMs       float64        `json:"max_ms"`
	AvgBytes    int            `json:"avg_bytes"`
	ErrorKinds  map[string]int `json:"error_kinds,omitempty"`
	DurationSec float64        `json:"duration_sec"`
}

func summarise(app, scenario string, samples []sample, elapsed time.Duration, errs map[string]int) Stats {
	s := Stats{App: app, Scenario: scenario, Requests: len(samples), ErrorKinds: errs, DurationSec: elapsed.Seconds()}
	if len(samples) == 0 {
		return s
	}
	lat := make([]time.Duration, 0, len(samples))
	var sum time.Duration
	var bytes int
	ok := 0
	for _, x := range samples {
		if x.ok {
			ok++
			lat = append(lat, x.latency)
			sum += x.latency
			bytes += x.bytes
		}
	}
	s.Errors = len(samples) - ok
	s.ErrorRate = float64(s.Errors) / float64(len(samples))
	s.RPS = float64(ok) / elapsed.Seconds()
	if ok == 0 {
		return s
	}
	sort.Slice(lat, func(i, j int) bool { return lat[i] < lat[j] })
	ms := func(d time.Duration) float64 { return float64(d.Microseconds()) / 1000 }
	pct := func(p float64) float64 { return ms(lat[min(len(lat)-1, int(p*float64(len(lat))))]) }
	s.MeanMs = ms(sum / time.Duration(ok))
	s.P50Ms, s.P90Ms, s.P95Ms, s.P99Ms = pct(0.50), pct(0.90), pct(0.95), pct(0.99)
	s.MaxMs = ms(lat[len(lat)-1])
	s.AvgBytes = bytes / ok
	return s
}

// Result is everything one run produced (results.json).
type Result struct {
	StartedAt   time.Time `json:"started_at"`
	FinishedAt  time.Time `json:"finished_at"`
	Host        string    `json:"host"`
	GoOS        string    `json:"os"`
	Apps        []App     `json:"apps"`
	Concurrency int       `json:"concurrency"`
	DurationSec float64   `json:"duration_sec"`
	WarmupSec   float64   `json:"warmup_sec"`
	HTTP2       bool      `json:"http2"`
	Seed        uint64    `json:"seed"`
	Check       []string  `json:"check_problems"`
	Resets      []string  `json:"resets"`
	Stats       []Stats   `json:"stats"`
}

func run(cfg Config) error {
	client := newClient(cfg)
	hostname, _ := os.Hostname()
	res := Result{StartedAt: time.Now(), Host: hostname, GoOS: runtime.GOOS + "/" + runtime.GOARCH, Apps: cfg.Apps,
		Concurrency: cfg.Concurrency, DurationSec: cfg.Duration.Seconds(), WarmupSec: cfg.Warmup.Seconds(), HTTP2: cfg.HTTP2, Seed: cfg.Seed}
	total := time.Duration(len(cfg.Apps)) * (cfg.Warmup + time.Duration(len(cfg.Scenarios))*cfg.Duration)
	fmt.Printf("lbench: %d apps × %d scenarios × %s at %d clients (about %s plus resets)\n",
		len(cfg.Apps), len(cfg.Scenarios), cfg.Duration, cfg.Concurrency, total.Round(time.Second))

	if !cfg.SkipReset {
		fmt.Println("\n== correctness check (fresh snapshot)")
		if err := reset(cfg, client); err != nil {
			return err
		}
	}
	problems, err := check(cfg, client)
	if err != nil {
		return err
	}
	res.Check = problems

	for i := range cfg.Apps {
		app := cfg.Apps[i]
		fmt.Printf("\n== %s  %s\n", app.Name, app.URL)
		if !cfg.SkipReset {
			t := time.Now()
			if err := reset(cfg, client); err != nil {
				return err
			}
			res.Resets = append(res.Resets, fmt.Sprintf("%s: %s", app.Name, time.Since(t).Round(time.Second)))
		}
		if v, err := inertiaVersion(client, app); err == nil {
			app.version = v
		} else {
			return err
		}
		if cfg.Warmup > 0 {
			fmt.Printf("  warm-up %s…\n", cfg.Warmup)
			load(cfg, client, app, scenarioByName("mixed"), cfg.Warmup, cfg.Seed+1000)
		}
		for _, sc := range cfg.Scenarios {
			samples, elapsed, errs := load(cfg, client, app, sc, cfg.Duration, cfg.Seed)
			st := summarise(app.Name, sc.Name, samples, elapsed, errs)
			res.Stats = append(res.Stats, st)
			fmt.Printf("  %-13s %8.1f req/s   p50 %7.1f ms   p95 %7.1f ms   p99 %7.1f ms   errors %d\n",
				sc.Name, st.RPS, st.P50Ms, st.P95Ms, st.P99Ms, st.Errors)
			client.CloseIdleConnections()
			time.Sleep(2 * time.Second) // let the server settle between scenarios
		}
	}
	res.FinishedAt = time.Now()
	dir, err := writeReport(cfg, res)
	if err != nil {
		return err
	}
	fmt.Printf("\nReport: %s/report.md, %s/report.html, raw numbers in %s/results.json\n", dir, dir, dir)
	return nil
}
