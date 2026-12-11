// Command fonts draws a chart in IBM Plex Mono, one of the fonts that zuzu
// bundles in a package of its own, and writes it to mono.png.
package main

import (
	"context"
	"image/png"
	"log"
	"os"

	"github.com/xo/zuzu"
	"github.com/xo/zuzu/text/mono"
)

func main() {
	ctx := context.Background()
	src := []byte(`{
  "$schema": "https://vega.github.io/schema/vega-lite/v6.json",
  "width": 300,
  "height": 150,
  "title": "p99 latency by service",
  "data": {"values": [
    {"service": "auth", "ms": 41}, {"service": "billing", "ms": 87},
    {"service": "search", "ms": 132}, {"service": "upload", "ms": 64}
  ]},
  "mark": "bar",
  "encoding": {
    "y": {"field": "service", "type": "nominal", "title": null, "sort": "-x"},
    "x": {"field": "ms", "type": "quantitative", "title": "milliseconds"}
  }
}`)
	// WithFont goes to Parse, so that zuzu measures the text in the font.
	chart, _, err := zuzu.Parse(src, zuzu.WithFont(mono.Font()))
	if err != nil {
		log.Fatal(err)
	}
	img, _, err := chart.Image(ctx)
	if err != nil {
		log.Fatal(err)
	}
	f, err := os.Create("mono.png")
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		log.Fatal(err)
	}
}
