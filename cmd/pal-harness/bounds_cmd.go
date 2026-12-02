package main

import (
	"errors"
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io"
	"math"
	"os"
	"strconv"
	"strings"
)

// runBounds measures the box around everything in a PNG that is not the
// background, so a render check can test a mark's size target ("the mark
// fills at least 40% of the width"): 0 printed, 1 only background, 2 usage or
// an unreadable file.
func runBounds(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("bounds", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	bgArg := fs.String("bg", "", "")
	tol := fs.Int("tolerance", 8, "")
	if err := fs.Parse(args); err != nil {
		return usageErr(stderr, "bounds: "+err.Error())
	}
	if fs.NArg() != 1 {
		return usageErr(stderr, "bounds takes one PNG file")
	}
	if *tol < 0 || *tol > 255 {
		return usageErr(stderr, "bounds: --tolerance must be 0 to 255")
	}
	var bg color.NRGBA
	if *bgArg != "" {
		c, err := parseHex(*bgArg)
		if err != nil {
			return usageErr(stderr, "bounds: --bg: "+err.Error())
		}
		bg = c
	}
	f, err := os.Open(fs.Arg(0))
	if err != nil {
		return fail(stderr, "bounds: %v", err)
	}
	defer f.Close()
	img, err := png.Decode(f)
	if err != nil {
		return fail(stderr, "bounds: %s is not a PNG: %v", fs.Arg(0), err)
	}
	r := img.Bounds()
	if *bgArg == "" {
		bg = color.NRGBAModel.Convert(img.At(r.Min.X, r.Min.Y)).(color.NRGBA)
	}
	box, ok := markBox(img, bg, *tol)
	if !ok {
		fmt.Fprintf(stdout, "only background (%s, tolerance %d) in %dx%d\n", hex(bg), *tol, r.Dx(), r.Dy())
		return 1
	}
	pct := func(n, of int) int { return int(math.Round(float64(n) * 100 / float64(of))) }
	// The box centre's offset from the image centre, as a share of the image (negative: left or up).
	off := func(lo, hi, min, size int) int {
		return int(math.Round((float64(lo+hi)/2 - float64(min) - float64(size)/2) * 100 / float64(size)))
	}
	fmt.Fprintf(stdout, "box: x=%d y=%d w=%d h=%d\n", box.Min.X-r.Min.X, box.Min.Y-r.Min.Y, box.Dx(), box.Dy())
	fmt.Fprintf(stdout, "width %d%% height %d%% of %dx%d; centre offset x %d%% y %d%% (background %s)\n",
		pct(box.Dx(), r.Dx()), pct(box.Dy(), r.Dy()), r.Dx(), r.Dy(),
		off(box.Min.X, box.Max.X, r.Min.X, r.Dx()), off(box.Min.Y, box.Max.Y, r.Min.Y, r.Dy()), hex(bg))
	return 0
}

// markBox is the smallest rectangle holding every pixel that differs from bg
// by more than tol in any channel (alpha included).
func markBox(img image.Image, bg color.NRGBA, tol int) (image.Rectangle, bool) {
	r := img.Bounds()
	box := image.Rectangle{Min: r.Max, Max: r.Min}
	found := false
	far := func(a, b uint8) bool { return int(a)-int(b) > tol || int(b)-int(a) > tol }
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			c := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)
			if !far(c.R, bg.R) && !far(c.G, bg.G) && !far(c.B, bg.B) && !far(c.A, bg.A) {
				continue
			}
			found = true
			box.Min.X, box.Min.Y = min(box.Min.X, x), min(box.Min.Y, y)
			box.Max.X, box.Max.Y = max(box.Max.X, x+1), max(box.Max.Y, y+1)
		}
	}
	return box, found
}

// parseHex reads #rrggbb (the # optional) as an opaque colour.
func parseHex(s string) (color.NRGBA, error) {
	h := strings.TrimPrefix(s, "#")
	if len(h) != 6 {
		return color.NRGBA{}, errors.New("want a colour like #ffffff")
	}
	v, err := strconv.ParseUint(h, 16, 32)
	if err != nil {
		return color.NRGBA{}, errors.New("want a colour like #ffffff")
	}
	return color.NRGBA{R: uint8(v >> 16), G: uint8(v >> 8), B: uint8(v), A: 255}, nil
}

func hex(c color.NRGBA) string {
	if c.A != 255 {
		return fmt.Sprintf("#%02x%02x%02x alpha %d", c.R, c.G, c.B, c.A)
	}
	return fmt.Sprintf("#%02x%02x%02x", c.R, c.G, c.B)
}
