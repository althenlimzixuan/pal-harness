package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
)

// measure loads pages in the installed Chrome or Edge, headless, and reports
// sideways overflow and element boxes at given widths, so a render check needs
// no Node or Playwright in the project.
//
// Headless Chrome will not make a window narrower than 500 px, so the pages
// are loaded in iframes of the exact width (media queries follow the frame).
// The frames must be same-origin with the page that reads them: the command
// serves its own page on 127.0.0.1 and proxies every other path to the URLs'
// origin. The page posts its results back to the proxy.

const (
	measurePagePath   = "/__pal-measure/"
	measureResultPath = "/__pal-measure/result"
	measureMaxFor     = 10 * time.Minute
)

type measureConfig struct {
	Paths   []string `json:"paths"`
	Widths  []int    `json:"widths"`
	Height  int      `json:"height"`
	Selects []string `json:"selects"`
	Texts   []string `json:"texts"`
}

type measureOut struct {
	Sel   string `json:"sel"`
	Right int    `json:"right"`
}

type measureBox struct {
	Sel string `json:"sel"`
	N   int    `json:"n"`
	X   int    `json:"x"`
	Y   int    `json:"y"`
	W   int    `json:"w"`
	H   int    `json:"h"`
	Gap int    `json:"gap"`
	Err string `json:"err"`
}

type measureResult struct {
	Path        string       `json:"path"`
	Width       int          `json:"width"`
	ScrollWidth int          `json:"scrollWidth"`
	ClientWidth int          `json:"clientWidth"`
	Out         []measureOut `json:"out"`
	Boxes       []measureBox `json:"boxes"`
	Missing     []string     `json:"missing"` // --text words the page does not show
	Error       string       `json:"error"`
}

type stringList []string

func (s *stringList) String() string     { return strings.Join(*s, ",") }
func (s *stringList) Set(v string) error { *s = append(*s, v); return nil }

var errNoBrowser = errors.New("no Chrome or Edge found; pass --browser <path> or set PAL_BROWSER")

// findBrowser is the browser to run: --browser, else PAL_BROWSER, else Chrome,
// then Edge, at their usual paths. Tests replace it.
var findBrowser = func(flagPath string) (string, error) {
	for _, p := range []struct{ from, path string }{{"--browser", flagPath}, {"PAL_BROWSER", os.Getenv("PAL_BROWSER")}} {
		if p.path == "" {
			continue
		}
		if info, err := os.Stat(p.path); err != nil || info.IsDir() {
			return "", fmt.Errorf("%s %s: no such file", p.from, p.path)
		}
		return p.path, nil
	}
	var paths []string
	switch runtime.GOOS {
	case "windows":
		for _, root := range []string{os.Getenv("ProgramFiles"), os.Getenv("ProgramFiles(x86)"), os.Getenv("LocalAppData")} {
			if root != "" {
				paths = append(paths, filepath.Join(root, "Google", "Chrome", "Application", "chrome.exe"))
			}
		}
		for _, root := range []string{os.Getenv("ProgramFiles(x86)"), os.Getenv("ProgramFiles")} {
			if root != "" {
				paths = append(paths, filepath.Join(root, "Microsoft", "Edge", "Application", "msedge.exe"))
			}
		}
	case "darwin":
		paths = []string{
			"/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
			"/Applications/Microsoft Edge.app/Contents/MacOS/Microsoft Edge",
			"/Applications/Chromium.app/Contents/MacOS/Chromium",
		}
	default:
		for _, name := range []string{"google-chrome", "google-chrome-stable", "chromium", "chromium-browser", "microsoft-edge", "microsoft-edge-stable"} {
			if p, err := exec.LookPath(name); err == nil {
				paths = append(paths, p)
			}
		}
	}
	for _, p := range paths {
		if info, err := os.Stat(p); err == nil && !info.IsDir() {
			return p, nil
		}
	}
	return "", errNoBrowser
}

