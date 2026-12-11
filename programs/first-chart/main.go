// Command first-chart draws a bar chart from a Vega-Lite spec, and writes it
// to chart.png.
package main

import (
	"context"
	"image/png"
	"log"
	"os"

	"github.com/xo/zuzu"
)

func main() {
	ctx := context.Background()
	src := []byte(`{
  "$schema": "https://vega.github.io/schema/vega-lite/v6.json",
  "width": 320,
  "height": 180,
  "data": {"values": [
    {"fruit": "Apples", "sold": 28},
    {"fruit": "Bananas", "sold": 55},
    {"fruit": "Cherries", "sold": 43},
    {"fruit": "Dates", "sold": 91},
    {"fruit": "Figs", "sold": 81}
  ]},
  "mark": "bar",
  "encoding": {
    "x": {"field": "fruit", "type": "nominal", "title": null, "axis": {"labelAngle": 0}},
    "y": {"field": "sold", "type": "quantitative"},
    "color": {"field": "fruit", "legend": null}
  }
}`)
	// Parse reads Vega-Lite, Vega, Mermaid or DOT. It finds the language
	// from the source.
	chart, _, err := zuzu.Parse(src)
	if err != nil {
		log.Fatal(err)
	}
	// The report lists each feature of the spec that zuzu did not draw.
	img, report, err := chart.Image(ctx)
	if err != nil {
		log.Fatal(err)
	}
	for _, issue := range report {
		log.Println(issue)
	}
	f, err := os.Create("chart.png")
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		log.Fatal(err)
	}
}
