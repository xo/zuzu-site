---
title: Data from files
description: Give a zuzu chart its data through a loader, from any fs.FS, or as rows from Go with zuzu.WithValues.
sidebar:
  order: 6
---

zuzu reads no file and makes no request of its own. A spec that names its data by `url` reads it through the loader that you give with `zuzu.WithLoader`. `zuzu.FSLoader` reads each url as a path in an `fs.FS` that you choose:

::program{name="data"}

The loader reads CSV, TSV, JSON and TopoJSON, as the `format` of the spec says. A url with a scheme, such as `https:`, is an error for `FSLoader`. To read from the network, write a `zuzu.LoaderFunc` that decides what to fetch.

## Rows from Go

`zuzu.WithValues` gives the rows of a dataset by its name, with no loader:

```go
rows := []map[string]any{
	{"month": "Jan", "temp": -4},
	{"month": "Feb", "temp": -4},
}
img, report, err := chart.Image(ctx, zuzu.WithValues("table", rows))
```

The spec names the dataset, as in `"data": {"name": "table"}`.

## Time

zuzu reads and writes local dates in the time zone of `zuzu.WithLocation`, and in the zone of the system by default. Give `zuzu.WithLocation(time.UTC)` for a chart that draws the same on every machine. `zuzu.WithNow` sets the time that `now()` returns, and the marker of today of a Mermaid Gantt chart. It is an option of `zuzu.Parse`.
