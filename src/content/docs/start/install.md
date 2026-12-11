---
title: Install zuzu
description: Add zuzu to a Go module. zuzu is pure Go, so it needs no cgo, no C library and no browser.
sidebar:
  order: 1
---

zuzu is the Go module `github.com/xo/zuzu`. Add it to your module:

```bash
go get github.com/xo/zuzu
```

zuzu is pure Go. It builds with `CGO_ENABLED=0`, for every platform that Go builds for, and for WebAssembly. It reads no file and makes no request of its own. A spec that names its data by `url` reads it through a loader that you give, as [Data from files](/guides/data/) shows.

## What the module holds

The package `zuzu` reads a spec and draws it. These packages hold the rest:

| Package | What it holds |
| --- | --- |
| `github.com/xo/zuzu/theme` | the modes, the color schemes and the looks |
| `github.com/xo/zuzu/text/excalifont` | Excalifont, the font of the look drawn by hand |
| `github.com/xo/zuzu/text/mono`, `humanist`, `serif`, `rounded` | four more fonts: IBM Plex Mono, Inter, IBM Plex Serif and Nunito |
| `github.com/xo/zuzu/text/emoji` | Noto Color Emoji |
| `github.com/xo/zuzu/icons/...` | packs of icons for Mermaid, such as `fa`, `mdi` and `carbon` |
| `github.com/xo/zuzu/elk` | the layout engine ELK, in a module of its own under the EPL-2.0 |

A font or a pack of icons is in a package of its own. A program that does not import the package does not hold its data.

The API reference is at [pkg.go.dev/github.com/xo/zuzu](https://pkg.go.dev/github.com/xo/zuzu).
