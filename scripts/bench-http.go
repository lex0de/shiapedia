// Shiapedia - Developed by lex0de (lex0de@tuta.com)
// shiapedia/scripts/bench-http.go

// Command bench-http measures a bounded, private loopback workload.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

type route struct{ name, path string }

var workload = []route{
	{"home", "/"}, {"coverage", "/evidence"}, {"quran-reference", "/evidence?q=112%3A1-4"},
	{"verse", "/quran/112/1"}, {"arabic", "/evidence?q=" + url.QueryEscape("العقيدة")},
	{"common-arabic", "/evidence?q=" + url.QueryEscape("الله")},
	{"english", "/evidence?q=the+heavens+and+the+earth"}, {"exact", "/evidence?mode=exact&q=the+heavens"},
	{"expanded", "/evidence?mode=expanded&q=tawheed"}, {"books", "/evidence?corpus=book&q=" + url.QueryEscape("الله")},
	{"external", "/evidence?q=Sistani&availability=external&source=sistani-official"}, {"topics", "/topics/tawhid"}, {"dossiers", "/research"},
	{"pagination", "/evidence?q=" + url.QueryEscape("من")},
}

type bench struct {
	client *http.Client
	base   string
}

func main() {
	log.SetFlags(0)
	binary := flag.String("binary", "", "path of application executable")
	dir := flag.String("data-dir", "", "private qualification library")
	manifest := flag.String("manifest", "", "optional pinned source manifest for controlled inventory comparisons")
	rows := flag.Int("samples", 112, "requests per worker group and repetition")
	repeats := flag.Int("repeats", 3, "independent repetitions per worker group")
	levels := flag.String("readers", "1,2,4,8,16", "comma-separated reader counts")
	port := flag.String("port", "18667", "unused IPv4 loopback port")
	citation := flag.String("citation", "", "optional exact book citation ID")
	dossier := flag.String("dossier", "", "optional synthetic published dossier slug")
	smoke := flag.Bool("smoke", false, "verify isolated synthetic HTTP service and exit")
	synthetic := flag.Bool("synthetic", false, "use the multilingual development-fixture query set")
	flag.Parse()
	if flag.NArg() != 0 || *binary == "" || *dir == "" || *rows < len(workload) || *rows > 10000 || *repeats < 1 || *repeats > 10 {
		log.Fatal("supply --binary and --data-dir, with 14–10000 requests and 1–10 repetitions")
	}
	root, err := filepath.EvalSymlinks(*dir)
	if err != nil {
		log.Fatal(err)
	}
	root, err = filepath.Abs(root)
	if err != nil {
		log.Fatal(err)
	}
	home, err := os.UserHomeDir()
	if err != nil {
		log.Fatal(err)
	}
	for _, name := range []string{"shiapedia-production", "salafipedia-production"} {
		if expected, err := filepath.EvalSymlinks(filepath.Join(home, ".local/share", name)); err == nil && root == expected {
			log.Fatal("use a private qualification restore; production libraries are excluded")
		}
	}
	p, err := strconv.Atoi(*port)
	if err != nil || p < 1024 || p > 65535 {
		log.Fatal("choose an unprivileged loopback port")
	}
	workers := []int{}
	for value := range strings.SplitSeq(*levels, ",") {
		n, err := strconv.Atoi(value)
		if err != nil || n < 1 || n > 16 {
			log.Fatal("each reader count must be 1–16")
		}
		workers = append(workers, n)
	}
	if len(workers) > 5 {
		log.Fatal("choose at most five reader levels")
	}
	if *synthetic {
		queries := map[string]string{
			"arabic":        "/evidence?q=" + url.QueryEscape("مكتبة"),
			"common-arabic": "/evidence?q=" + url.QueryEscape("بطاقة"),
			"english":       "/evidence?q=blue+notebook",
			"exact":         "/evidence?mode=exact&q=blue+notebook",
			"books":         "/evidence?corpus=book&q=card",
			"pagination":    "/evidence?corpus=book&q=card",
		}
		for i := range workload {
			if path := queries[workload[i].name]; path != "" {
				workload[i].path = path
			}
		}
	}
	if *citation != "" {
		workload = append(workload, route{"exact-book-context", "/citations/" + url.PathEscape(*citation)})
	}
	if *dossier != "" {
		workload = append(workload, route{"synthetic-dossier", "/refutations/" + url.PathEscape(*dossier)})
	}
	if err := run(*binary, root, *manifest, *port, workers, *rows, *repeats, *smoke); err != nil {
		log.Fatal(err)
	}
}

