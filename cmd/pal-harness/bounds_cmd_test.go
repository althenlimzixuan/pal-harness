package main

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// pngFile writes a w×h PNG of bg with a filled box of fg, and returns its path.
func pngFile(t *testing.T, w, h int, bg, fg color.Color, box image.Rectangle) string {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			c := bg
			if (image.Point{x, y}).In(box) {
				c = fg
			}
			img.Set(x, y, c)
		}
	}
	p := filepath.Join(t.TempDir(), "shot.png")
	f, err := os.Create(p)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
	return p
}

// pal-harness 1.13.0: bounds measures a mark against its background (design E).
func TestBounds(t *testing.T) {
	white, black := color.RGBA{255, 255, 255, 255}, color.RGBA{0, 0, 0, 255}
	p := pngFile(t, 100, 50, white, black, image.Rect(30, 20, 70, 30))
	code, out, errOut := do(t, "bounds", p)
	if code != 0 || errOut != "" {
		t.Fatalf("%d %q %q", code, out, errOut)
	}
	for _, want := range []string{"box: x=30 y=20 w=40 h=10", "width 40% height 20% of 100x50",
		"centre offset x 0% y 0%"} {
		if !strings.Contains(out, want) {
			t.Errorf("out %q lacks %q", out, want)
		}
	}
	// An off-centre mark, and a near-white background within the tolerance.
	nearWhite := color.RGBA{250, 250, 250, 255}
	p = pngFile(t, 100, 100, nearWhite, black, image.Rect(0, 0, 50, 50))
	code, out, _ = do(t, "bounds", "--bg", "#ffffff", p)
	if code != 0 || !strings.Contains(out, "width 50% height 50%") || !strings.Contains(out, "centre offset x -25% y -25%") {
		t.Errorf("off-centre: %d %q", code, out)
	}
	code, out, _ = do(t, "bounds", "--bg", "#ffffff", "--tolerance", "2", p)
	if code != 0 || !strings.Contains(out, "width 100% height 100%") {
		t.Errorf("tolerance 2: %d %q", code, out)
	}
	// All background.
	p = pngFile(t, 10, 10, white, black, image.Rectangle{})
	if code, out, _ = do(t, "bounds", p); code != 1 || !strings.Contains(out, "only background") {
		t.Errorf("blank: %d %q", code, out)
	}
}

func TestBoundsErrors(t *testing.T) {
	notPNG := filepath.Join(t.TempDir(), "a.png")
	if err := os.WriteFile(notPNG, []byte("not a png"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		name string
		args []string
		want string
	}{
		{"no file", []string{"bounds"}, "bounds takes one PNG file"},
		{"missing", []string{"bounds", filepath.Join(t.TempDir(), "none.png")}, "none.png"},
		{"not png", []string{"bounds", notPNG}, "not a PNG"},
		{"bad bg", []string{"bounds", "--bg", "white", notPNG}, "--bg"},
		{"bad tolerance", []string{"bounds", "--tolerance", "-1", notPNG}, "--tolerance"},
	} {
		t.Run(c.name, func(t *testing.T) {
			code, _, errOut := do(t, c.args...)
			if code != 2 || !strings.Contains(errOut, c.want) {
				t.Fatalf("%d %q, want 2 and %q", code, errOut, c.want)
			}
		})
	}
}
