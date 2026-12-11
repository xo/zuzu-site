// Command data draws a spec that names its data by url, through a loader,
// and writes it to line.png.
package main

import (
	"context"
	"image/png"
	"log"
	"os"
	"testing/fstest"

	"github.com/xo/zuzu"
)

func main() {
	ctx := context.Background()
	src := []byte(`{
  "$schema": "https://vega.github.io/schema/vega-lite/v6.json",
  "width": 320,
  "height": 180,
  "data": {"url": "temps.csv"},
  "mark": {"type": "line", "point": true},
  "encoding": {
    "x": {"field": "month", "type": "ordinal", "sort": null, "title": null},
    "y": {"field": "temp", "type": "quantitative", "title": "°C"},
    "color": {"field": "city", "title": null}
  }
}`)
	// zuzu reads no file of its own. Any fs.FS works, such as
	// os.DirFS("data").
	fsys := fstest.MapFS{"temps.csv": {Data: []byte(`month,city,temp
Jan,Oslo,-4
Feb,Oslo,-4
Mar,Oslo,0
Apr,Oslo,5
May,Oslo,11
Jun,Oslo,15
Jan,Rome,8
Feb,Rome,9
Mar,Rome,11
Apr,Rome,14
May,Rome,18
Jun,Rome,22
`)}}
	chart, _, err := zuzu.Parse(src)
	if err != nil {
		log.Fatal(err)
	}
	img, _, err := chart.Image(ctx, zuzu.WithLoader(zuzu.FSLoader(fsys)))
	if err != nil {
		log.Fatal(err)
	}
	f, err := os.Create("line.png")
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		log.Fatal(err)
	}
}
