package gallery

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Highlights is the group that opens the page of a front end: its best
// examples, before the groups that hold the rest.
const Highlights = "Highlights"

// more is the group of an example that no table names, such as one that a
// new version of the corpus adds.
const more = "More examples"

// showcasePrefix starts the File of an example of the folder showcase.
const showcasePrefix = "showcase/"

// SourcePath returns the path of the source of an example from the root of
// the repository. A source is in the folder showcase, which this repository
// writes, or in the folder examples, which is a copy of the corpus of zuzu.
func SourcePath(file string) string {
	if strings.HasPrefix(file, showcasePrefix) {
		return filepath.FromSlash(file)
	}
	return filepath.Join("examples", filepath.FromSlash(file))
}

// pick is an example that opens the page of its front end.
type pick struct {
	slug string
	// title replaces the title from the name of the file. An example of the
	// folder showcase has a title of its own, so its title here is empty.
	title string
}

// highlights names the examples that open the page of each front end, in the
// order of the page. An example of the folder showcase that the table does
// not name goes after them.
var highlights = map[string][]pick{
	"vega-lite": {
		{"stacked_area_stream", "Streamgraph of unemployment by industry"},
		{"rect_heatmap_weather", "Heatmap of daily temperatures"},
		{"geo_layer_line_london", "The tube lines of London"},
		{"layer_line_co2_concentration", "CO2 concentration by decade"},
		{"bar_diverging_stack_population_pyramid", "Population pyramid"},
		{"layer_candlestick", "Candlestick chart"},
		{"parallel_coordinate", "Parallel coordinates of penguins"},
		{"waterfall_chart", "Waterfall chart"},
		{"area_density_stacked", "Stacked density of body mass"},
		{"line_color_label", "Stock prices with labels on the lines"},
		{"geo_choropleth", "Unemployment by county"},
		{"arc_radial", "Radial plot"},
		{"rect_mosaic_labelled_with_offset", "Mosaic plot of cars"},
		{"layer_ranged_dot", "Life expectancy in 1955 and 2000"},
	},
	"vega": {
		{"sunburst", "Sunburst"},
		{"volcano-contours", "Contours of a volcano"},
		{"u-district-cuisine", "Restaurants along a street"},
		{"contour-plot", "Contour plot of density"},
		{"annual-precipitation", "Annual precipitation of the world"},
		{"word-cloud", "Word cloud"},
		{"county-unemployment", "Unemployment by county"},
		{"arc-diagram", "Arc diagram"},
		{"circle-packing", "Circle packing"},
		{"dorling-cartogram", "Dorling cartogram"},
		{"earthquakes", "Earthquakes on a globe"},
		{"violin-plot", "Violin plot"},
	},
	"mermaid": {
		{slug: "sequence-oauth"},
		{slug: "flowchart-ci-pipeline"},
		{slug: "architecture-web-service"},
		{slug: "er-online-shop"},
		{slug: "class-payment-providers"},
		{slug: "gitgraph-release-train"},
		{slug: "mindmap-observability"},
		{slug: "sankey-site-traffic"},
		{slug: "state-order"},
		{slug: "c4-online-shop"},
		{slug: "gantt-product-launch"},
		{slug: "timeline-web"},
		{slug: "swimlane-purchase"},
		{slug: "flowchart-support-triage"},
		{slug: "quadrant-backlog"},
		{slug: "kanban-sprint"},
	},
	"graphviz": {
		{slug: "microservices"},
		{slug: "library-schema"},
		{slug: "tcp-states"},
		{slug: "unix-family"},
		{slug: "network"},
		{slug: "binary-search-tree"},
		{slug: "build-graph"},
		{slug: "hash-map"},
		{slug: "bridges-of-konigsberg"},
	},
}

// slugGroup is a group of a page and the examples that it holds, by slug.
type slugGroup struct {
	group string
	slugs []string
}

// vegaGroups are the groups of the page of Vega, in order.
var vegaGroups = []slugGroup{
	{"Bars, lines and areas", []string{
		"area-chart", "flight-passengers", "falkensee-population", "grouped-bar-chart",
		"line-chart", "nested-bar-chart", "population-pyramid", "stacked-area-chart", "stacked-bar-chart",
		"top-k-plot", "top-k-plot-with-others", "wheat-and-wages",
	}},
	{"Circles and arcs", []string{"donut-chart", "packed-bubble-chart", "pie-chart", "radar-chart", "radial-plot"}},
	{"Points and regression", []string{
		"barley-trellis-plot", "binned-scatter-plot", "connected-scatter-plot", "error-bars", "labeled-scatter-plot",
		"loess-regression", "parallel-coordinates", "pi-monte-carlo", "regression", "scatter-plot",
		"scatter-plot-null-values",
	}},
	{"Distributions", []string{
		"beeswarm-plot", "box-plot", "density-heatmaps", "dot-plot", "heatmap", "histogram",
		"histogram-null-values", "probability-density", "quantile-quantile-plot", "wheat-plot",
	}},
	{"Trees", []string{"radial-tree-layout", "tree-layout", "treemap"}},
	{"Maps", []string{"distortion-comparison", "projections", "wind-vectors", "world-map"}},
	{"Time", []string{"annual-temperature", "calendar-view", "timelines", "weekly-temperature"}},
}

