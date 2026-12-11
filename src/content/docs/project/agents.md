---
title: For coding agents
description: How a coding agent reads this site, the Markdown twins and llms.txt, and the facts of zuzu that an agent needs to write correct code.
sidebar:
  order: 3
---

This site is written for people and for coding agents. Each page has a Markdown twin at its address with `.md`, such as [/guides/mermaid.md](/guides/mermaid.md), with the same text and the same programs. [/llms.txt](/llms.txt) lists the twins, and [/llms-full.txt](/llms-full.txt) holds the guides and the project pages in one file. The twin of a page of the gallery lists each example with the address of its source and of its images.

## Facts for an agent

- The module is `github.com/xo/zuzu`. Install it with `go get github.com/xo/zuzu`.
- `zuzu.Parse(src []byte, opts ...zuzu.Option) (*zuzu.Chart, zuzu.Report, error)` reads Vega, Vega-Lite, Mermaid or DOT, and finds the language from the source. `zuzu.WithDialect` skips the guess.
- `chart.SVG(ctx, w, opts...)` writes SVG and returns the report. `chart.Image(ctx, opts...)` returns an `*image.RGBA` and the report.
- The options of a render are `zuzu.With...` functions: `WithMode`, `WithScheme`, `WithLoader`, `WithValues`, `WithSize`, `WithScale`, `WithLocation`.
- The options of both a parse and a render include `WithLook`, `WithLookFont`, `WithFont`, `WithFonts`, `WithEmoji` and `WithLayout`.
- zuzu reads no file and makes no request. Data by `url` needs `zuzu.WithLoader(zuzu.FSLoader(fsys))`.
- zuzu is pure Go and builds with `CGO_ENABLED=0` and for WebAssembly.

Each program of the guides compiles against the version of zuzu that the home page names, and a test of this site runs each one. Check a name of the API at [pkg.go.dev/github.com/xo/zuzu](https://pkg.go.dev/github.com/xo/zuzu) before you write it.
