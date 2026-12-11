---
title: Gallery
description: Hundreds of Vega, Vega-Lite, Deneb, Mermaid and Graphviz examples drawn by zuzu in Go, in any of 187 color schemes and two looks.
sidebar:
  order: 0
  label: Overview
tableOfContents: false
---

Each page of the gallery shows every example of one language, with its source and the image that zuzu drew. The sources are the test corpus of zuzu: the examples of Vega and Vega-Lite, the examples of Deneb, and the fixtures of Mermaid and of Graphviz. zuzu reads each source as it is.

::fronts

## The menus

A page of the gallery has three menus above the examples:

- Mode: the light or the dark mode, or the mode of this site.
- Scheme: one of the color schemes of zuzu.
- Look: the standard look, or the look drawn by hand like Excalidraw.

Check "Side by side" to show each example twice, in two choices of the three menus. The build of the site draws each example in the scheme `zuzu` and the standard look. For another scheme or the look drawn by hand, the page loads zuzu built for WebAssembly, about 8 MB, once, and draws each example in your browser as it comes into view.

## Some examples

::showcase{items="vega-lite/stacked_area_stream vega-lite/layer_line_co2_concentration vega/tree-layout vega/world-map mermaid/mindmap-01-basic mermaid/c4-01-context mermaid/fixtures-10-subgraph mermaid/architecture-01-basic deneb/parliament-chart graphviz/10-cluster vega-lite/rect_heatmap vega-lite/boxplot_minmax_2D_vertical"}
