---
title: Themes and color schemes
description: Draw a zuzu chart in the light or the dark mode and in any of 187 color schemes, with zuzu.WithMode and zuzu.WithScheme.
sidebar:
  order: 2
---

A theme of zuzu is a mode and a color scheme. The mode, light or dark, sets the background, the text, the grid and the axes. The scheme sets the colors of the data. You choose the two apart, and give either one to a render:

::program{name="themes"}

The same chart draws in each theme. You parse it once, and draw it as many times as you want.

## The schemes

`theme.Schemes` returns the names of the schemes, and `theme.Lookup` finds one by its name. The schemes `zuzu`, `pastel`, `harbor` and `ember` are the schemes of zuzu, and `theme.Zuzu`, `theme.Ember` and the others name them in Go. Most of the other schemes come from the styles of editor themes. The [gallery](/gallery/) draws each example in the scheme that you pick.

::schemes

## A theme in the spec

A spec can choose its own theme, in its config, with the keys of zuzu:

```json
{
  "config": {"zuzu.mode": "dark", "zuzu.scheme": "nord"}
}
```

A Mermaid diagram with a theme in its front matter, such as `theme: forest`, draws in the scheme of that theme, `mermaid-forest`. A mode or a scheme that you give to a render wins over the spec.
