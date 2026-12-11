---
title: Fonts
description: Draw zuzu charts in IBM Plex Sans, IBM Plex Mono, Inter, IBM Plex Serif, Nunito, or in the fonts of a file system.
sidebar:
  order: 7
---

zuzu draws its text in IBM Plex Sans. Four packages hold four other fonts, each with six faces: `text/mono` holds IBM Plex Mono, `text/humanist` holds Inter, `text/serif` holds IBM Plex Serif and `text/rounded` holds Nunito. Give one with `zuzu.WithFont`, so that zuzu measures and draws the text in it:

::program{name="fonts"}

The SVG embeds the font. A program that does not import the package of a font does not hold the font.

## Fonts of a file system

`zuzu.WithFonts` takes a file system of font files. A text whose font names a family of the files draws in it, and the files also draw each character that the other fonts do not have, such as the characters of Chinese or Japanese. The package `text/system` returns the font folders of the platform:

```go
chart, report, err := zuzu.Parse(src, zuzu.WithFonts(system.Fonts()))
```

The output then depends on the fonts of the machine.
