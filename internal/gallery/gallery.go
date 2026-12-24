// Package gallery finds the examples of the gallery in the folder examples,
// and draws each one with zuzu in each variant that the site serves as a
// file. docs/CONTENT.md says how the site shows them, and D5 says why the
// variants are what they are.
package gallery

import (
	"cmp"
	"encoding/json/v2"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode"

	"github.com/xo/zuzu"
	"github.com/xo/zuzu/graph/mermaid"
)

// Front is a front end of zuzu: a language that zuzu reads. Each front end
// has a page of the gallery.
type Front struct {
	// ID names the page of the front end, as in /gallery/vega-lite/.
	ID string `json:"id"`
	// Title is the name of the language.
	Title string `json:"title"`
	// Original names the program that draws the language upstream.
	Original string `json:"original"`
}

// Fronts are the front ends, in the order of the gallery.
var Fronts = []Front{
	{"vega-lite", "Vega-Lite", "vega-lite.js and vega.js"},
	{"vega", "Vega", "vega.js"},
	{"deneb", "Deneb", "Deneb in Power BI"},
	{"mermaid", "Mermaid", "mermaid.js"},
	{"graphviz", "Graphviz DOT", "Graphviz dot"},
}

// Example is one source of the gallery.
type Example struct {
	// Front is the ID of the front end.
	Front string `json:"front"`
	// Group is the group of the example on the page of its front end, such
	// as "Bar charts" or "Sequence".
	Group string `json:"group"`
	// Slug names the example in its front end. It is unique there, and it
	// is the anchor of the example on the page.
	Slug string `json:"slug"`
	// Title is the name of the example on the page.
	Title string `json:"title"`
	// Description is the description of a spec, or empty.
	Description string `json:"description,omitempty"`
	// File is the path of the source, relative to the folder examples, with
	// forward slashes.
	File string `json:"file"`
	// Dialect is the language of the source, as zuzu names it: vega,
	// vegalite, dot or mermaid.
	Dialect string `json:"dialect"`
}

// DialectOf returns the dialect of zuzu with the name of Example.Dialect.
func DialectOf(name string) zuzu.Dialect {
	switch name {
	case "vega":
		return zuzu.Vega
	case "vegalite":
		return zuzu.VegaLite
	case "dot":
		return zuzu.DOT
	}
	return zuzu.Mermaid
}

// Collect returns the examples in the folder dir, a copy of the corpus of
// zuzu, and in the folder showcase, in the order of the gallery: by front
// end, then by group, then by slug. The highlights keep the order of their
// table.
func Collect(dir, showcase string) ([]Example, error) {
	all, err := collectShowcase(showcase)
	if err != nil {
		return nil, err
	}
	specs := []struct {
		front, folder string
	}{
		{"vega-lite", "vegalite"},
		{"vega", "vega"},
		{"deneb", "deneb"},
	}
	for _, s := range specs {
		paths, err := filepath.Glob(filepath.Join(dir, s.folder, "*.v[gl].json"))
		if err != nil {
			return nil, err
		}
		for _, p := range paths {
			ex, err := specExample(dir, s.front, p)
			if err != nil {
				return nil, err
			}
			all = append(all, ex)
		}
	}
	mmd, err := filepath.Glob(filepath.Join(dir, "mermaid", "*", "*.mmd"))
	if err != nil {
		return nil, err
	}
	for _, p := range mmd {
		ex, err := mermaidExample(dir, p)
		if err != nil {
			return nil, err
		}
		all = append(all, ex)
	}
	dots, err := filepath.Glob(filepath.Join(dir, "dot", "*.dot"))
	if err != nil {
		return nil, err
	}
	for _, p := range dots {
		base := strings.TrimSuffix(filepath.Base(p), ".dot")
		all = append(all, Example{
			Front:   "graphviz",
			Group:   groupOf(graphvizGroups, strings.TrimLeft(base, "0123456789-")),
			Slug:    base,
			Title:   titleOf(base),
			File:    "dot/" + filepath.Base(p),
			Dialect: "dot",
		})
	}
	if err := highlight(all); err != nil {
		return nil, err
	}
	order := map[string]int{}
	for i, f := range Fronts {
		order[f.ID] = i
	}
	slices.SortStableFunc(all, func(a, b Example) int {
		return cmp.Or(
			cmp.Compare(order[a.Front], order[b.Front]),
			cmp.Compare(groupRank(a), groupRank(b)),
			strings.Compare(a.Group, b.Group),
			cmp.Compare(highlightRank(a), highlightRank(b)),
			strings.Compare(a.Slug, b.Slug),
		)
	})
	if err := checkSlugs(all); err != nil {
		return nil, err
	}
	return all, nil
}

