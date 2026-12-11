---
title: Compatibility
description: How far zuzu agrees with vega.js, which parts of Vega, Vega-Lite, Mermaid 12.3 and DOT it reads, and what it leaves out.
sidebar:
  order: 2
---

zuzu runs static Vega: Vega without the events of a mouse or a keyboard, and the Vega-Lite that compiles to it. A test corpus measures how far zuzu agrees with vega.js. The corpus holds 579 Vega-Lite specs, 87 Vega specs and 13 Deneb specs. 540 of them bind no event and the corpus holds all of their data, and those 540 are the specs of the gallery.

For each spec, the test compares the datasets, the scales and the marks of zuzu with those of vega.js 6.4.0. A Vega-Lite spec runs there as the Vega spec that vega-lite.js 6.5.0 compiled. A second test runs the 470 Vega-Lite specs through the compiler of zuzu. Neither test compares the look, because zuzu draws its own look. For zuzu 0.12:

| What | zuzu agrees with vega.js |
| --- | --- |
| Specs, run as Vega | 540 of 540 |
| Datasets | all 1215 |
| Scales | all 1367 |
| Marks | all 3993 |
| Vega-Lite specs, compiled by zuzu | 464 of 470 |
| Scales of those Vega-Lite specs | all 1193 |

## What zuzu leaves out

- The events of a mouse and a keyboard, and the signals that bind them. A spec that binds an event draws its first state.
- A feature that zuzu does not support goes in the report, and in the strict mode it is an error. zuzu never drops a feature without a word.
- A spec reads data only through the loader that you give. zuzu makes no request of its own.

## Mermaid and DOT

zuzu reads every kind of diagram of Mermaid 12.3, and the DOT language of Graphviz. It lays out a graph with its own layered layout, or with its copy of dagre, or with ELK from the module `github.com/xo/zuzu/elk`. [docs/DIAGRAMS.md](https://github.com/xo/zuzu/blob/main/docs/DIAGRAMS.md) lists each part of each language that zuzu reads, and what it does with the rest.

## Same output everywhere

The same spec, data, theme, fonts and time zone give the same bytes on every machine of one architecture. A spec that asks for random numbers draws the same when you give a source with `zuzu.WithRandom`.
