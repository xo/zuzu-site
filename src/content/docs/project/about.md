---
title: About zuzu
description: What zuzu is, how it draws a chart in four stages, its license, and where to find its code and its decisions.
sidebar:
  order: 1
---

zuzu is a Go library that draws charts and diagrams from a declarative spec. It is open source under the MIT license, at [github.com/xo/zuzu](https://github.com/xo/zuzu). It is a project of the [xo](https://github.com/xo) organization, with [usql](https://github.com/xo/usql) and [okage](https://github.com/xo/okage).

## Four stages

zuzu draws a chart in four stages. Each stage hands the next one a value that can be written as JSON:

1. A front end reads Vega, Vega-Lite, DOT or Mermaid, and gives a spec in the shape of a Vega spec.
2. The runtime loads the data, runs the transforms and the expressions, builds the scales, and lays out the axes and the legends.
3. The result is a scene graph: a tree of shapes with their final places, sizes and colors.
4. A renderer writes the scene graph as SVG, or draws it with [okage](https://github.com/xo/okage), a port of resvg and tiny-skia to pure Go.

zuzu follows the documented behavior of Vega and is not a port of its code. A feature that Vega does not have takes a name that starts with `zuzu.`.

## Where to read more

| What | Where |
| --- | --- |
| The API | [pkg.go.dev/github.com/xo/zuzu](https://pkg.go.dev/github.com/xo/zuzu) and [docs/API.md](https://github.com/xo/zuzu/blob/main/docs/API.md) |
| The plan and the open questions | [docs/PLAN.md](https://github.com/xo/zuzu/blob/main/docs/PLAN.md) |
| Why something is the way it is | [docs/decisions](https://github.com/xo/zuzu/blob/main/docs/decisions/README.md) |
| What DOT and Mermaid features zuzu reads | [docs/DIAGRAMS.md](https://github.com/xo/zuzu/blob/main/docs/DIAGRAMS.md) |
| The look, the modes and the schemes | [docs/STYLE.md](https://github.com/xo/zuzu/blob/main/docs/STYLE.md) |
| The releases | [github.com/xo/zuzu/releases](https://github.com/xo/zuzu/releases) |

The source of this site is at [github.com/xo/zuzu-site](https://github.com/xo/zuzu-site).