// specExample returns the example of the spec of Vega or Vega-Lite at path.
func specExample(dir, front, path string) (Example, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return Example{}, err
	}
	var head struct {
		Description string `json:"description"`
		Title       any    `json:"title"`
	}
	if err := json.Unmarshal(b, &head); err != nil {
		return Example{}, fmt.Errorf("%s: %w", path, err)
	}
	name := filepath.Base(path)
	base := strings.TrimSuffix(strings.TrimSuffix(name, ".vg.json"), ".vl.json")
	ex := Example{
		Front:       front,
		Slug:        base,
		Title:       titleOf(base),
		Description: strings.TrimSpace(head.Description),
		File:        filepath.ToSlash(must(filepath.Rel(dir, path))),
		Dialect:     "vega",
	}
	if strings.HasSuffix(name, ".vl.json") {
		ex.Dialect = "vegalite"
	}
	switch front {
	case "vega-lite":
		ex.Group = liteGroup(base)
	case "vega":
		ex.Group = groupOf(vegaGroups, base)
	default:
		ex.Group = "Deneb"
	}
	return ex, nil
}

// mermaidExample returns the example of the diagram of Mermaid at path. The
// group is the kind of the diagram. A fixture of the folder fixtures takes
// the kind that the reader of zuzu finds.
func mermaidExample(dir, path string) (Example, error) {
	folder := filepath.Base(filepath.Dir(path))
	base := strings.TrimSuffix(filepath.Base(path), ".mmd")
	kind := folder
	if folder == "fixtures" {
		b, err := os.ReadFile(path)
		if err != nil {
			return Example{}, err
		}
		kind = "flowchart"
		if d, err := mermaid.Read(string(b)); err == nil && d.Kind != "" {
			kind = d.Kind
		}
	}
	return Example{
		Front:   "mermaid",
		Group:   kindTitle(kind),
		Slug:    folder + "-" + base,
		Title:   titleOf(base),
		File:    filepath.ToSlash(must(filepath.Rel(dir, path))),
		Dialect: "mermaid",
	}, nil
}

// checkSlugs returns an error when two examples of one front end share a
// slug.
func checkSlugs(all []Example) error {
	seen := map[string]string{}
	for _, ex := range all {
		key := ex.Front + "/" + ex.Slug
		if prev, ok := seen[key]; ok {
			return fmt.Errorf("%s and %s have the same slug %s", prev, ex.File, key)
		}
		seen[key] = ex.File
	}
	return nil
}

// liteGroups maps the first word of the name of a Vega-Lite spec to its
// group, in the order of the page.
var liteGroups = []struct {
	group    string
	prefixes []string
}{
	{"Bar charts", []string{"bar", "stacked", "waterfall", "isotype"}},
	{"Line charts", []string{"line", "trail", "connected", "sequence"}},
	{"Area charts", []string{"area"}},
	{"Scatter and point charts", []string{"point", "circle", "square", "scatter", "tick", "text"}},
	{"Distributions", []string{"histogram", "boxplot", "errorbar", "errorband", "density"}},
	{"Heatmaps", []string{"rect"}},
	{"Arcs and pies", []string{"arc"}},
	{"Maps", []string{"geo"}},
	{"Layers", []string{"layer"}},
	{"Facets and composition", []string{"trellis", "facet", "repeat", "concat", "hconcat", "vconcat", "nested"}},
	{"Transforms", []string{"window", "joinaggregate", "lookup", "sample", "time", "parallel", "embedded"}},
}