// runMeasure: 0 no sideways overflow, 1 overflow or a --select not found, 2
// usage, no browser, a URL that does not answer 2xx, or the timeout.
func runMeasure(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("measure", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	widthsArg := fs.String("widths", "320,360,768,1280", "")
	height := fs.Int("height", 800, "")
	browserArg := fs.String("browser", "", "")
	timeout := fs.Duration("timeout", 30*time.Second, "")
	var selects stringList
	fs.Var(&selects, "select", "")
	var texts stringList
	fs.Var(&texts, "text", "")
	if err := fs.Parse(args); err != nil {
		return usageErr(stderr, "measure: "+err.Error())
	}
	if fs.NArg() == 0 {
		return usageErr(stderr, "measure takes one or more http or https URLs")
	}
	var widths []int
	for _, w := range strings.Split(*widthsArg, ",") {
		n, err := strconv.Atoi(strings.TrimSpace(w))
		if err != nil || n < 100 || n > 4000 {
			return usageErr(stderr, "measure: --widths takes widths from 100 to 4000 px, such as 320,1280")
		}
		widths = append(widths, n)
	}
	if *height < 100 || *height > 4000 {
		return usageErr(stderr, "measure: --height must be 100 to 4000 px")
	}
	if *timeout <= 0 || *timeout > measureMaxFor {
		return usageErr(stderr, "measure: --timeout must be above 0 and at most 10m")
	}
	var target *url.URL
	cfg := measureConfig{Widths: widths, Height: *height, Selects: selects, Texts: texts}
	for _, raw := range fs.Args() {
		u, err := url.Parse(raw)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
			return usageErr(stderr, "measure: not an http or https URL: "+raw)
		}
		if target == nil {
			target = &url.URL{Scheme: u.Scheme, Host: u.Host}
		} else if u.Scheme != target.Scheme || u.Host != target.Host {
			return usageErr(stderr, "measure: the URLs must share one origin; run once per origin")
		}
		cfg.Paths = append(cfg.Paths, u.RequestURI())
	}
	if cfg.Selects == nil {
		cfg.Selects = []string{}
	}
	if cfg.Texts == nil {
		cfg.Texts = []string{}
	}

	client := &http.Client{Timeout: 15 * time.Second}
	for _, raw := range fs.Args() {
		resp, err := client.Get(raw)
		if err != nil {
			return fail(stderr, "measure: %s: %v", raw, err)
		}
		resp.Body.Close()
		if resp.StatusCode < 200 || resp.StatusCode > 299 {
			return fail(stderr, "measure: %s answered %d", raw, resp.StatusCode)
		}
	}
	browser, err := findBrowser(*browserArg)
	if err != nil {
		return fail(stderr, "measure: %v", err)
	}

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return fail(stderr, "measure: %v", err)
	}
	results := make(chan []byte, 1)
	srv := &http.Server{Handler: measureHandler(target, cfg, results), ReadHeaderTimeout: 10 * time.Second}
	go srv.Serve(ln)
	defer srv.Close()

	profile, err := os.MkdirTemp("", "pal-measure-")
	if err != nil {
		return fail(stderr, "measure: %v", err)
	}
	// The profile is the folder MkdirTemp made for this run, never another.
	defer removeProfile(profile)

	ctx, cancel := context.WithTimeout(context.Background(), *timeout)
	defer cancel()
	widest := 0
	for _, w := range widths {
		widest = max(widest, w)
	}
	argv := []string{
		"--headless=new", "--disable-gpu", "--hide-scrollbars", "--no-first-run",
		"--no-default-browser-check", "--disable-extensions", "--disable-sync",
		"--disable-background-networking", "--mute-audio",
		"--user-data-dir=" + profile,
		fmt.Sprintf("--window-size=%d,%d", widest+64, *height+64),
	}
	if os.Getenv("PAL_BROWSER_NO_SANDBOX") == "1" {
		argv = append(argv, "--no-sandbox")
	}
	argv = append(argv, "http://"+ln.Addr().String()+measurePagePath)
	// The browser runs until the page posts its results, then it is stopped.
	// (--dump-dom would end it at the measure page's own load, before the
	// frames are measured.)
	cmd := exec.CommandContext(ctx, browser, argv...)
	var browserErr strings.Builder
	cmd.Stdout = io.Discard
	cmd.Stderr = &browserErr
	if err := cmd.Start(); err != nil {
		return fail(stderr, "measure: cannot start %s: %v", browser, err)
	}
	exited := make(chan error, 1)
	go func() { exited <- cmd.Wait() }()

	var raw []byte
	select {
	case raw = <-results:
	case err := <-exited:
		select {
		case raw = <-results:
		default:
			return fail(stderr, "measure: the browser stopped before the page reported (%v)%s", err, tail(browserErr.String()))
		}
	case <-ctx.Done():
		<-exited
		return fail(stderr, "measure: no result within %s", *timeout)
	}
	cancel()
	<-exited
	var res []measureResult
	if err := json.Unmarshal(raw, &res); err != nil {
		return fail(stderr, "measure: unreadable result: %v", err)
	}
	return reportMeasure(res, stdout)
}

