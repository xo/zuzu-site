// Command gen draws the images of the site with zuzu, and writes the data
// that the pages read. Run it in the root of the repository before a build:
//
//	go run ./cmd/gen
//
// It writes these files, which git ignores:
//
//   - public/gallery/<front>/<slug>/<variant>.svg: each example of the
//     folder examples in each variant of gallery.Variants.
//   - public/examples/: a copy of the folder examples, which the gallery
//     links to and the WebAssembly renderer reads.
//   - public/compare/<id>/: the images of each comparison of the folder
//     compare.
//   - public/programs/<name>/: the images that the programs of the folder
//     programs write.
//   - public/og.png: the social image of the pages.
//   - src/data/generated/gallery.json, compare.json and site.json: the data
//     of the gallery, of the comparisons, and of zuzu.
//
// docs/CONTENT.md says how the pages use them.
package main

import (
	"context"
	"encoding/json/v2"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/xo/zuzu"
	"github.com/xo/zuzu/icons/carbon"
	"github.com/xo/zuzu/icons/fa"
	"github.com/xo/zuzu/icons/k8s"
	"github.com/xo/zuzu/icons/mdi"
	"github.com/xo/zuzu/text/emoji"
	"github.com/xo/zuzu/theme"

	"github.com/xo/zuzu-site/internal/gallery"
)

func main() {
	jobs := flag.Int("j", max(1, runtime.NumCPU()/2), "the number of examples to draw at the same time")
	only := flag.String("only", "", "draw only the examples whose file holds this text")
	flag.Parse()
	if err := run(context.Background(), *jobs, *only); err != nil {
		fmt.Fprintln(os.Stderr, "gen:", err)
		os.Exit(1)
	}
}

// run draws every image and writes every file of data.
func run(ctx context.Context, jobs int, only string) error {
	start := time.Now()
	version, err := zuzuVersion()
	if err != nil {
		return err
	}
	if err := copyTree("examples", filepath.Join("public", "examples")); err != nil {
		return err
	}
	if err := copyTree("showcase", filepath.Join("public", "examples", "showcase")); err != nil {
		return err
	}
	g, err := drawGallery(ctx, jobs, only)
	if err != nil {
		return err
	}
	g.Version = version
	if err := writeJSON(filepath.Join("src", "data", "generated", "gallery.json"), g); err != nil {
		return err
	}
	comparisons, err := drawCompare(ctx)
	if err != nil {
		return err
	}
	if err := writeJSON(filepath.Join("src", "data", "generated", "compare.json"), comparisons); err != nil {
		return err
	}
	if err := copyPrograms(); err != nil {
		return err
	}
	if err := writeOG(ctx); err != nil {
		return err
	}
	site := siteData{Version: version, Schemes: schemes(), Examples: len(g.Examples)}
	for _, f := range gallery.Fronts {
		site.Fronts = append(site.Fronts, frontCount{Front: f, Count: g.count(f.ID)})
	}
	if err := writeJSON(filepath.Join("src", "data", "generated", "site.json"), site); err != nil {
		return err
	}
	failed := 0
	for _, ex := range g.Examples {
		if len(ex.Errors) > 0 {
			failed++
		}
	}
	fmt.Printf("gen: drew %d examples in %d variants, %d with an error, and %d comparisons, with zuzu %s, in %s\n",
		len(g.Examples), len(gallery.Variants), failed, len(comparisons.Items), version, time.Since(start).Round(time.Millisecond))
	return nil
}

// galleryData is the file gallery.json.
type galleryData struct {
	// Version is the version of zuzu that drew the images.
	Version string `json:"version"`
	// Variants names the files of each example, such as light-standard.
	Variants []string `json:"variants"`
	// Examples are the examples, in the order of the gallery.
	Examples []*exampleData `json:"examples"`
}

// count returns the number of examples of a front end.
func (g *galleryData) count(front string) int {
	n := 0
	for _, ex := range g.Examples {
		if ex.Front == front {
			n++
		}
	}
	return n
}

// exampleData is an example and what zuzu drew from it.
type exampleData struct {
	gallery.Example
	// Sizes holds the width and the height of each variant, by name.
	Sizes map[string][2]float64 `json:"sizes"`
	// Issues are the issues of the report of zuzu: the features of the
	// source that zuzu did not draw, with no repeats.
	Issues []string `json:"issues,omitempty"`
	// Errors are the errors of the variants that zuzu could not draw.
	Errors []string `json:"errors,omitempty"`
	// Live reports whether the WebAssembly renderer of the page can draw
	// the example. It leaves out the font of the emoji, so an example with
	// an emoji shows only the files of the variants.
	Live bool `json:"live"`
}

// hasEmoji reports whether a source holds a character that only the font
// of the emoji draws.
func hasEmoji(src []byte) bool {
	for _, r := range string(src) {
		if r >= 0x1F000 || (r >= 0x2600 && r <= 0x27BF) {
			return true
		}
	}
	return false
}

// drawGallery draws each example of the folders examples and showcase in
// each variant.
func drawGallery(ctx context.Context, jobs int, only string) (*galleryData, error) {
	all, err := gallery.Collect("examples", "showcase")
	if err != nil {
		return nil, err
	}
	if err := os.RemoveAll(filepath.Join("public", "gallery")); err != nil {
		return nil, err
	}
	g := &galleryData{}
	for _, v := range gallery.Variants {
		g.Variants = append(g.Variants, v.Name())
	}
	loader := zuzu.FSLoader(os.DirFS("examples"))
	sem := make(chan struct{}, jobs)
	var wg sync.WaitGroup
	for _, ex := range all {
		if only != "" && !strings.Contains(ex.File, only) {
			continue
		}
		e := &exampleData{Example: ex, Sizes: map[string][2]float64{}}
		g.Examples = append(g.Examples, e)
		sem <- struct{}{}
		wg.Go(func() {
			defer func() { <-sem }()
			drawExample(ctx, loader, e)
		})
	}
	wg.Wait()
	return g, nil
}

