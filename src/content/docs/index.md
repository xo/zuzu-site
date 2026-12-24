---
title: "zuzu: charts and diagrams in pure Go"
description: zuzu draws charts and diagrams in pure Go, with no cgo and no browser. It reads Vega, Vega-Lite, Deneb, Mermaid and Graphviz DOT, and writes SVG or PNG.
tableOfContents: false
prev: false
next: false
hero:
  tagline: Charts and diagrams in pure Go, with no cgo and no browser. zuzu reads Vega, Vega-Lite, Mermaid and Graphviz DOT, and writes SVG or PNG in a look of its own.
  image:
    file: ../../assets/logo.svg
    alt: The zuzu logo
  actions:
    - text: Draw your first chart
      link: /start/first-chart/
      icon: right-arrow
    - text: See the gallery
      link: /gallery/
      variant: secondary
    - text: GitHub
      link: https://github.com/xo/zuzu
      icon: external
      variant: minimal
---

zuzu is a Go library. You give it a spec, which says what to draw from which data, and zuzu draws it. The spec is the JSON of [Vega](https://vega.github.io/vega/) or [Vega-Lite](https://vega.github.io/vega-lite/), or the text of a [Mermaid](https://mermaid.js.org/) diagram or a [Graphviz](https://graphviz.org/) graph. zuzu writes SVG, or draws a PNG with its own renderer. It needs no browser, no Node.js and no C library, so it works in a server, a command line tool, a test or WebAssembly.

```bash
go get github.com/xo/zuzu
```

::showcase{items="vega-lite/layer_line_co2_concentration mermaid/sequence-oauth vega/sunburst graphviz/library-schema vega-lite/geo_choropleth mermaid/gitgraph-release-train deneb/sankey-chart mermaid/architecture-web-service"}

## Three lines of Go

`zuzu.Parse` reads any of the languages. It finds the language from the source. `Chart.SVG` writes the chart, and `Chart.Image` draws it as an image:

```go
chart, report, err := zuzu.Parse(src)
// ...
report, err = chart.SVG(ctx, w)
img, report, err := chart.Image(ctx)
```

The report lists each feature of the spec that zuzu did not draw. zuzu never drops a feature without a word. [Your first chart](/start/first-chart/) is a complete program.

## What zuzu reads

::fronts

zuzu runs static Vega: Vega without the events of a mouse or a keyboard, and the Vega-Lite that compiles to it. All 540 specs of its test corpus agree with vega.js when they run as Vega, and 464 of the 470 Vega-Lite specs agree when zuzu compiles them itself. [Compatibility](/project/compatibility/) has the numbers and the limits.

## A look of its own

zuzu does not copy the look of Vega or of Mermaid. It draws its own look, with a light and a dark mode, and 187 color schemes that you swap apart from the mode, such as `catppuccin`, `gruvbox`, `tokyonight` and `solarized`. It can also draw any chart or diagram as if by hand, in the look of Excalidraw. The [gallery](/gallery/) draws every example in any scheme and either look, next to each other if you want.

## For coding agents

Every page of this site has a Markdown twin at its address with `.md`, such as [/start/first-chart.md](/start/first-chart.md). [/llms.txt](/llms.txt) lists them, and [/llms-full.txt](/llms-full.txt) holds the guides in one file. Each program on the site compiles against the version of zuzu that the site names. [For coding agents](/project/agents/) says more.
