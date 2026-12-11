// Command graphviz draws a graph in the DOT language of Graphviz, and writes
// it to graph.png.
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
	src := []byte(`digraph build {
  rankdir=LR
  node [shape=box]
  subgraph cluster_front {
    label="front ends"
    vegalite [label="Vega-Lite"]
    mermaid [label="Mermaid"]
    dot [label="DOT"]
  }
  vega [label="Vega spec"]
  vegalite -> vega
  mermaid -> vega
  dot -> vega
  vega -> scene
  scene -> svg
  scene -> png
}`)
	chart, _, err := zuzu.Parse(src)
	if err != nil {
		log.Fatal(err)
	}
	img, _, err := chart.Image(ctx)
	if err != nil {
		log.Fatal(err)
	}
	f, err := os.Create("graph.png")
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		log.Fatal(err)
	}
}
