---
title: Mermaid diagrams
description: Render Mermaid diagrams to SVG or PNG in Go with zuzu, with no browser and no Node.js. zuzu reads every kind of diagram of Mermaid 12.3.
sidebar:
  order: 4
---

zuzu reads the text of a Mermaid diagram and draws it in Go. It needs no browser, no Node.js and no headless Chrome. It reads every kind of diagram of Mermaid 12.3: flowcharts, sequence, class, state and entity relationship diagrams, Gantt charts, pie charts, mind maps, timelines, git graphs, C4, architecture, and more.

::program{name="mermaid"}

`zuzu.Parse` finds a Mermaid diagram by its first word, such as `flowchart` or `sequenceDiagram`. To skip the guess, give the dialect:

```go
chart, report, err := zuzu.Parse(src, zuzu.WithDialect(zuzu.Mermaid))
```

## Icons, math and emoji

- A diagram that names icons, such as `fa:fa-user` or the icons of an architecture diagram, draws them from a pack that you give with `zuzu.WithIcons("fa", fa.Pack())`. The packs are in `github.com/xo/zuzu/icons`.
- A label with math between `$$` draws it with the math of KaTeX when you give `zuzu.WithMath(math.Font())`, from the package `text/math`.
- An emoji draws in color when you give `zuzu.WithEmoji(emoji.Font())`, from the package `text/emoji`.

Without the option, zuzu draws the label as its source, and the report says so.

## The layout

zuzu lays out a flowchart with its own layered layout, `zuzu.layered`. `zuzu.WithLayout("dagre")` uses its copy of dagre, the layout of Mermaid before version 12. The module `github.com/xo/zuzu/elk` adds ELK, the default layout of many kinds of Mermaid 12.3, under the EPL-2.0:

```go
chart, report, err := zuzu.Parse(src, zuzu.WithLayoutEngine(elk.Layout()))
```

With the engine of ELK, a diagram that sets no layout, in a kind whose default layout in Mermaid 12.3 is ELK, draws with ELK. Without it, the diagram draws with `zuzu.layered`. The gallery of this site draws without ELK.

The [Mermaid gallery](/gallery/mermaid/) shows each kind, and [Compare](/compare/) puts zuzu next to mermaid-cli.
