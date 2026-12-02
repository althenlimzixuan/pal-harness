package main

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"runtime"
	"strings"
	"testing"
)

// pal-harness 1.14.0: measure reports sideways overflow and element boxes at
// given widths (design D).

func TestMeasureUsage(t *testing.T) {
	for _, args := range [][]string{
		{"measure"},
		{"measure", "--widths", "abc", "http://127.0.0.1:1/"},
		{"measure", "--widths", "0", "http://127.0.0.1:1/"},
		{"measure", "--height", "0", "http://127.0.0.1:1/"},
		{"measure", "--timeout", "0s", "http://127.0.0.1:1/"},
		{"measure", "file:///c:/x.html"},
		{"measure", "not a url"},
		{"measure", "http://127.0.0.1:1/a", "http://localhost:2/b"},
	} {
		if code, _, errs := do(t, args...); code != 2 || !strings.Contains(errs, "usage") {
			t.Errorf("%v: %d %q", args, code, errs)
		}
	}
}

func TestMeasureNoBrowser(t *testing.T) {
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { io.WriteString(w, "<p>hi</p>") }))
	defer site.Close()
	old := findBrowser
	findBrowser = func(string) (string, error) { return "", errNoBrowser }
	defer func() { findBrowser = old }()
	code, _, errs := do(t, "measure", site.URL+"/")
	if code != 2 || !strings.Contains(errs, "no Chrome or Edge") || !strings.Contains(errs, "--browser") {
		t.Fatalf("%d %q", code, errs)
	}
}

func TestMeasureBrowserFlagMissing(t *testing.T) {
	if _, err := findBrowser("Z:/nowhere/chrome.exe"); err == nil {
		t.Fatal("a missing --browser path was accepted")
	}
}

func TestMeasureURLNot2xx(t *testing.T) {
	site := httptest.NewServer(http.NotFoundHandler())
	defer site.Close()
	old := findBrowser
	findBrowser = func(string) (string, error) { return "browser", nil }
	defer func() { findBrowser = old }()
	code, _, errs := do(t, "measure", site.URL+"/gone")
	if code != 2 || !strings.Contains(errs, "/gone answered 404") {
		t.Fatalf("%d %q", code, errs)
	}
}

func TestMeasureProxy(t *testing.T) {
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/old":
			http.Redirect(w, r, "http://"+r.Host+"/new", http.StatusFound)
		default:
			w.Header().Set("X-Frame-Options", "DENY")
			w.Header().Set("Content-Security-Policy", "frame-ancestors 'none'")
			io.WriteString(w, "host="+r.Host+" path="+r.URL.Path)
		}
	}))
	defer site.Close()
	target, _ := url.Parse(site.URL)
	cfg := measureConfig{Paths: []string{"/"}, Widths: []int{320}, Height: 800, Selects: []string{".a"}}
	results := make(chan []byte, 1)
	h := measureHandler(target, cfg, results)

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/__pal-measure/", nil))
	page := rec.Body.String()
	if rec.Code != 200 || !strings.Contains(page, `"widths":[320]`) || !strings.Contains(page, "scrollWidth") {
		t.Fatalf("page %d %q", rec.Code, page)
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "http://127.0.0.1:9/x", nil))
	if got := rec.Body.String(); got != "host="+target.Host+" path=/x" {
		t.Fatalf("forwarded %q", got)
	}
	if rec.Header().Get("X-Frame-Options") != "" || rec.Header().Get("Content-Security-Policy") != "" {
		t.Fatalf("framing headers kept: %v", rec.Header())
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "http://127.0.0.1:9/old", nil))
	if loc := rec.Header().Get("Location"); strings.Contains(loc, target.Host) {
		t.Fatalf("redirect leaves the proxy: %q", loc)
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("POST", "/__pal-measure/result", strings.NewReader(`[{"path":"/"}]`)))
	if rec.Code != 204 {
		t.Fatalf("result post %d", rec.Code)
	}
	if got := string(<-results); got != `[{"path":"/"}]` {
		t.Fatalf("result %q", got)
	}
}

