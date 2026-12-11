// Command themes draws one chart in two themes: the dark mode with the
// scheme ember, and the light mode with the scheme catppuccin-latte.
package main

import (
	"context"
	"image/png"
	"log"
	"os"

	"github.com/xo/zuzu"
	"github.com/xo/zuzu/theme"
)

func main() {
	ctx := context.Background()
	src := []byte(`{
  "$schema": "https://vega.github.io/schema/vega-lite/v6.json",
  "width": 300,
  "height": 160,
  "data": {"values": [
    {"q": "Q1", "team": "North", "deals": 12}, {"q": "Q1", "team": "South", "deals": 8},
    {"q": "Q2", "team": "North", "deals": 15}, {"q": "Q2", "team": "South", "deals": 11},
    {"q": "Q3", "team": "North", "deals": 9},  {"q": "Q3", "team": "South", "deals": 14},
    {"q": "Q4", "team": "North", "deals": 18}, {"q": "Q4", "team": "South", "deals": 16}
  ]},
  "mark": {"type": "line", "point": true},
  "encoding": {
    "x": {"field": "q", "type": "ordinal", "title": null},
    "y": {"field": "deals", "type": "quantitative"},
    "color": {"field": "team", "title": null}
  }
}`)
	chart, _, err := zuzu.Parse(src)
	if err != nil {
		log.Fatal(err)
	}
	// theme.Lookup finds a scheme by its name. theme.Schemes lists the
	// names.
	latte, ok := theme.Lookup("catppuccin-latte")
	if !ok {
		log.Fatal("no scheme catppuccin-latte")
	}
	write(ctx, chart, "dark-ember.png", zuzu.WithMode(theme.Dark), zuzu.WithScheme(theme.Ember))
	write(ctx, chart, "light-latte.png", zuzu.WithMode(theme.Light), zuzu.WithScheme(latte))
}

// write draws the chart with the options, and writes it as a PNG file.
func write(ctx context.Context, chart *zuzu.Chart, name string, opts ...zuzu.RenderOption) {
	img, _, err := chart.Image(ctx, opts...)
	if err != nil {
		log.Fatal(err)
	}
	f, err := os.Create(name)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		log.Fatal(err)
	}
}
