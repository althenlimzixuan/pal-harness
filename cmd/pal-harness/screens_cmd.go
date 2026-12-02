package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"flag"
	"fmt"
	"image/color"
	"image/png"
	"io"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/althenlimzixuan/pal-harness/adb"
	"github.com/althenlimzixuan/pal-harness/cdp"
	"gopkg.in/yaml.v3"
)

// screens takes light and dark screenshots for the review stage: web pages in
// the installed Chrome or Edge over the DevTools protocol (any width, the full
// page, prefers-color-scheme emulated), or Android screens through adb from a
// list of in-app links. A capture of one colour (blank, or black from screen
// capture protection) is refused, not written.

// adbOut gives the adb runner whose output is stdout only, so a PNG is not
// mixed with adb's messages. Tests replace it.
var adbOut = func() (adb.Runner, error) {
	bin, err := lookPath("adb")
	if err != nil {
		return nil, errors.New("adb is not on PATH: install Android platform-tools or add it to PATH")
	}
	return func(args ...string) (string, error) {
		var stderr bytes.Buffer
		cmd := exec.Command(bin, args...)
		cmd.Stderr = &stderr
		out, err := cmd.Output()
		if err != nil {
			return string(out), fmt.Errorf("%v %s", err, strings.TrimSpace(stderr.String()))
		}
		return string(out), nil
	}, nil
}

// screenList is doc/screens.yaml.
type screenList struct {
	Package string `yaml:"package"`
	Screens []struct {
		Name string `yaml:"name"`
		Link string `yaml:"link"`
	} `yaml:"screens"`
}