func TestMeasureReport(t *testing.T) {
	raw := `[
	 {"path":"/","width":320,"scrollWidth":328,"clientWidth":320,
	  "out":[{"sel":"section.services > ul.cards","right":328}],
	  "boxes":[{"sel":".hero h1","x":16,"y":120,"w":288,"h":64,"gap":16,"n":3},{"sel":".gone","n":0},{"sel":"[bad","err":"invalid"}]},
	 {"path":"/","width":1280,"scrollWidth":1280,"clientWidth":1280,"boxes":[]},
	 {"path":"/work/","width":320,"error":"did not load in 20s"}
	]`
	var res []measureResult
	if err := json.Unmarshal([]byte(raw), &res); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	code := reportMeasure(res, &out)
	want := "/ at 320: scrollWidth 328, clientWidth 320: overflow 8 px\n" +
		"  sticks out: section.services > ul.cards (right 328)\n" +
		"  .hero h1: x 16 y 120 w 288 h 64, right gap 16 (1 of 3)\n" +
		"  .gone: not found\n" +
		"  [bad: invalid selector\n" +
		"/ at 1280: scrollWidth 1280, clientWidth 1280: ok\n" +
		"/work/ at 320: error: did not load in 20s\n" +
		"measure: overflow at 1 of 3\n"
	if out.String() != want {
		t.Fatalf("got:\n%s\nwant:\n%s", out.String(), want)
	}
	if code != 2 {
		t.Fatalf("code %d, want 2 (an error beats overflow)", code)
	}

	out.Reset()
	if code := reportMeasure(res[1:2], &out); code != 0 || !strings.HasSuffix(out.String(), "measure: no sideways overflow\n") {
		t.Fatalf("clean: %d %q", code, out.String())
	}
	out.Reset()
	if code := reportMeasure(res[:1], &out); code != 1 {
		t.Fatalf("overflow: %d %q", code, out.String())
	}
	out.Reset()
	notFound := []measureResult{{Path: "/", Width: 320, ScrollWidth: 320, ClientWidth: 320, Boxes: []measureBox{{Sel: ".x"}}}}
	if code := reportMeasure(notFound, &out); code != 1 {
		t.Fatalf("not found: %d %q", code, out.String())
	}
}

// The end-to-end run needs a real Chrome or Edge; it is skipped without one.
func TestMeasureEndToEnd(t *testing.T) {
	if _, err := findBrowser(""); err != nil {
		t.Skip("no Chrome or Edge on this machine")
	}
	if runtime.GOOS == "linux" {
		t.Setenv("PAL_BROWSER_NO_SANDBOX", "1")
	}
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		io.WriteString(w, `<!doctype html><html><head><meta name="viewport" content="width=device-width">
<style>body{margin:0}.wide{width:328px;height:20px}@media (min-width:600px){.wide{width:100px}}
.clip{overflow-x:auto;width:100px}.clip div{width:900px;height:5px}</style></head>
<body><header><h1 class="title" style="margin:0 0 0 16px;width:200px">Hi</h1></header>
<section class="services"><div class="wide">x</div></section><div class="clip"><div></div></div></body></html>`)
	}))
	defer site.Close()
	code, out, errs := do(t, "measure", "--widths", "320,1280", "--select", ".title", "--select", ".none", site.URL+"/")
	for _, want := range []string{
		"/ at 320: scrollWidth 328, clientWidth 320: overflow 8 px",
		"sticks out: section.services > div.wide (right 328)",
		".title: x 16 y 0 w 200 h ",
		"/ at 1280: scrollWidth 1280, clientWidth 1280: ok",
		".none: not found",
		"measure: overflow at 1 of 2",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("output lacks %q\n%s\n%s", want, out, errs)
		}
	}
	if strings.Contains(out, "clip") {
		t.Errorf("an element inside a sideways scroller was reported:\n%s", out)
	}
	if code != 1 {
		t.Fatalf("code %d, want 1\n%s\n%s", code, out, errs)
	}
}

// pal-harness 1.16.0: measure --text (design D).
func TestMeasureText(t *testing.T) {
	target, _ := url.Parse("http://127.0.0.1:9")
	cfg := measureConfig{Paths: []string{"/"}, Widths: []int{1280}, Height: 800, Selects: []string{}, Texts: []string{"Group trips"}}
	rec := httptest.NewRecorder()
	measureHandler(target, cfg, make(chan []byte, 1)).ServeHTTP(rec, httptest.NewRequest("GET", "/__pal-measure/", nil))
	if page := rec.Body.String(); !strings.Contains(page, `"texts":["Group trips"]`) || !strings.Contains(page, "innerText") {
		t.Fatalf("page lacks the texts or the text read:\n%s", page)
	}

	res := []measureResult{{Path: "/work/etp/", Width: 1280, ScrollWidth: 1280, ClientWidth: 1280, Missing: []string{"Group trips"}}}
	var out bytes.Buffer
	if code := reportMeasure(res, &out); code != 1 || !strings.Contains(out.String(), "  text not shown: \"Group trips\"\n") {
		t.Fatalf("missing text: %d %q", code, out.String())
	}
	res[0].Missing = nil
	out.Reset()
	if code := reportMeasure(res, &out); code != 0 {
		t.Fatalf("text shown: %d %q", code, out.String())
	}
}

func TestMeasureTextEndToEnd(t *testing.T) {
	if _, err := findBrowser(""); err != nil {
		t.Skip("no Chrome or Edge on this machine")
	}
	if runtime.GOOS == "linux" {
		t.Setenv("PAL_BROWSER_NO_SANDBOX", "1")
	}
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		io.WriteString(w, `<!doctype html><html><body><h2>Essential   Traveller
Planner</h2><p style="display:none">Hidden words</p></body></html>`)
	}))
	defer site.Close()
	code, out, errs := do(t, "measure", "--widths", "1280", "--text", "essential traveller planner", "--text", "Hidden words", site.URL+"/")
	if code != 1 || !strings.Contains(out, `text not shown: "Hidden words"`) || strings.Contains(out, `"essential traveller planner"`) {
		t.Fatalf("code %d\n%s\n%s", code, out, errs)
	}
}
