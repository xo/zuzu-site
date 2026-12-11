---
title: Compare zuzu with other renderers
description: Charts and diagrams drawn by vega.js, mermaid-cli, Graphviz dot and Matplotlib, next to the same source drawn by zuzu in Go.
sidebar:
  label: Other renderers
tableOfContents: false
---

Each item below shows a chart or a diagram that another program drew, and the same source drawn by zuzu. For Vega, Vega-Lite, Deneb, Mermaid and DOT, the two programs read the same source, and zuzu needs only `zuzu.Parse`. For Matplotlib, the source of zuzu is a Vega-Lite spec of the same data.

zuzu does not copy the look of the other program. It draws its own look, so the colors, the fonts and the spacing differ on purpose. The layout of a diagram can differ too. The image of zuzu follows the mode of this site.

vega.js, mermaid-cli and Graphviz drew their images on 2026-12-11, with the versions that each item names, and `scripts/originals.mjs` of this site draws them again. The Matplotlib images come from the survey of zuzu, which drew the same data with the same calls.

::compare
