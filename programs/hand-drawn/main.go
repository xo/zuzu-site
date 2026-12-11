// Command hand-drawn draws a Mermaid flowchart as if by hand, in the look
// like Excalidraw, and writes it to sketch.png.
package main

import (
	"context"
	"image/png"
	"log"
	"os"

	"github.com/xo/zuzu"
	"github.com/xo/zuzu/text/excalifont"
	"github.com/xo/zuzu/theme"
)

func main() {
	ctx := context.Background()
	src := []byte(`flowchart LR
  A[Idea] --> B{Worth it?}
  B -- yes --> C[Sketch it]
  B -- no --> D[Sleep on it]
  D --> A
  C --> E((Ship))`)
	// The look and its font go to Parse, because a diagram lays out its
	// text when it parses. Excalifont is in its own package, so a program
	// that does not draw by hand does not hold it.
	chart, _, err := zuzu.Parse(src,
		zuzu.WithLook(theme.LookExcalidraw),
		zuzu.WithLookFont(theme.LookExcalidraw, excalifont.Font()),
	)
	if err != nil {
		log.Fatal(err)
	}
	img, _, err := chart.Image(ctx)
	if err != nil {
		log.Fatal(err)
	}
	f, err := os.Create("sketch.png")
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		log.Fatal(err)
	}
}
