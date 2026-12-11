---
title: Your first chart
description: A complete Go program that reads a Vega-Lite spec with zuzu.Parse and writes a bar chart as a PNG file.
sidebar:
  order: 2
---

This program draws a bar chart from a Vega-Lite spec, and writes it to `chart.png`. Put it in the folder of a module that requires zuzu, and run it with `go run .`:

::program{name="first-chart"}

## What the program does

1. `zuzu.Parse` reads the spec. It finds the language from the source: the `$schema` of a Vega or a Vega-Lite spec, or the first word of a Mermaid diagram or a DOT graph. A `Chart` does not change after `Parse`, so many goroutines can draw one `Chart` at the same time.
2. `Chart.Image` draws the chart as an `*image.RGBA`, with the renderer of zuzu. It draws the text in the fonts that zuzu bundles, so the image is the same on every machine of one architecture.
3. The report lists each feature of the spec that zuzu did not draw. It is empty here.

## The strict mode

By default zuzu draws what it can, and the report lists the rest. With `zuzu.WithStrict(true)`, a feature that zuzu does not support is an error:

```go
chart, _, err := zuzu.Parse(src, zuzu.WithStrict(true))
```

## Next

- [SVG and PNG](/guides/svg-and-png/) writes the same chart as SVG.
- [Themes and color schemes](/guides/themes/) draws it in the dark mode.
- The [gallery](/gallery/) shows hundreds of specs that zuzu draws.