func run(binary, dir, manifest, port string, workers []int, samples, repeats int, smoke bool) (retErr error) {
	address := net.JoinHostPort("127.0.0.1", port)
	base := "http://" + address
	listen, err := net.Listen("tcp4", address)
	if err != nil {
		return fmt.Errorf("benchmark port: %w", err)
	}
	if err := listen.Close(); err != nil {
		return err
	}
	info, err := os.Stat(filepath.Join(dir, "library.sqlite"))
	if err != nil {
		return err
	}
	version, err := exec.Command(binary, "--version").Output()
	if err != nil {
		return err
	}
	fmt.Printf("version=%s host=%s/%s harness=%s database_bytes=%d workers=%v samples=%d repeats=%d server_timeout=5s\n",
		strings.TrimSpace(string(version)), runtime.GOOS, runtime.GOARCH, runtime.Version(), info.Size(), workers, samples, repeats)
	cmd := exec.Command(binary, "serve", "--data-dir", dir, "--listen", address, "--base-url", base, "--timeout", "5s")
	if manifest != "" {
		cmd.Args = append(cmd.Args, "--manifest", manifest)
	}
	cmd.Stdout, cmd.Stderr = os.Stderr, os.Stderr
	started := time.Now()
	if err := cmd.Start(); err != nil {
		return err
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	defer func() {
		signalErr := cmd.Process.Signal(syscall.SIGTERM)
		select {
		case err := <-done:
			retErr = errors.Join(retErr, err)
		case <-time.After(15 * time.Second):
			retErr = errors.Join(retErr, fmt.Errorf("benchmark server shutdown timed out"), cmd.Process.Kill(), <-done)
		}
		if signalErr != nil && !errors.Is(signalErr, os.ErrProcessDone) {
			retErr = errors.Join(retErr, signalErr)
		}
		if state := cmd.ProcessState; state != nil {
			rusage, _ := state.SysUsage().(*syscall.Rusage)
			fmt.Printf("server_cpu_user=%s server_cpu_system=%s peak_rss_KiB=%d\n", state.UserTime(), state.SystemTime(), rusage.Maxrss)
		}
	}()
	httpClient := &http.Client{Timeout: 8 * time.Second, Transport: &http.Transport{MaxIdleConnsPerHost: 16},
		CheckRedirect: func(r *http.Request, _ []*http.Request) error {
			if r.URL.Scheme != "http" || r.URL.Host != address {
				return fmt.Errorf("unexpected non-loopback redirect")
			}
			return nil
		}}
	defer httpClient.CloseIdleConnections()
	b := bench{httpClient, base}
	until := time.Now().Add(5 * time.Minute)
startup:
	for {
		select {
		case err := <-done:
			done <- err
			return fmt.Errorf("benchmark server exited during startup: %v", err)
		default:
		}
		if _, err := b.request(context.Background(), "/readyz"); err == nil {
			break startup
		}
		if time.Now().After(until) {
			return fmt.Errorf("benchmark server did not become ready")
		}
		time.Sleep(20 * time.Millisecond)
	}
	fmt.Printf("process_start_to_ready_ms=%.2f\n", ms(time.Since(started)))
	if smoke {
		return b.smoke()
	}
	for i := range workload {
		r := &workload[i]
		t0 := time.Now()
		body, err := b.request(context.Background(), r.path)
		if err != nil {
			return fmt.Errorf("first request %s: %w", r.name, err)
		}
		fmt.Printf("first name=%s ms=%.2f\n", r.name, ms(time.Since(t0)))
		if r.name == "pagination" {
			at := strings.Index(body, "cursor=")
			if at < 0 {
				return fmt.Errorf("pagination workload has no next page")
			}
			token, _, _ := strings.Cut(body[at+7:], "\"")
			token, _, _ = strings.Cut(token, "&")
			if token == "" {
				return fmt.Errorf("pagination workload returned an empty cursor")
			}
			r.path += "&cursor=" + url.QueryEscape(token)
		}
	}
	for range 2 {
		for _, r := range workload {
			if _, err := b.request(context.Background(), r.path); err != nil {
				return err
			}
		}
	}
	cancelCtx, cancel := context.WithCancel(context.Background())
	cancel()
	_, cancelErr := b.request(cancelCtx, workload[4].path)
	limitCtx, limit := context.WithTimeout(context.Background(), time.Nanosecond)
	defer limit()
	_, timeoutErr := b.request(limitCtx, workload[4].path)
	fmt.Printf("client_cancelled=%t client_deadline=%t warmup=%d\n", errors.Is(cancelErr, context.Canceled), errors.Is(timeoutErr, context.DeadlineExceeded), 2*len(workload))
	var failed int
	for _, n := range workers {
		for repetition := 1; repetition <= repeats; repetition++ {
			failed += b.batch(n, samples, repetition)
		}
	}
	if failed != 0 {
		return fmt.Errorf("%d measured HTTP errors", failed)
	}
	return nil
}

func (b bench) request(ctx context.Context, path string) (string, error) {
	r, err := http.NewRequestWithContext(ctx, http.MethodGet, b.base+path, nil)
	if err != nil {
		return "", err
	}
	resp, err := b.client.Do(r)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return "", fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, (8<<20)+1))
	if len(data) > 8<<20 {
		return "", fmt.Errorf("response exceeded 8 MiB")
	}
	return string(data), err
}