// liteGroup returns the group of a Vega-Lite spec from its name.
func liteGroup(base string) string {
	word := strings.FieldsFunc(base, func(r rune) bool { return r == '_' || r == '-' || r == '.' })[0]
	for _, g := range liteGroups {
		if slices.Contains(g.prefixes, word) {
			return g.group
		}
	}
	return more
}

// groupRank returns the place of the group of an example on its page. A
// group that the tables do not name goes after the others.
func groupRank(ex Example) int {
	if ex.Group == Highlights {
		return -1
	}
	switch ex.Front {
	case "vega":
		return rankOf(vegaGroups, ex.Group)
	case "graphviz":
		return rankOf(graphvizGroups, ex.Group)
	}
	if ex.Front == "vega-lite" {
		for i, g := range liteGroups {
			if g.group == ex.Group {
				return i
			}
		}
		return len(liteGroups)
	}
	if ex.Front == "mermaid" {
		if i := slices.Index(mermaidOrder, ex.Group); i >= 0 {
			return i
		}
		return len(mermaidOrder)
	}
	return 0
}

// highlightRank returns the place of an example in the highlights of its
// front end, or the place after them for one that the table does not name.
// It returns 0 for an example of another group.
func highlightRank(ex Example) int {
	if ex.Group != Highlights {
		return 0
	}
	picks := highlights[ex.Front]
	i := slices.IndexFunc(picks, func(p pick) bool { return p.slug == ex.Slug })
	if i < 0 {
		return len(picks)
	}
	return i
}

// mermaidOrder is the order of the kinds of Mermaid on the page: the common
// kinds first.
var mermaidOrder = []string{
	"Flowchart", "Sequence", "Class", "State", "Entity relationship", "Gantt",
	"Pie", "Mindmap", "Timeline", "Git graph", "Journey", "Quadrant", "XY chart",
	"Sankey", "Architecture", "Block", "C4", "Requirement", "Kanban", "Packet",
	"Radar", "Treemap", "Venn", "Swimlane", "Agent flow",
}

// kindTitles names the kinds of Mermaid whose title is not the kind with a
// capital letter.
var kindTitles = map[string]string{
	"er":                 "Entity relationship",
	"erDiagram":          "Entity relationship",
	"classDiagram":       "Class",
	"classDiagram-v2":    "Class",
	"agentflow":          "Agent flow",
	"agentflow-beta":     "Agent flow",
	"swimlane-beta":      "Swimlane",
	"stateDiagram":       "State",
	"stateDiagram-v2":    "State",
	"requirementDiagram": "Requirement",
	"gitgraph":           "Git graph",
	"xychart":            "XY chart",
	"c4":                 "C4",
	"zenuml":             "ZenUML",
	"usecase":            "Use case",
	"treeview":           "Tree view",
	"eventmodeling":      "Event modeling",
	"flowchart":          "Flowchart",
	"graph":              "Flowchart",
}

// kindTitle returns the title of a kind of Mermaid.
func kindTitle(kind string) string {
	if t, ok := kindTitles[kind]; ok {
		return t
	}
	return titleOf(kind)
}

// titleWords spells the words of a name of a file that a title does not
// write in lower case.
var titleWords = map[string]string{
	"1d": "1D", "2d": "2D", "api": "API", "bt": "BT", "ci": "CI", "co2": "CO2", "css": "CSS",
	"csv": "CSV", "er": "ER", "html": "HTML", "iqr": "IQR", "lr": "LR", "rl": "RL", "tb": "TB", "utc": "UTC",
	"x11": "X11", "yaml": "YAML",
}

// titleOf returns a title from a name of a file: the words of the name,
// with a capital letter first and no number in front.
func titleOf(base string) string {
	s := strings.TrimLeftFunc(base, func(r rune) bool { return unicode.IsDigit(r) || r == '-' || r == '_' })
	if s == "" {
		s = base
	}
	s = strings.NewReplacer("_", " ", "-", " ").Replace(s)
	words := strings.Fields(s)
	for i, w := range words {
		if t, ok := titleWords[strings.ToLower(w)]; ok {
			words[i] = t
		}
	}
	r := []rune(strings.Join(words, " "))
	r[0] = unicode.ToUpper(r[0])
	return string(r)
}

// must returns v, and panics on an error that cannot happen.
func must[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}
	return v
}
