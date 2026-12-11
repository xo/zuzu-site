// Command mermaid draws a Mermaid sequence diagram, and writes it to
// sequence.png.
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
	src := []byte(`sequenceDiagram
  participant App
  participant zuzu
  participant okage
  App->>zuzu: Parse(src)
  zuzu-->>App: *Chart
  App->>zuzu: chart.Image(ctx)
  zuzu->>okage: draw the scene
  okage-->>zuzu: pixels
  zuzu-->>App: *image.RGBA
  Note over App,okage: No browser and no cgo`)
	// Parse finds a diagram of Mermaid by its first word.
	chart, _, err := zuzu.Parse(src)
	if err != nil {
		log.Fatal(err)
	}
	img, _, err := chart.Image(ctx)
	if err != nil {
		log.Fatal(err)
	}
	f, err := os.Create("sequence.png")
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		log.Fatal(err)
	}
}
