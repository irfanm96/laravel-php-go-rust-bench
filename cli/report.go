package main

import (
	"encoding/json"
	"fmt"
	"html/template"
	"math"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func writeReport(cfg Config, res Result) (string, error) {
	dir := filepath.Join(cfg.Out, res.StartedAt.Format("2006-01-02_15-04-05"))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	raw, _ := json.MarshalIndent(res, "", "  ")
	if err := os.WriteFile(filepath.Join(dir, "results.json"), raw, 0o644); err != nil {
		return "", err
	}
	if err := os.WriteFile(filepath.Join(dir, "report.md"), []byte(markdown(cfg, res)), 0o644); err != nil {
		return "", err
	}
	f, err := os.Create(filepath.Join(dir, "report.html"))
	if err != nil {
		return "", err
	}
	defer f.Close()
	return dir, reportPage.Execute(f, view(cfg, res))
}

func statFor(res Result, app, scenario string) (Stats, bool) {
	for _, s := range res.Stats {
		if s.App == app && s.Scenario == scenario {
			return s, true
		}
	}
	return Stats{}, false
}

// overall: the geometric mean over scenarios of each app's throughput relative to the first app.
func overall(cfg Config, res Result) map[string]float64 {
	out := map[string]float64{}
	base := cfg.Apps[0].Name
	for _, app := range cfg.Apps {
		sum, n := 0.0, 0
		for _, sc := range cfg.Scenarios {
			a, ok1 := statFor(res, app.Name, sc.Name)
			b, ok2 := statFor(res, base, sc.Name)
			if ok1 && ok2 && a.RPS > 0 && b.RPS > 0 {
				sum += math.Log(a.RPS / b.RPS)
				n++
			}
		}
		if n > 0 {
			out[app.Name] = math.Exp(sum / float64(n))
		}
	}
	return out
}

func markdown(cfg Config, res Result) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# laravel-php-go-rust-bench results\n\n")
	fmt.Fprintf(&b, "%s · %d concurrent clients · %s per scenario · %s warm-up · HTTP/%s · from %s (%s)\n\n",
		res.StartedAt.Format("2006-01-02 15:04 MST"), res.Concurrency, time.Duration(res.DurationSec*float64(time.Second)),
		time.Duration(res.WarmupSec*float64(time.Second)), map[bool]string{true: "2", false: "1.1"}[res.HTTP2], res.Host, res.GoOS)
	for _, app := range cfg.Apps {
		fmt.Fprintf(&b, "- **%s**: %s\n", app.Name, app.URL)
	}
	fmt.Fprintf(&b, "\nThe database was restored from the same snapshot before each app (%s).\n", strings.Join(res.Resets, ", "))
	if len(res.Check) == 0 {
		fmt.Fprintf(&b, "Correctness check: every app returned the same data.\n")
	} else {
		fmt.Fprintf(&b, "\n**Correctness check: %d differences** (results may not be comparable):\n\n", len(res.Check))
		for _, p := range res.Check {
			fmt.Fprintf(&b, "- %s\n", p)
		}
	}
	fmt.Fprintf(&b, "\n## Overall\n\nThroughput relative to %s (geometric mean over scenarios):\n\n", cfg.Apps[0].Name)
	ov := overall(cfg, res)
	for _, app := range cfg.Apps {
		fmt.Fprintf(&b, "- **%s**: %.2f×\n", app.Name, ov[app.Name])
	}
	fmt.Fprintf(&b, "\n## Requests per second (higher is better)\n\n| Scenario |")
	for _, app := range cfg.Apps {
		fmt.Fprintf(&b, " %s |", app.Name)
	}
	fmt.Fprintf(&b, "\n|---|%s\n", strings.Repeat("---:|", len(cfg.Apps)))
	for _, sc := range cfg.Scenarios {
		best := 0.0
		for _, app := range cfg.Apps {
			if s, ok := statFor(res, app.Name, sc.Name); ok && s.RPS > best {
				best = s.RPS
			}
		}
		fmt.Fprintf(&b, "| %s |", sc.Name)
		for _, app := range cfg.Apps {
			s, _ := statFor(res, app.Name, sc.Name)
			mark := ""
			if s.RPS == best && best > 0 {
				mark = " 🏆"
			}
			fmt.Fprintf(&b, " %.1f%s |", s.RPS, mark)
		}
		fmt.Fprintln(&b)
	}
	fmt.Fprintf(&b, "\n## Latency, milliseconds (p50 / p95 / p99, lower is better)\n\n| Scenario |")
	for _, app := range cfg.Apps {
		fmt.Fprintf(&b, " %s |", app.Name)
	}
	fmt.Fprintf(&b, "\n|---|%s\n", strings.Repeat("---:|", len(cfg.Apps)))
	for _, sc := range cfg.Scenarios {
		fmt.Fprintf(&b, "| %s |", sc.Name)
		for _, app := range cfg.Apps {
			s, _ := statFor(res, app.Name, sc.Name)
			fmt.Fprintf(&b, " %.1f / %.1f / %.1f |", s.P50Ms, s.P95Ms, s.P99Ms)
		}
		fmt.Fprintln(&b)
	}
	fmt.Fprintf(&b, "\n## Errors\n\n")
	any := false
	for _, s := range res.Stats {
		if s.Errors > 0 {
			any = true
			fmt.Fprintf(&b, "- %s / %s: %d of %d (%.1f%%) %v\n", s.App, s.Scenario, s.Errors, s.Requests, s.ErrorRate*100, s.ErrorKinds)
		}
	}
	if !any {
		fmt.Fprintf(&b, "None.\n")
	}
	fmt.Fprintf(&b, "\n## Scenarios\n\n")
	for _, sc := range cfg.Scenarios {
		fmt.Fprintf(&b, "- **%s**: %s\n", sc.Name, sc.Description)
	}
	fmt.Fprintf(&b, "\nLatency is measured by the client and includes the network: compare apps with each other, and read `up` as the floor.\n")
	return b.String()
}

