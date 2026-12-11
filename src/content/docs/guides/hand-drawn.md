---
title: The hand-drawn look
description: Draw any zuzu chart or diagram as if by hand, in the look of Excalidraw, with zuzu.WithLook and Excalifont.
sidebar:
  order: 3
---

`zuzu.WithLook(theme.LookExcalidraw)` draws each mark as if by hand, as Excalidraw does. It works for every chart and every diagram. The look keeps the colors of the mode and the scheme, and changes the shapes and the font.

::program{name="hand-drawn"}

## The font of the look

The package `text/excalifont` holds Excalifont, the font of the look. Give it with `zuzu.WithLookFont`, so that zuzu measures and draws the text in it. Without it, the look draws in the standard font, and the report says so.

The look and its font go to `zuzu.Parse`, because a diagram of Mermaid or of DOT lays out its text when it parses. A program that does not import `text/excalifont` does not hold the font.

The SVG of the look embeds Excalifont, so a viewer draws the text in it. A Mermaid diagram with `look: handDrawn` in its front matter draws in the look by itself.

## The seed

The strokes of the look come from random numbers with a fixed seed, so a chart draws the same each time. `zuzu.WithLookSeed` changes the seed, and the strokes with it.
