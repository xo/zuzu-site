// Command svg draws a Vega spec as SVG, and writes it to chart.svg.
package main

import (
	"context"
	"log"
	"os"

	"github.com/xo/zuzu"
)

func main() {
	ctx := context.Background()
	src := []byte(`{
  "$schema": "https://vega.github.io/schema/vega/v6.json",
  "width": 220,
  "height": 220,
  "data": [{
    "name": "table",
    "values": [
      {"id": "Go", "share": 46},
      {"id": "Rust", "share": 21},
      {"id": "Zig", "share": 12},
      {"id": "C", "share": 21}
    ],
    "transform": [{"type": "pie", "field": "share"}]
  }],
  "scales": [{
    "name": "color",
    "type": "ordinal",
    "domain": {"data": "table", "field": "id"},
    "range": {"scheme": "category10"}
  }],
  "legends": [{"fill": "color", "title": "Language"}],
  "marks": [{
    "type": "arc",
    "from": {"data": "table"},
    "encode": {"enter": {
      "fill": {"scale": "color", "field": "id"},
      "x": {"signal": "width / 2"},
      "y": {"signal": "height / 2"},
      "startAngle": {"field": "startAngle"},
      "endAngle": {"field": "endAngle"},
      "innerRadius": {"value": 50},
      "outerRadius": {"signal": "width / 2"},
      "padAngle": {"value": 0.02},
      "cornerRadius": {"value": 4}
    }}
  }]
}`)
	chart, _, err := zuzu.Parse(src)
	if err != nil {
		log.Fatal(err)
	}
	f, err := os.Create("chart.svg")
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	// SVG writes to any io.Writer, such as a file or an http.ResponseWriter.
	report, err := chart.SVG(ctx, f)
	if err != nil {
		log.Fatal(err)
	}
	for _, issue := range report {
		log.Println(issue)
	}
}