type bar struct {
	App   string
	Value float64
	Label string
	Width float64
	Color string
	Best  bool
}

type row struct {
	Scenario    string
	Description string
	RPS         []bar
	P95         []bar
	Stats       []Stats
}

var colors = []string{"#7c3aed", "#0891b2", "#ea580c", "#16a34a", "#db2777"}

func view(cfg Config, res Result) map[string]any {
	var rows []row
	for _, sc := range cfg.Scenarios {
		r := row{Scenario: sc.Name, Description: sc.Description}
		maxRPS, maxP95, bestRPS, bestP95 := 0.0, 0.0, 0.0, math.MaxFloat64
		for _, app := range cfg.Apps {
			s, _ := statFor(res, app.Name, sc.Name)
			r.Stats = append(r.Stats, s)
			maxRPS, maxP95 = math.Max(maxRPS, s.RPS), math.Max(maxP95, s.P95Ms)
			bestRPS = math.Max(bestRPS, s.RPS)
			if s.P95Ms > 0 {
				bestP95 = math.Min(bestP95, s.P95Ms)
			}
		}
		for i, s := range r.Stats {
			c := colors[i%len(colors)]
			r.RPS = append(r.RPS, bar{s.App, s.RPS, fmt.Sprintf("%.0f req/s", s.RPS), pctOf(s.RPS, maxRPS), c, s.RPS == bestRPS})
			r.P95 = append(r.P95, bar{s.App, s.P95Ms, fmt.Sprintf("%.1f ms", s.P95Ms), pctOf(s.P95Ms, maxP95), c, s.P95Ms == bestP95})
		}
		rows = append(rows, r)
	}
	ov := overall(cfg, res)
	var summary []bar
	maxOv := 0.0
	for _, v := range ov {
		maxOv = math.Max(maxOv, v)
	}
	for i, app := range cfg.Apps {
		summary = append(summary, bar{app.Name, ov[app.Name], fmt.Sprintf("%.2f×", ov[app.Name]), pctOf(ov[app.Name], maxOv), colors[i%len(colors)], ov[app.Name] == maxOv})
	}
	return map[string]any{"Res": res, "Rows": rows, "Summary": summary, "Base": cfg.Apps[0].Name, "Apps": cfg.Apps,
		"Started": res.StartedAt.Format("2006-01-02 15:04 MST"), "HTTP": map[bool]string{true: "2", false: "1.1"}[res.HTTP2]}
}

func pctOf(v, max float64) float64 {
	if max <= 0 {
		return 0
	}
	return math.Max(1, v/max*100)
}

