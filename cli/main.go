// lbench: load tests the three laravel-php-go-rust-bench applications one after another and writes a comparison report.
//
//	lbench run   --app php=https://… --app go=https://… --app rust=https://… --control https://… --token …
//	lbench check (same flags): only the correctness check (do all apps return the same data?)
//	lbench reset --control https://… --token …: copy the snapshot back into the live tables
//
// See ../README.md for the flags and what is measured.
package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"
)

type appFlag []App

func (a *appFlag) String() string { return fmt.Sprint(*a) }

func (a *appFlag) Set(v string) error {
	name, url, ok := strings.Cut(v, "=")
	if !ok || name == "" || !strings.HasPrefix(url, "http") {
		return errors.New("use name=https://host (for example php=https://bench-php.example.com)")
	}
	*a = append(*a, App{Name: name, URL: strings.TrimRight(url, "/")})
	return nil
}

func usage() {
	fmt.Fprint(os.Stderr, `lbench: benchmark the laravel-php-go-rust-bench applications

Usage:
  lbench run   [flags]   reset → check → warm up → every scenario, for each app in turn; writes a report
  lbench check [flags]   only check that all apps answer the same data
  lbench reset [flags]   only restore the seeded snapshot into the live tables

Flags (also from the environment: BENCH_APPS="php=…,go=…,rust=…", BENCH_CONTROL, BENCH_TOKEN):
`)
	flag.PrintDefaults()
}

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	command := os.Args[1]
	fs := flag.NewFlagSet(command, flag.ExitOnError)
	var apps appFlag
	fs.Var(&apps, "app", "an application to test, name=URL (repeat; order = run order)")
	control := fs.String("control", os.Getenv("BENCH_CONTROL"), "base URL of the app serving /bench/* (the PHP app)")
	token := fs.String("token", os.Getenv("BENCH_TOKEN"), "the BENCH_TOKEN of the control app")
	duration := fs.Duration("duration", 30*time.Second, "how long each scenario runs per app")
	warmup := fs.Duration("warmup", 15*time.Second, "mixed traffic before measuring, per app (not recorded)")
	concurrency := fs.Int("concurrency", 32, "concurrent clients (closed loop: each sends its next request when the last one answers)")
	scenarios := fs.String("scenarios", "all", "comma-separated scenario names, or all ("+strings.Join(scenarioNames(), ",")+")")
	out := fs.String("out", "results", "directory for the report (a timestamped folder is created inside)")
	skipReset := fs.Bool("skip-reset", false, "do not restore the snapshot before each app (not comparable!)")
	http2 := fs.Bool("http2", false, "allow HTTP/2 (default: HTTP/1.1 with keep-alive, one connection per client)")
	timeout := fs.Duration("timeout", 30*time.Second, "per-request timeout (a timeout counts as an error)")
	seed := fs.Uint64("seed", 42, "seed for the request mix (the same seed = the same requests for every app)")
	fs.Usage = usage
	if err := fs.Parse(os.Args[2:]); err != nil {
		os.Exit(2)
	}
	if len(apps) == 0 {
		for _, pair := range strings.Split(os.Getenv("BENCH_APPS"), ",") {
			if strings.TrimSpace(pair) != "" {
				if err := apps.Set(strings.TrimSpace(pair)); err != nil {
					fail(err)
				}
			}
		}
	}

	cfg := Config{
		Apps: apps, Control: strings.TrimRight(*control, "/"), Token: *token, Duration: *duration, Warmup: *warmup,
		Concurrency: *concurrency, Out: *out, SkipReset: *skipReset, HTTP2: *http2, Timeout: *timeout, Seed: *seed,
	}
	selected, err := pickScenarios(*scenarios)
	if err != nil {
		fail(err)
	}
	cfg.Scenarios = selected

	switch command {
	case "run":
		need(len(cfg.Apps) > 0, "give at least one --app name=URL")
		need(cfg.SkipReset || (cfg.Control != "" && cfg.Token != ""), "--control and --token are needed to reset the database (or --skip-reset)")
		err = run(cfg)
	case "check":
		need(len(cfg.Apps) > 0, "give at least one --app name=URL")
		_, err = check(cfg, newClient(cfg))
	case "reset":
		need(cfg.Control != "" && cfg.Token != "", "--control and --token are needed")
		err = reset(cfg, newClient(cfg))
	default:
		usage()
		os.Exit(2)
	}
	if err != nil {
		fail(err)
	}
}

func need(ok bool, message string) {
	if !ok {
		fail(errors.New(message))
	}
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "lbench:", err)
	os.Exit(1)
}
