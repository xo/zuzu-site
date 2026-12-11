package main

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"
	"path/filepath"
	"strings"

	"github.com/xo/okage/svg"
	"github.com/xo/zuzu"
	"github.com/xo/zuzu/theme"

	"github.com/xo/zuzu-site/internal/gallery"
)

// The size of the social image, which Open Graph and the cards of social
// sites show at 1200 by 630.
const ogWidth, ogHeight = 1200, 630

// ogCharts are the examples that the social image shows, below the logo.
var ogCharts = []string{
	"vegalite/layer_line_co2_concentration.vl.json",
	"vega/sunburst.vg.json",
	"mermaid/gitgraph/03-cherry-pick.mmd",
}

// writeOG draws the social image, public/og.png: the logo, and three
// examples that zuzu draws in the dark mode.
func writeOG(ctx context.Context) error {
	img := image.NewRGBA(image.Rect(0, 0, ogWidth, ogHeight))
	draw.Draw(img, img.Bounds(), &image.Uniform{color.RGBA{0x10, 0x12, 0x1f, 0xff}}, image.Point{}, draw.Src)
	logo, err := os.ReadFile(filepath.Join("src", "assets", "logo.svg"))
	if err != nil {
		return err
	}
	// The logo is 1067 by 350. okage draws it at the size of its root.
	const lw, lh = 760, 249
	sized := strings.Replace(string(logo), `width="1067" height="350"`, fmt.Sprintf(`width="%d" height="%d"`, lw, lh), 1)
	if sized == string(logo) {
		return fmt.Errorf("src/assets/logo.svg is not 1067 by 350: change cmd/gen/og.go")
	}
	li, err := svg.Decode(strings.NewReader(sized))
	if err != nil {
		return fmt.Errorf("drawing the logo: %w", err)
	}
	lx := (ogWidth - lw) / 2
	draw.Draw(img, image.Rect(lx, 24, lx+lw, 24+lh), li, li.Bounds().Min, draw.Over)
	loader := zuzu.FSLoader(os.DirFS("examples"))
	const boxW, boxH, gap, top = 360, 310, 30, 292
	for i, file := range ogCharts {
		src, err := os.ReadFile(filepath.Join("examples", file))
		if err != nil {
			return err
		}
		dialect := "vegalite"
		switch {
		case strings.HasSuffix(file, ".vg.json"):
			dialect = "vega"
		case strings.HasSuffix(file, ".mmd"):
			dialect = "mermaid"
		}
		chart, _, err := zuzu.Parse(src, gallery.ParseOptions(dialect, theme.LookStandard)...)
		if err != nil {
			return fmt.Errorf("%s: %w", file, err)
		}
		opts := append(gallery.RenderOptions(loader), zuzu.WithMode(theme.Dark))
		first, _, err := chart.Image(ctx, opts...)
		if err != nil {
			return fmt.Errorf("%s: %w", file, err)
		}
		w, h := float64(first.Bounds().Dx()), float64(first.Bounds().Dy())
		scale := min(boxW/w, boxH/h)
		ci, _, err := chart.Image(ctx, append(opts, zuzu.WithScale(scale))...)
		if err != nil {
			return fmt.Errorf("%s: %w", file, err)
		}
		x := gap + i*(boxW+gap) + (boxW-ci.Bounds().Dx())/2
		y := top + (boxH-ci.Bounds().Dy())/2
		draw.Draw(img, image.Rect(x, y, x+ci.Bounds().Dx(), y+ci.Bounds().Dy()), ci, ci.Bounds().Min, draw.Over)
	}
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		return err
	}
	return writeFile(filepath.Join("public", "og.png"), b.Bytes())
}
