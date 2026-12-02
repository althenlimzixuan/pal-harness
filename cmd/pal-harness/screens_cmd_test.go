package main

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/althenlimzixuan/pal-harness/adb"
)

// pngOf draws a w×h PNG of bg, with a mark of fg in the middle unless fg equals bg.
func pngOf(t *testing.T, bg, fg color.NRGBA) []byte {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, 40, 80))
	for y := 0; y < 80; y++ {
		for x := 0; x < 40; x++ {
			c := bg
			if x >= 10 && x < 30 && y >= 20 && y < 60 {
				c = fg
			}
			img.SetNRGBA(x, y, c)
		}
	}
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func TestScreensUsage(t *testing.T) {
	for _, args := range [][]string{
		{"screens"},
		{"screens", "--out", t.TempDir()},
		{"screens", "http://127.0.0.1:1/"},
		{"screens", "--out", t.TempDir(), "--serial", "emulator-5554", "http://127.0.0.1:1/"},
		{"screens", "--out", t.TempDir(), "--widths", "50", "http://127.0.0.1:1/"},
		{"screens", "--out", t.TempDir(), "--themes", "sepia", "http://127.0.0.1:1/"},
		{"screens", "--out", t.TempDir(), "ftp://x/"},
	} {
		if code, _, _ := do(t, args...); code != 2 {
			t.Errorf("%v: code %d, want 2", args, code)
		}
	}
}

func TestScreenPageName(t *testing.T) {
	for in, want := range map[string]string{
		"/":              "index",
		"/work/etp/":     "work-etp",
		"/about.html":    "about",
		"/a/b?x=1":       "a-b",
		"/Café/Menu%20A": "caf-menu-a",
	} {
		if got := pageName(in); got != want {
			t.Errorf("pageName(%q) = %q, want %q", in, got, want)
		}
	}
}

const screensYAML = `package: com.x.app.dev
screens:
  - name: home
    link: xapp://home
  - name: blank
    link: xapp://blank
`

func TestScreensAndroid(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "doc/screens.yaml", screensYAML)
	out := filepath.Join(dir, "shots")
	white, black, red := color.NRGBA{255, 255, 255, 255}, color.NRGBA{0, 0, 0, 255}, color.NRGBA{200, 0, 0, 255}
	good, blank := string(pngOf(t, white, red)), string(pngOf(t, black, black))
	old := adbOut
	t.Cleanup(func() { adbOut = old })
	var calls []string
	last := ""
	adbOut = func() (adb.Runner, error) {
		return func(args ...string) (string, error) {
			call := strings.Join(args, " ")
			calls = append(calls, call)
			switch {
			case strings.HasSuffix(call, "shell cmd uimode night"):
				return "Night mode: no\n", nil
			case strings.Contains(call, " am start "):
				last = args[len(args)-2]
				return "Status: ok\n", nil
			case strings.HasSuffix(call, "exec-out screencap -p"):
				if last == "xapp://blank" {
					return blank, nil
				}
				return good, nil
			}
			return "", nil
		}, nil
	}
	code, stdout, errs := do(t, "screens", "--serial", "emulator-5554", "--settle", "0s", "--list", filepath.Join(dir, "doc", "screens.yaml"), "--out", out)
	if code != 1 {
		t.Fatalf("code %d, want 1 (one blank)\n%s\n%s", code, stdout, errs)
	}
	for _, f := range []string{"home-light.png", "home-dark.png"} {
		if _, err := os.Stat(filepath.Join(out, f)); err != nil {
			t.Errorf("%s not written: %v", f, err)
		}
	}
	for _, f := range []string{"blank-light.png", "blank-dark.png"} {
		if _, err := os.Stat(filepath.Join(out, f)); err == nil {
			t.Errorf("%s written, want refused", f)
		}
	}
	if !strings.Contains(stdout, "blank-light.png: blank (one colour), not written") {
		t.Errorf("output lacks the refusal:\n%s", stdout)
	}
	joined := strings.Join(calls, "\n")
	for _, want := range []string{
		"-s emulator-5554 shell cmd uimode night no",
		"-s emulator-5554 shell cmd uimode night yes",
		"-s emulator-5554 shell am start -W -a android.intent.action.VIEW -d xapp://home com.x.app.dev",
	} {
		if !strings.Contains(joined, want) {
			t.Errorf("calls lack %q:\n%s", want, joined)
		}
	}
	if calls[len(calls)-1] != "-s emulator-5554 shell cmd uimode night no" {
		t.Errorf("theme not set back last: %q", calls[len(calls)-1])
	}

	write(t, dir, "doc/bad.yaml", "package: com.x\nscreens:\n  - name: Home Page\n    link: x://h\n")
	if code, _, errs := do(t, "screens", "--serial", "e", "--list", filepath.Join(dir, "doc", "bad.yaml"), "--out", out); code != 2 || !strings.Contains(errs, "Home Page") {
		t.Fatalf("bad name: %d %q", code, errs)
	}
}

// The web capture needs a real Chrome or Edge; it is skipped without one.
func TestScreensWebEndToEnd(t *testing.T) {
	if _, err := findBrowser(""); err != nil {
		t.Skip("no Chrome or Edge on this machine")
	}
	if runtime.GOOS == "linux" {
		t.Setenv("PAL_BROWSER_NO_SANDBOX", "1")
	}
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		io.WriteString(w, `<!doctype html><html><head><meta name="viewport" content="width=device-width">
<style>html,body{margin:0;background:#fff}@media (prefers-color-scheme:dark){html,body{background:#000}}
.mark{margin:40px auto;width:100px;height:100px;background:#c00}.tall{height:2400px}</style></head>
<body><div class="mark"></div><div class="tall"></div></body></html>`)
	}))
	defer site.Close()
	out := t.TempDir()
	code, stdout, errs := do(t, "screens", "--widths", "360", "--out", out, site.URL+"/work/etp/")
	if code != 0 {
		t.Fatalf("code %d\n%s\n%s", code, stdout, errs)
	}
	for theme, want := range map[string]uint8{"light": 255, "dark": 0} {
		f, err := os.Open(filepath.Join(out, "work-etp-360-"+theme+".png"))
		if err != nil {
			t.Fatal(err)
		}
		img, err := png.Decode(f)
		f.Close()
		if err != nil {
			t.Fatal(err)
		}
		b := img.Bounds()
		if b.Dx() != 360 || b.Dy() < 2500 {
			t.Errorf("%s: %dx%d, want 360 wide and the full page", theme, b.Dx(), b.Dy())
		}
		if r, _, _, _ := img.At(2, 2).RGBA(); uint8(r>>8) != want {
			t.Errorf("%s: corner red %d, want %d", theme, r>>8, want)
		}
	}
}