func (b bench) smoke() error {
	for _, check := range []struct{ path, marker string }{
		{"/healthz", "ok\n"}, {"/readyz", "ready\n"},
		{"/library", "Synthetic"},
		{"/evidence?q=blue+notebook", "blue notebook"},
		{"/evidence?q=" + url.QueryEscape("مكتبة"), "مَكْتَبَةٌ"},
		{"/books/synthetic-workbook", "SYNTHETIC"},
		{"/research", "Research and Comparative Theology"},
		{"/refutations", "Research and Comparative Theology"},
	} {
		body, err := b.request(context.Background(), check.path)
		if err != nil || !strings.Contains(body, check.marker) {
			return fmt.Errorf("synthetic smoke at %s: expected content unavailable (%v)", check.path, err)
		}
	}
	fmt.Println("synthetic loopback HTTP smoke passed")
	return nil
}

func (b bench) batch(workers, count, repetition int) int {
	logs := make([]time.Duration, count)
	errs := make([]error, count)
	var group sync.WaitGroup
	t0 := time.Now()
	for worker := range workers {
		group.Go(func() {
			for i := worker; i < count; i += workers {
				start := time.Now()
				_, errs[i] = b.request(context.Background(), workload[i%len(workload)].path)
				logs[i] = time.Since(start)
			}
		})
	}
	group.Wait()
	elapsed := time.Since(t0)
	failed := 0
	for i, err := range errs {
		if err != nil {
			failed++
			fmt.Printf("http_error readers=%d route=%s err=%q\n", workers, workload[i%len(workload)].name, err)
		}
	}
	for j, route := range workload {
		var times []time.Duration
		for i := j; i < count; i += len(workload) {
			if errs[i] == nil {
				times = append(times, logs[i])
			}
		}
		stats(route.name, workers, repetition, times, 0, 0)
	}
	var successful []time.Duration
	for i, t := range logs {
		if errs[i] == nil {
			successful = append(successful, t)
		}
	}
	stats("mixed", workers, repetition, successful, failed, elapsed)
	return failed
}

func stats(name string, workers, repetition int, times []time.Duration, failed int, elapsed time.Duration) {
	if len(times) == 0 {
		return
	}
	slices.Sort(times)
	p := func(percent int) float64 { return ms(times[(percent*len(times)+99)/100-1]) }
	var rate float64
	if elapsed > 0 {
		rate = float64(len(times)) / elapsed.Seconds()
	}
	fmt.Printf("warm name=%s readers=%d repeat=%d n=%d errors=%d median_ms=%.2f p95_ms=%.2f p99_ms=%.2f max_ms=%.2f requests_per_s=%.2f\n",
		name, workers, repetition, len(times), failed, p(50), p(95), p(99), p(100), rate)
}

func ms(d time.Duration) float64 { return float64(d) / float64(time.Millisecond) }