func tail(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	if len(s) > 400 {
		s = s[len(s)-400:]
	}
	return "\n" + s
}

// removeProfile deletes the browser profile; Windows keeps files locked for a
// moment after the browser exits, so it retries briefly.
func removeProfile(dir string) {
	for i := 0; i < 10; i++ {
		if os.RemoveAll(dir) == nil {
			return
		}
		time.Sleep(300 * time.Millisecond)
	}
}

// measureHandler serves the measure page and the result endpoint, and proxies
// every other path to target with target's Host.
func measureHandler(target *url.URL, cfg measureConfig, results chan<- []byte) http.Handler {
	proxy := &httputil.ReverseProxy{
		Rewrite: func(r *httputil.ProxyRequest) {
			r.SetURL(target)
			r.Out.Host = target.Host
		},
		ModifyResponse: func(resp *http.Response) error {
			// The page is read inside a frame of the measure page.
			resp.Header.Del("X-Frame-Options")
			resp.Header.Del("Content-Security-Policy")
			if loc := resp.Header.Get("Location"); loc != "" {
				if u, err := url.Parse(loc); err == nil && u.Host == target.Host {
					resp.Header.Set("Location", u.RequestURI())
				}
			}
			return nil
		},
	}
	conf, _ := json.Marshal(cfg)
	page := strings.Replace(measureHTML, "/*CONFIG*/null", string(conf), 1)
	mux := http.NewServeMux()
	mux.HandleFunc(measurePagePath, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != measurePagePath {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		io.WriteString(w, page)
	})
	mux.HandleFunc(measureResultPath, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "POST only", http.StatusMethodNotAllowed)
			return
		}
		b, err := io.ReadAll(io.LimitReader(r.Body, 8<<20))
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		select {
		case results <- b:
		default:
		}
		w.WriteHeader(http.StatusNoContent)
	})
	mux.Handle("/", proxy)
	return mux
}

// reportMeasure prints the results: 0 no overflow, 1 overflow, a --select
// not found or invalid, or --text words not shown, 2 a page that could not be measured.
func reportMeasure(res []measureResult, w io.Writer) int {
	overflow, missing, broken := 0, 0, 0
	for _, r := range res {
		if r.Error != "" {
			fmt.Fprintf(w, "%s at %d: error: %s\n", r.Path, r.Width, r.Error)
			broken++
			continue
		}
		if d := r.ScrollWidth - r.ClientWidth; d > 0 {
			fmt.Fprintf(w, "%s at %d: scrollWidth %d, clientWidth %d: overflow %d px\n", r.Path, r.Width, r.ScrollWidth, r.ClientWidth, d)
			overflow++
			for i, o := range r.Out {
				if i == 5 {
					break
				}
				fmt.Fprintf(w, "  sticks out: %s (right %d)\n", o.Sel, o.Right)
			}
		} else {
			fmt.Fprintf(w, "%s at %d: scrollWidth %d, clientWidth %d: ok\n", r.Path, r.Width, r.ScrollWidth, r.ClientWidth)
		}
		for _, b := range r.Boxes {
			switch {
			case b.Err != "":
				fmt.Fprintf(w, "  %s: invalid selector\n", b.Sel)
				missing++
			case b.N == 0:
				fmt.Fprintf(w, "  %s: not found\n", b.Sel)
				missing++
			default:
				more := ""
				if b.N > 1 {
					more = fmt.Sprintf(" (1 of %d)", b.N)
				}
				fmt.Fprintf(w, "  %s: x %d y %d w %d h %d, right gap %d%s\n", b.Sel, b.X, b.Y, b.W, b.H, b.Gap, more)
			}
		}
		for _, m := range r.Missing {
			fmt.Fprintf(w, "  text not shown: %q\n", m)
			missing++
		}
	}
	switch {
	case overflow > 0:
		fmt.Fprintf(w, "measure: overflow at %d of %d\n", overflow, len(res))
	case broken > 0:
		fmt.Fprintf(w, "measure: %d of %d could not be measured\n", broken, len(res))
	default:
		fmt.Fprintln(w, "measure: no sideways overflow")
	}
	switch {
	case broken > 0:
		return 2
	case overflow > 0 || missing > 0:
		return 1
	}
	return 0
}

