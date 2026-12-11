package main

import (
	"cmp"
	"context"
	"encoding/json/v2"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/xo/zuzu"
	"github.com/xo/zuzu/theme"

	"github.com/xo/zuzu-site/internal/gallery"
)

// compareItem is the file item.json of a folder of compare: one chart or
// diagram that another program drew, and the same thing in zuzu.
// docs/CONTENT.md says how to add one.
type compareItem struct {
	// ID is the name of the folder. cmd/gen sets it.
	ID string `json:"id,omitzero"`
	// Order places the item on the page, smallest first.
	Order int `json:"order"`
	// Title names the chart or the diagram.
	Title string `json:"title"`
	// Summary is one sentence on what the item shows.
	Summary string `json:"summary"`
	// Draw says how scripts/originals.mjs draws original.svg: mmdc, dot,
	// vega, vegalite, or copy for an original that it does not draw.
	Draw string `json:"draw"`
	// Tool is the other program, and Version its version.
	Tool    string `json:"tool"`
	Version string `json:"version"`
	// Command is how the other program drew original.svg.
	Command string `json:"command"`
	// ToolSource is the file of the source of the other program, when zuzu
	// reads another one, such as a program of Matplotlib. It is empty when
	// both read Source.
	ToolSource string `json:"toolSource,omitzero"`
	// ToolLang is the language of ToolSource, for its code block.
	ToolLang string `json:"toolLang,omitzero"`
	// Source is the file that zuzu reads.
	Source string `json:"source"`
	// Dialect is the dialect of Source, as gallery.Example names it.
	Dialect string `json:"dialect"`
	// Lang is the language of Source, for its code block.
	Lang string `json:"lang"`
	// Note says what differs, in a sentence or two.
	Note string `json:"note"`

	// The fields below are written by cmd/gen.

	// SourceText and ToolSourceText hold the text of the two sources.
	SourceText     string `json:"sourceText,omitzero"`
	ToolSourceText string `json:"toolSourceText,omitzero"`
	// Sizes holds the width and the height of original and of each drawing
	// of zuzu, by name.
	Sizes map[string][2]float64 `json:"sizes,omitzero"`
	// Issues are the issues of the report of zuzu.
	Issues []string `json:"issues,omitzero"`
}

// compareData is the file compare.json.
type compareData struct {
	Items []*compareItem `json:"items"`
}

// drawCompare reads each folder of compare, copies its original to
// public/compare/<id>/original.svg, and draws its source with zuzu in the
// light and the dark mode.
func drawCompare(ctx context.Context) (*compareData, error) {
	out := filepath.Join("public", "compare")
	if err := os.RemoveAll(out); err != nil {
		return nil, err
	}
	paths, err := filepath.Glob(filepath.Join("compare", "*", "item.json"))
	if err != nil {
		return nil, err
	}
	data := &compareData{}
	for _, p := range paths {
		dir := filepath.Dir(p)
		b, err := os.ReadFile(p)
		if err != nil {
			return nil, err
		}
		it := &compareItem{}
		if err := json.Unmarshal(b, it); err != nil {
			return nil, fmt.Errorf("%s: %w", p, err)
		}
		it.ID = filepath.Base(dir)
		if err := drawItem(ctx, dir, filepath.Join(out, it.ID), it); err != nil {
			return nil, fmt.Errorf("%s: %w", dir, err)
		}
		data.Items = append(data.Items, it)
	}
	sortItems(data.Items)
	return data, nil
}

// drawItem copies the original of a comparison and draws it with zuzu.
func drawItem(ctx context.Context, dir, out string, it *compareItem) error {
	src, err := os.ReadFile(filepath.Join(dir, it.Source))
	if err != nil {
		return err
	}
	it.SourceText = string(src)
	if it.ToolSource != "" {
		b, err := os.ReadFile(filepath.Join(dir, it.ToolSource))
		if err != nil {
			return err
		}
		it.ToolSourceText = string(b)
	}
	orig, err := os.ReadFile(filepath.Join(dir, "original.svg"))
	if err != nil {
		return err
	}
	if err := writeFile(filepath.Join(out, "original.svg"), orig); err != nil {
		return err
	}
	it.Sizes = map[string][2]float64{}
	w, h := svgSize(orig)
	it.Sizes["original"] = [2]float64{w, h}
	// A source names its data by url, relative to the folder examples, as
	// the specs of the gallery do.
	loader := zuzu.FSLoader(os.DirFS("examples"))
	seen := map[string]bool{}
	for _, mode := range []theme.Mode{theme.Light, theme.Dark} {
		name := "zuzu-" + gallery.ModeName(mode)
		ropts := append(gallery.RenderOptions(loader), zuzu.WithMode(mode))
		d, report, err := gallery.Draw(ctx, src, it.Dialect, theme.LookStandard, gallery.Prefix("compare", it.ID, name), nil, ropts)
		for _, is := range report {
			if msg := is.Error(); !seen[msg] {
				seen[msg] = true
				it.Issues = append(it.Issues, msg)
			}
		}
		if err != nil {
			return err
		}
		if err := writeFile(filepath.Join(out, name+".svg"), d.SVG); err != nil {
			return err
		}
		it.Sizes[name] = [2]float64{d.Width, d.Height}
	}
	return nil
}

// sortItems sorts the items by their order, then by their id.
func sortItems(items []*compareItem) {
	slices.SortFunc(items, func(a, b *compareItem) int {
		return cmp.Or(cmp.Compare(a.Order, b.Order), strings.Compare(a.ID, b.ID))
	})
}

// svgSize returns the size of an SVG from its width and height, or from its
// viewBox when they are missing or not in pixels.
func svgSize(svg []byte) (float64, float64) {
	if w, h := gallery.Size(svg); w > 0 {
		return w, h
	}
	s := string(svg)
	i := strings.Index(s, `viewBox="`)
	if i < 0 {
		return 0, 0
	}
	var x, y, w, h float64
	if _, err := fmt.Sscanf(s[i+len(`viewBox="`):], "%g %g %g %g", &x, &y, &w, &h); err != nil {
		return 0, 0
	}
	return w, h
}