// drawExample draws one example in each variant, and writes each SVG.
func drawExample(ctx context.Context, loader zuzu.Loader, e *exampleData) {
	src, err := os.ReadFile(gallery.SourcePath(e.File))
	if err != nil {
		e.Errors = append(e.Errors, err.Error())
		return
	}
	e.Live = !hasEmoji(src)
	popts := []zuzu.Option{zuzu.WithEmoji(emoji.Font())}
	seen := map[string]bool{}
	for _, v := range gallery.Variants {
		ropts := append(gallery.RenderOptions(loader),
			zuzu.WithMode(v.Mode),
			zuzu.WithIcons("fa", fa.Pack()),
			zuzu.WithIcons("mdi", mdi.Pack()),
			zuzu.WithIcons("carbon", carbon.Pack()),
			zuzu.WithIcons("k8s", k8s.Pack()),
			zuzu.WithEmoji(emoji.Font()),
		)
		prefix := gallery.Prefix(e.Front, e.Slug, v.Name())
		d, report, err := gallery.Draw(ctx, src, e.Dialect, v.Look, prefix, popts, ropts)
		for _, is := range report {
			if msg := is.Error(); !seen[msg] {
				seen[msg] = true
				e.Issues = append(e.Issues, msg)
			}
		}
		if err != nil {
			e.Errors = append(e.Errors, v.Name()+": "+err.Error())
			continue
		}
		file := filepath.Join("public", "gallery", e.Front, e.Slug, v.Name()+".svg")
		if err := writeFile(file, d.SVG); err != nil {
			e.Errors = append(e.Errors, err.Error())
			continue
		}
		e.Sizes[v.Name()] = [2]float64{d.Width, d.Height}
	}
}

// siteData is the file site.json: the facts of zuzu that the pages name.
type siteData struct {
	Version  string       `json:"version"`
	Examples int          `json:"examples"`
	Fronts   []frontCount `json:"fronts"`
	Schemes  []schemeData `json:"schemes"`
}

// frontCount is a front end and the number of its examples.
type frontCount struct {
	gallery.Front
	Count int `json:"count"`
}

// schemeData is a color scheme of zuzu, for the menus of the gallery.
type schemeData struct {
	Name string `json:"name"`
	// Colors are the first colors of the scheme in the light mode, for its
	// swatch.
	Colors []string `json:"colors"`
}

// schemes returns the color schemes of zuzu, the scheme zuzu first.
func schemes() []schemeData {
	var out []schemeData
	for _, name := range theme.Schemes() {
		s, ok := theme.Lookup(name)
		if !ok {
			continue
		}
		t := theme.New(theme.Light, s)
		out = append(out, schemeData{Name: name, Colors: slices.Clone(t.Category[:min(5, len(t.Category))])})
	}
	return out
}

// zuzuVersion returns the version of zuzu that go.mod requires, which
// examples/SOURCE must name too.
func zuzuVersion() (string, error) {
	b, err := os.ReadFile("go.mod")
	if err != nil {
		return "", err
	}
	version := ""
	for line := range strings.Lines(string(b)) {
		f := strings.Fields(line)
		if len(f) >= 2 && f[len(f)-2] == "github.com/xo/zuzu" {
			version = f[len(f)-1]
		}
	}
	if version == "" {
		return "", fmt.Errorf("go.mod does not require github.com/xo/zuzu")
	}
	src, err := os.ReadFile(filepath.Join("examples", "SOURCE"))
	if err != nil {
		return "", err
	}
	if !strings.Contains(string(src), "tag "+version+"\n") {
		return "", fmt.Errorf("examples/SOURCE is not from zuzu %s, which go.mod requires. Run go run ./cmd/sync", version)
	}
	return version, nil
}

// copyPrograms copies the images that the programs of the folder programs
// wrote, which their test checks, to public/programs.
func copyPrograms() error {
	dst := filepath.Join("public", "programs")
	if err := os.RemoveAll(dst); err != nil {
		return err
	}
	paths, err := filepath.Glob(filepath.Join("programs", "*", "*"))
	if err != nil {
		return err
	}
	for _, p := range paths {
		ext := filepath.Ext(p)
		if ext != ".png" && ext != ".svg" {
			continue
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		if err := writeFile(filepath.Join(dst, filepath.Base(filepath.Dir(p)), filepath.Base(p)), b); err != nil {
			return err
		}
	}
	return nil
}

// copyTree copies the folder src to dst, and removes dst first.
func copyTree(src, dst string) error {
	if err := os.RemoveAll(dst); err != nil {
		return err
	}
	return filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, p)
		if err != nil {
			return err
		}
		return writeFile(filepath.Join(dst, rel), b)
	})
}

// writeJSON writes v as indented JSON to file.
func writeJSON(file string, v any) error {
	b, err := json.Marshal(v, json.Deterministic(true))
	if err != nil {
		return err
	}
	return writeFile(file, append(b, '\n'))
}

// writeFile writes b to file, and makes its folder.
func writeFile(file string, b []byte) error {
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		return err
	}
	return os.WriteFile(file, b, 0o644)
}