// measureHTML loads each path in a frame of each width, one at a time, reads
// its layout once it and its fonts have loaded, and posts the results.
const measureHTML = `<!doctype html>
<html><head><meta charset="utf-8"><title>pal-harness measure</title></head>
<body style="margin:0">
<script>
(function () {
  var cfg = /*CONFIG*/null;
  function label(el) {
    var s = el.tagName.toLowerCase();
    if (el.id) return s + '#' + el.id;
    var c = (typeof el.className === 'string' ? el.className : '').trim().split(/\s+/).filter(Boolean).slice(0, 2);
    return c.length ? s + '.' + c.join('.') : s;
  }
  function path(el, body) {
    var parts = [];
    for (var e = el; e && e !== body && parts.length < 3; e = e.parentElement) parts.unshift(label(e));
    return parts.join(' > ');
  }
  function frames(n) {
    return new Promise(function (done) {
      function tick() { if (--n <= 0) done(); else requestAnimationFrame(tick); }
      requestAnimationFrame(tick);
    });
  }
  function measure(f, p, w) {
    var win = f.contentWindow, d = f.contentDocument, root = d.documentElement, body = d.body;
    var cw = root.clientWidth, sw = root.scrollWidth;
    function clipped(el) {
      for (var a = el.parentElement; a && a !== body && a !== root; a = a.parentElement) {
        if (win.getComputedStyle(a).overflowX !== 'visible' && a.getBoundingClientRect().right <= cw + 0.5) return true;
      }
      return false;
    }
    var over = [];
    if (sw > cw && body) {
      var all = body.querySelectorAll('*');
      for (var i = 0; i < all.length && over.length < 200; i++) {
        var r = all[i].getBoundingClientRect();
        if (r.right <= cw + 0.5 || (r.width === 0 && r.height === 0) || clipped(all[i])) continue;
        over.push({ el: all[i], right: Math.round(r.right) });
      }
      over = over.filter(function (o) { return !over.some(function (q) { return q !== o && o.el.contains(q.el); }); });
      over.sort(function (a, b) { return b.right - a.right; });
    }
    var boxes = cfg.selects.map(function (sel) {
      var list;
      try { list = d.querySelectorAll(sel); } catch (x) { return { sel: sel, err: 'invalid' }; }
      if (!list.length) return { sel: sel, n: 0 };
      var r = list[0].getBoundingClientRect();
      return { sel: sel, n: list.length, x: Math.round(r.left + win.scrollX), y: Math.round(r.top + win.scrollY),
        w: Math.round(r.width), h: Math.round(r.height), gap: Math.round(cw - r.right) };
    });
    function norm(s) { return String(s || '').toLowerCase().replace(/\s+/g, ' ').trim(); }
    var shown = norm(body ? body.innerText : '');
    var missing = cfg.texts.filter(function (t) { return shown.indexOf(norm(t)) < 0; });
    return { path: p, width: w, scrollWidth: sw, clientWidth: cw,
      out: over.slice(0, 5).map(function (o) { return { sel: path(o.el, body), right: o.right }; }), boxes: boxes,
      missing: missing };
  }
  function one(p, w) {
    var f = document.createElement('iframe');
    f.style.cssText = 'display:block;border:0;width:' + w + 'px;height:' + cfg.height + 'px';
    var loaded = new Promise(function (done) { f.onload = function () { done('ok'); }; });
    var late = new Promise(function (done) { setTimeout(function () { done('late'); }, 20000); });
    f.src = p;
    document.body.appendChild(f);
    return Promise.race([loaded, late]).then(function (how) {
      if (how !== 'ok') return { path: p, width: w, error: 'did not load in 20s' };
      var d = f.contentDocument;
      return (d.fonts ? d.fonts.ready : Promise.resolve()).then(function () { return frames(2); })
        .then(function () { return measure(f, p, w); });
    }).catch(function (x) {
      return { path: p, width: w, error: String((x && x.message) || x) };
    }).then(function (r) { f.remove(); return r; });
  }
  var jobs = [];
  cfg.paths.forEach(function (p) { cfg.widths.forEach(function (w) { jobs.push([p, w]); }); });
  var res = [];
  jobs.reduce(function (chain, j) {
    return chain.then(function () { return one(j[0], j[1]).then(function (r) { res.push(r); }); });
  }, Promise.resolve()).then(function () {
    return fetch('/__pal-measure/result', { method: 'POST', body: JSON.stringify(res) });
  }).then(function () { document.title = 'done'; });
})();
</script>
</body></html>
`
