---
title: SVG and PNG
description: Write a chart as SVG with Chart.SVG, or draw it as an image with Chart.Image, from a Vega spec in Go.
sidebar:
  order: 1
---

zuzu draws a chart two ways. `Chart.SVG` writes SVG to an `io.Writer`. `Chart.Image` draws an `*image.RGBA`, which `image/png` writes as a PNG. Both take the same options.

This program reads a Vega spec, a donut chart, and writes `chart.svg`:

::program{name="svg"}

## The text of an SVG

The SVG names its font, IBM Plex Sans, and does not embed it. A viewer that does not have the font draws the text in another one, which can be wider or narrower than the font that zuzu measured. This site serves IBM Plex Sans, so the SVG above draws in it.

`Chart.Image` draws the text in the fonts that zuzu bundles, so the PNG looks the same everywhere. A font that you give with `zuzu.WithFont`, or the font of the look drawn by hand, is embedded in the SVG, as [Fonts](/guides/fonts/) shows.

## The size and the scale

`zuzu.WithSize(width, height)` sets the size of the chart, as the `width` and the `height` of the spec do. `zuzu.WithScale(2)` draws the image at twice the size, for a screen of high density:

```go
img, report, err := chart.Image(ctx, zuzu.WithScale(2))
```

`zuzu.WithBackground` sets the color behind the chart. A transparent color gives an image with no background.