var screenNameRe = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*$`)

// screensMaxHeight is the tallest capture: Chrome cannot paint a bigger texture.
const screensMaxHeight = 16000

// runScreens: 0 every capture written, 1 a blank or failed capture, 2 usage,
// no browser or adb, a list it cannot read, or the timeout.
func runScreens(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("screens", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	out := fs.String("out", "", "")
	widthsArg := fs.String("widths", "1280,360", "")
	themesArg := fs.String("themes", "light,dark", "")
	serial := fs.String("serial", "", "")
	list := fs.String("list", filepath.Join("doc", "screens.yaml"), "")
	settle := fs.Duration("settle", 2*time.Second, "")
	browserArg := fs.String("browser", "", "")
	timeout := fs.Duration("timeout", 60*time.Second, "")
	if err := fs.Parse(args); err != nil {
		return usageErr(stderr, "screens: "+err.Error())
	}
	if *out == "" {
		return usageErr(stderr, "screens needs --out <dir>")
	}
	var themes []string
	for _, th := range strings.Split(*themesArg, ",") {
		th = strings.TrimSpace(th)
		if th != "light" && th != "dark" {
			return usageErr(stderr, "screens: --themes takes light, dark or both")
		}
		themes = append(themes, th)
	}
	if *serial != "" {
		if fs.NArg() > 0 {
			return usageErr(stderr, "screens: --serial takes its screens from --list, not URLs")
		}
		return screensAndroid(*serial, *list, *out, themes, *settle, stdout, stderr)
	}
	if fs.NArg() == 0 {
		return usageErr(stderr, "screens takes one or more http or https URLs, or --serial <id>")
	}
	var widths []int
	for _, w := range strings.Split(*widthsArg, ",") {
		n, err := strconv.Atoi(strings.TrimSpace(w))
		if err != nil || n < 100 || n > 4000 {
			return usageErr(stderr, "screens: --widths takes widths from 100 to 4000 px, such as 1280,360")
		}
		widths = append(widths, n)
	}
	for _, raw := range fs.Args() {
		u, err := url.Parse(raw)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
			return usageErr(stderr, "screens: not an http or https URL: "+raw)
		}
	}
	if *timeout <= 0 || *timeout > measureMaxFor {
		return usageErr(stderr, "screens: --timeout must be above 0 and at most 10m")
	}
	return screensWeb(fs.Args(), widths, themes, *out, *browserArg, *timeout, stdout, stderr)
}

// pageName is a file name for a URL's path: "/" is index, "/work/etp/" is work-etp.
func pageName(raw string) string {
	p := raw
	if u, err := url.Parse(raw); err == nil {
		p = u.Path
	}
	p = strings.ToLower(strings.Trim(p, "/"))
	for _, ext := range []string{".html", ".htm"} {
		p = strings.TrimSuffix(p, ext)
	}
	var b strings.Builder
	dash := false
	for _, r := range p {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
			dash = false
		} else if !dash && b.Len() > 0 {
			b.WriteByte('-')
			dash = true
		}
	}
	name := strings.TrimRight(b.String(), "-")
	if name == "" {
		return "index"
	}
	return name
}

// keepPNG writes data to dir/name unless it is one colour: true when written.
func keepPNG(data []byte, dir, name string, stdout io.Writer) (bool, error) {
	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		return false, fmt.Errorf("%s: not a PNG: %v", name, err)
	}
	r := img.Bounds()
	bg := color.NRGBAModel.Convert(img.At(r.Min.X, r.Min.Y)).(color.NRGBA)
	if _, ok := markBox(img, bg, 8); !ok {
		fmt.Fprintf(stdout, "%s: blank (one colour), not written\n", name)
		return false, nil
	}
	if err := os.WriteFile(filepath.Join(dir, name), data, 0o644); err != nil {
		return false, err
	}
	fmt.Fprintf(stdout, "%s: %dx%d\n", name, r.Dx(), r.Dy())
	return true, nil
}

func screensAndroid(serial, listPath, out string, themes []string, settle time.Duration, stdout, stderr io.Writer) int {
	b, err := os.ReadFile(listPath)
	if err != nil {
		return usageErr(stderr, fmt.Sprintf("screens: cannot read %s: %v", listPath, err))
	}
	var l screenList
	dec := yaml.NewDecoder(bytes.NewReader(b))
	dec.KnownFields(true)
	if err := dec.Decode(&l); err != nil {
		return usageErr(stderr, fmt.Sprintf("screens: %s: %v", listPath, err))
	}
	if l.Package == "" || len(l.Screens) == 0 {
		return usageErr(stderr, fmt.Sprintf("screens: %s needs package: and at least one screen", listPath))
	}
	for _, s := range l.Screens {
		if !screenNameRe.MatchString(s.Name) || s.Link == "" {
			return usageErr(stderr, fmt.Sprintf("screens: %s: screen %q needs a lower-case name with dashes and a link", listPath, s.Name))
		}
	}
	run, err := adbOut()
	if err != nil {
		return fail(stderr, "screens: %v", err)
	}
	if err := os.MkdirAll(out, 0o755); err != nil {
		return fail(stderr, "screens: %v", err)
	}
	o, err := run("-s", serial, "shell", "cmd", "uimode", "night")
	if err != nil {
		return fail(stderr, "screens: %s: %v", serial, err)
	}
	orig := "no"
	if _, v, ok := strings.Cut(o, ":"); ok && strings.TrimSpace(v) != "" {
		orig = strings.TrimSpace(v)
	}
	// The phone's theme is set back to what it was, whatever happens below.
	defer run("-s", serial, "shell", "cmd", "uimode", "night", orig)
	code := 0
	for _, th := range themes {
		night := map[string]string{"light": "no", "dark": "yes"}[th]
		if _, err := run("-s", serial, "shell", "cmd", "uimode", "night", night); err != nil {
			return fail(stderr, "screens: cannot set %s: %v", th, err)
		}
		for _, s := range l.Screens {
			name := s.Name + "-" + th + ".png"
			o, err := run("-s", serial, "shell", "am", "start", "-W", "-a", "android.intent.action.VIEW", "-d", s.Link, l.Package)
			if err != nil || strings.Contains(o, "Error") {
				fmt.Fprintf(stdout, "%s: could not open %s: %v %s\n", name, s.Link, err, strings.TrimSpace(o))
				code = 1
				continue
			}
			time.Sleep(settle)
			data, err := run("-s", serial, "exec-out", "screencap", "-p")
			if err != nil {
				fmt.Fprintf(stdout, "%s: screencap failed: %v\n", name, err)
				code = 1
				continue
			}
			ok, err := keepPNG([]byte(data), out, name, stdout)
			if err != nil {
				fmt.Fprintln(stdout, err)
			}
			if !ok {
				code = 1
			}
		}
	}
	return code
}

func screensWeb(urls []string, widths []int, themes []string, out, browserArg string, timeout time.Duration, stdout, stderr io.Writer) int {
	bin, err := findBrowser(browserArg)
	if err != nil {
		return fail(stderr, "screens: %v", err)
	}
	if err := os.MkdirAll(out, 0o755); err != nil {
		return fail(stderr, "screens: %v", err)
	}
	profile, err := os.MkdirTemp("", "pal-screens-")
	if err != nil {
		return fail(stderr, "screens: %v", err)
	}
	// The profile is the folder MkdirTemp made for this run, never another.
	defer removeProfile(profile)
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	var extra []string
	if os.Getenv("PAL_BROWSER_NO_SANDBOX") == "1" {
		extra = append(extra, "--no-sandbox")
	}
	br, err := cdp.Launch(ctx, bin, profile, extra...)
	if err != nil {
		return fail(stderr, "screens: %v", err)
	}
	defer br.Close()
	page, err := br.NewPage(ctx)
	if err != nil {
		return fail(stderr, "screens: %v", err)
	}
	if err := br.Call(ctx, page, "Page.enable", nil, nil); err != nil {
		return fail(stderr, "screens: %v", err)
	}
	code := 0
	for _, raw := range urls {
		for _, w := range widths {
			for _, th := range themes {
				name := fmt.Sprintf("%s-%d-%s.png", pageName(raw), w, th)
				data, err := captureWeb(ctx, br, page, raw, w, th)
				if err != nil {
					if ctx.Err() != nil {
						return fail(stderr, "screens: no result within %s", timeout)
					}
					fmt.Fprintf(stdout, "%s: %v\n", name, err)
					code = 1
					continue
				}
				ok, err := keepPNG(data, out, name, stdout)
				if err != nil {
					fmt.Fprintln(stdout, err)
				}
				if !ok {
					code = 1
				}
			}
		}
	}
	return code
}

func captureWeb(ctx context.Context, br *cdp.Browser, page, raw string, width int, theme string) ([]byte, error) {
	if err := br.Call(ctx, page, "Emulation.setDeviceMetricsOverride", map[string]any{
		"width": width, "height": 800, "deviceScaleFactor": 1, "mobile": width < 600,
	}, nil); err != nil {
		return nil, err
	}
	if err := br.Call(ctx, page, "Emulation.setEmulatedMedia", map[string]any{
		"features": []map[string]string{{"name": "prefers-color-scheme", "value": theme}},
	}, nil); err != nil {
		return nil, err
	}
	br.Drop()
	var nav struct {
		ErrorText string `json:"errorText"`
	}
	if err := br.Call(ctx, page, "Page.navigate", map[string]any{"url": raw}, &nav); err != nil {
		return nil, err
	}
	if nav.ErrorText != "" {
		return nil, fmt.Errorf("could not load %s: %s", raw, nav.ErrorText)
	}
	if _, err := br.Wait(ctx, page, "Page.loadEventFired"); err != nil {
		return nil, err
	}
	// Fonts, then two frames, so the page is painted as the owner would see it.
	settle := "(document.fonts ? document.fonts.ready : Promise.resolve())" +
		".then(() => new Promise(r => requestAnimationFrame(() => requestAnimationFrame(r)))).then(() => 1)"
	if err := br.Call(ctx, page, "Runtime.evaluate", map[string]any{"expression": settle, "awaitPromise": true}, nil); err != nil {
		return nil, err
	}
	var m struct {
		Content struct {
			Height float64 `json:"height"`
		} `json:"cssContentSize"`
	}
	if err := br.Call(ctx, page, "Page.getLayoutMetrics", nil, &m); err != nil {
		return nil, err
	}
	h := max(1, min(int(m.Content.Height+0.5), screensMaxHeight))
	var shot struct {
		Data string `json:"data"`
	}
	if err := br.Call(ctx, page, "Page.captureScreenshot", map[string]any{
		"format": "png", "captureBeyondViewport": true,
		"clip": map[string]any{"x": 0, "y": 0, "width": width, "height": h, "scale": 1},
	}, &shot); err != nil {
		return nil, err
	}
	return base64.StdEncoding.DecodeString(shot.Data)
}