var reportPage = template.Must(template.New("report").Parse(`<!DOCTYPE html>
<html lang="en"><head><meta charset="utf-8"><title>laravel-php-go-rust-bench · {{.Started}}</title>
<style>
body{font-family:ui-sans-serif,system-ui,sans-serif;color:#111827;background:#f8fafc;margin:0}
main{max-width:72rem;margin:0 auto;padding:2rem}
h1{margin:0 0 .25rem}.muted{color:#6b7280}.card{background:#fff;border-radius:.75rem;padding:1.25rem;margin:1rem 0;box-shadow:0 1px 2px rgb(0 0 0/.06)}
.grid{display:grid;grid-template-columns:1fr 1fr;gap:1.5rem}.bar{display:flex;align-items:center;gap:.5rem;margin:.3rem 0;font-size:.85rem}
.bar .name{width:3.5rem}.bar .track{flex:1;background:#f1f5f9;border-radius:.25rem}.bar .fill{height:1.1rem;border-radius:.25rem}
.bar .val{width:6.5rem;text-align:right;font-variant-numeric:tabular-nums}.best{font-weight:600}
table{width:100%;border-collapse:collapse;font-size:.8rem;margin-top:.75rem}th,td{padding:.3rem .5rem;border-bottom:1px solid #e5e7eb;text-align:right}
th:first-child,td:first-child{text-align:left}.warn{background:#fef3c7;border-radius:.5rem;padding:.75rem}
</style></head><body><main>
<h1>laravel-php-go-rust-bench</h1>
<p class="muted">{{.Started}} · {{.Res.Concurrency}} concurrent clients · {{.Res.DurationSec}}s per scenario · {{.Res.WarmupSec}}s warm-up · HTTP/{{.HTTP}} · from {{.Res.Host}} ({{.Res.GoOS}})</p>
<p>{{range .Apps}}<strong>{{.Name}}</strong> <span class="muted">{{.URL}}</span> &nbsp; {{end}}</p>
{{if .Res.Check}}<div class="warn"><strong>Correctness check: {{len .Res.Check}} differences</strong> (results may not be comparable)<ul>{{range .Res.Check}}<li>{{.}}</li>{{end}}</ul></div>
{{else}}<p>✅ Correctness check: every app returned the same data. Database restored from the same snapshot before each app ({{range $i, $r := .Res.Resets}}{{if $i}}, {{end}}{{$r}}{{end}}).</p>{{end}}
<div class="card"><h2>Overall throughput</h2><p class="muted">Geometric mean over scenarios, relative to {{.Base}}.</p>
{{range .Summary}}<div class="bar"><span class="name">{{.App}}</span><span class="track"><div class="fill" style="width:{{.Width}}%;background:{{.Color}}"></div></span><span class="val{{if .Best}} best{{end}}">{{.Label}}</span></div>{{end}}</div>
{{range .Rows}}<div class="card"><h3>{{.Scenario}}</h3><p class="muted">{{.Description}}</p>
<div class="grid"><div><strong>Requests per second</strong> <span class="muted">higher is better</span>
{{range .RPS}}<div class="bar"><span class="name">{{.App}}</span><span class="track"><div class="fill" style="width:{{.Width}}%;background:{{.Color}}"></div></span><span class="val{{if .Best}} best{{end}}">{{.Label}}</span></div>{{end}}</div>
<div><strong>p95 latency</strong> <span class="muted">lower is better</span>
{{range .P95}}<div class="bar"><span class="name">{{.App}}</span><span class="track"><div class="fill" style="width:{{.Width}}%;background:{{.Color}}"></div></span><span class="val{{if .Best}} best{{end}}">{{.Label}}</span></div>{{end}}</div></div>
<table><tr><th>app</th><th>requests</th><th>errors</th><th>req/s</th><th>mean</th><th>p50</th><th>p90</th><th>p95</th><th>p99</th><th>max</th><th>avg size</th></tr>
{{range .Stats}}<tr><td>{{.App}}</td><td>{{.Requests}}</td><td>{{.Errors}}</td><td>{{printf "%.1f" .RPS}}</td><td>{{printf "%.1f" .MeanMs}}</td><td>{{printf "%.1f" .P50Ms}}</td><td>{{printf "%.1f" .P90Ms}}</td><td>{{printf "%.1f" .P95Ms}}</td><td>{{printf "%.1f" .P99Ms}}</td><td>{{printf "%.1f" .MaxMs}}</td><td>{{.AvgBytes}} B</td></tr>{{end}}
</table></div>{{end}}
<p class="muted">Latency is measured by the client and includes the network: compare apps with each other, and read "up" as the floor. Times in milliseconds.</p>
</main></body></html>`))
