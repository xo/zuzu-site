---
title: Gallery
description: Hundreds of Vega, Vega-Lite, Deneb, Mermaid and Graphviz examples drawn by zuzu in Go, in any of 187 color schemes and two looks.
sidebar:
  order: 0
  label: Overview
tableOfContents: false
---

Each page of the gallery shows the examples of one language, with the source of each and the image that zuzu drew. A page opens with its highlights. The highlights of Mermaid and of Graphviz are written for this site. The other sources are the test corpus of zuzu: the examples of Vega and Vega-Lite, the examples of Deneb, and small diagrams of Mermaid and of Graphviz that each test one feature. zuzu reads each source as it is.

::fronts

## The menus

A page of the gallery has three menus above the examples:

- Mode: the light or the dark mode, or the mode of this site.
- Scheme: one of the color schemes of zuzu.
- Look: the standard look, or the look drawn by hand like Excalidraw.

Check "Side by side" to show each example twice, in two choices of the three menus. The build of the site draws each example in the scheme `zuzu` and the standard look. For another scheme or the look drawn by hand, the page loads zuzu built for WebAssembly, about 8 MB, once, and draws each example in your browser as it comes into view.

## Some examples

::showcase{items="vega-lite/stacked_area_stream vega-lite/layer_line_co2_concentration vega/volcano-contours mermaid/architecture-web-service mermaid/er-online-shop graphviz/microservices deneb/parliament-chart vega-lite/rect_heatmap_weather mermaid/mindmap-observability vega/earthquakes graphviz/tcp-states mermaid/sankey-site-traffic"}