// graphvizGroups are the groups of the page of Graphviz, in order. A slug
// starts with the number of its test, which the table leaves out.
var graphvizGroups = []slugGroup{
	{"Clusters", []string{"cluster", "nested-clusters", "subgraph-plain", "cluster-edges"}},
	{"Records and tables", []string{
		"records", "records-lr", "html-table", "html-record", "record-groups", "record-groups-lr",
		"same-port-labels", "empty-labels",
	}},
	{"Labels and text", []string{"labels", "html-text", "end-labels", "html-labels", "font-names", "emoji", "links"}},
	{"Shapes", []string{"shapes", "corner-shapes", "polygons", "polygon-defaults"}},
	{"Colors", []string{"colors", "x11-colors", "gradients", "html-gradients", "edge-colors"}},
	{"Edges", []string{
		"arrowheads", "crows-foot", "self-loop", "multi-edge", "strict", "undirected", "ports-compass", "compass",
		"long-edges", "crossings",
	}},
	{"Layout", []string{
		"chain", "tree", "diamond", "cycle", "rankdir-lr", "rankdir-bt", "rankdir-rl", "rank-same", "minlen",
		"constraint", "defaults", "fanout", "fanin", "ranksep", "weights", "bigger", "cycle-source",
		"rank-same-grid", "flat-columns", "rank-balance",
	}},
}

// groupOf returns the group of groups that holds slug, or more.
func groupOf(groups []slugGroup, slug string) string {
	for _, g := range groups {
		for _, s := range g.slugs {
			if s == slug {
				return g.group
			}
		}
	}
	return more
}

// rankOf returns the place of a group in groups, or the place after them.
func rankOf(groups []slugGroup, group string) int {
	for i, g := range groups {
		if g.group == group {
			return i
		}
	}
	return len(groups)
}

// collectShowcase returns the examples of the folder showcase in dir.
func collectShowcase(dir string) ([]Example, error) {
	var all []Example
	for _, f := range []struct{ front, dialect, ext string }{
		{"mermaid", "mermaid", ".mmd"},
		{"graphviz", "dot", ".dot"},
	} {
		paths, err := filepath.Glob(filepath.Join(dir, f.dialect, "*"+f.ext))
		if err != nil {
			return nil, fmt.Errorf("listing the showcase of %s: %w", f.front, err)
		}
		for _, p := range paths {
			src, err := os.ReadFile(p)
			if err != nil {
				return nil, fmt.Errorf("reading an example of the showcase: %w", err)
			}
			title, desc := parseHead(src)
			if title == "" || desc == "" {
				return nil, fmt.Errorf("%s: the comments at the top need a title and a description", p)
			}
			all = append(all, Example{
				Front:       f.front,
				Group:       Highlights,
				Slug:        strings.TrimSuffix(filepath.Base(p), f.ext),
				Title:       title,
				Description: desc,
				File:        showcasePrefix + f.dialect + "/" + filepath.Base(p),
				Dialect:     f.dialect,
			})
		}
	}
	return all, nil
}

// parseHead returns the title and the description that the comments at the
// top of a source of the showcase give, as in "%% title: A CI pipeline".
func parseHead(src []byte) (title, desc string) {
	sc := bufio.NewScanner(bytes.NewReader(src))
	for sc.Scan() {
		line, ok := strings.CutPrefix(sc.Text(), "%% ")
		if !ok {
			line, ok = strings.CutPrefix(sc.Text(), "// ")
		}
		if !ok {
			break
		}
		if s, ok := strings.CutPrefix(line, "title: "); ok {
			title = strings.TrimSpace(s)
		}
		if s, ok := strings.CutPrefix(line, "description: "); ok {
			desc = strings.TrimSpace(s)
		}
	}
	return title, desc
}

// highlight moves the examples that the table highlights names to the group
// Highlights, and gives each one the title of the table. It returns an error for a name that no example has, so that a
// new version of the corpus cannot drop a highlight without a word.
func highlight(all []Example) error {
	index := map[string]int{}
	for i, ex := range all {
		index[ex.Front+"/"+ex.Slug] = i
	}
	for front, picks := range highlights {
		for _, p := range picks {
			i, ok := index[front+"/"+p.slug]
			if !ok {
				return fmt.Errorf("the highlight %s/%s is not in the gallery", front, p.slug)
			}
			all[i].Group = Highlights
			if p.title != "" {
				all[i].Title = p.title
			}
		}
	}
	return nil
}
