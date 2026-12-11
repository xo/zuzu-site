---
title: Graphviz DOT
description: Draw graphs in the DOT language of Graphviz in pure Go with zuzu, with no cgo and no Graphviz program.
sidebar:
  order: 5
---

zuzu reads the DOT language of Graphviz and lays out the graph in pure Go. It needs no Graphviz program and no cgo.

::program{name="graphviz"}

zuzu reads directed and undirected graphs, subgraphs and clusters, the attributes of nodes, edges and graphs, such as `rankdir`, `shape`, `label`, `color` and `style`, and HTML labels. It lays out the graph with its layered layout, as `dot` does. [docs/DIAGRAMS.md](https://github.com/xo/zuzu/blob/main/docs/DIAGRAMS.md) lists what it reads.

The [Graphviz gallery](/gallery/graphviz/) shows the graphs of its tests, and [Compare](/compare/) puts zuzu next to `dot`.
