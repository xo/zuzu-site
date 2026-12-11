package gallery

import (
	"bytes"
	"context"
	"fmt"
	"hash/fnv"
	"math/rand/v2"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/xo/zuzu"
	"github.com/xo/zuzu/text/excalifont"
	"github.com/xo/zuzu/text/math"
	"github.com/xo/zuzu/theme"
)

// Variant is one way to draw an example that the site serves as a file: a
// mode in the standard look and the default scheme of zuzu. The page draws
// any other scheme and the look drawn by hand in the browser, with the
// WebAssembly build of zuzu (D5).
type Variant struct {
	Mode theme.Mode
	Look theme.Look
}

// Variants are the variants that cmd/gen draws for each example.
var Variants = []Variant{
	{theme.Light, theme.LookStandard},
	{theme.Dark, theme.LookStandard},
}

// Now is the time of a render that the site gives to zuzu.WithNow, so that
// a spec that calls now() draws the same on every build.
var Now = time.Date(2026, time.June, 1, 12, 0, 0, 0, time.UTC)

// Name returns the name of the file of the variant, without .svg, such as
// light-standard.
func (v Variant) Name() string {
	return ModeName(v.Mode) + "-" + string(v.Look)
}

// ModeName returns the name of a mode on the site: light or dark.
func ModeName(m theme.Mode) string {
	if m == theme.Dark {
		return "dark"
	}
	return "light"
}

// ParseOptions returns the options of zuzu.Parse for an example in a look.
// The fonts of the math and of the look go to Parse, because a kind of
// Mermaid that lays out when it parses measures its text then.
func ParseOptions(dialect string, look theme.Look) []zuzu.Option {
	return []zuzu.Option{
		zuzu.WithDialect(DialectOf(dialect)),
		zuzu.WithMath(math.Font()),
		zuzu.WithNow(Now),
		zuzu.WithLook(look),
		zuzu.WithLookFont(theme.LookExcalidraw, excalifont.Font()),
	}
}

// RenderOptions returns the options of a render that every drawing of the
// site shares: the loader of the data, the time zone UTC and a fixed source
// of random numbers, so that a drawing is the same on every build.
func RenderOptions(loader zuzu.Loader) []zuzu.RenderOption {
	return []zuzu.RenderOption{
		zuzu.WithLoader(loader),
		zuzu.WithLocation(time.UTC),
		zuzu.WithRandom(func() rand.Source { return rand.NewPCG(1, 2) }),
		zuzu.WithLookFont(theme.LookExcalidraw, excalifont.Font()),
	}
}

// Drawing is an example drawn in one way.
type Drawing struct {
	SVG           []byte
	Width, Height float64
}

// Draw draws a source in a look, a mode and a scheme, and returns the SVG
// after Clean, with the ids of the SVG prefixed by prefix. It turns a panic
// of zuzu into an error, so that one example cannot stop a build.
func Draw(ctx context.Context, src []byte, dialect string, look theme.Look, prefix string, popts []zuzu.Option, ropts []zuzu.RenderOption) (d Drawing, report zuzu.Report, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("zuzu panicked: %v", r)
		}
	}()
	chart, report, err := zuzu.Parse(src, append(ParseOptions(dialect, look), popts...)...)
	if err != nil {
		return d, report, err
	}
	var b bytes.Buffer
	r, err := chart.SVG(ctx, &b, ropts...)
	report = append(report, r...)
	if err != nil {
		return d, report, err
	}
	d.SVG = Clean(b.Bytes(), prefix)
	d.Width, d.Height = Size(d.SVG)
	return d, report, nil
}

// fontFaceRE matches the rule @font-face of Excalifont that zuzu embeds in
// the SVG of the look like Excalidraw. The site serves the font once, in
// public/fonts, so each inline SVG does not hold a copy of it.
var fontFaceRE = regexp.MustCompile(`@font-face\{font-family:'Excalifont';src:url\(data:[^)]*\) format\('woff2'\)\}`)

// emptyStyleRE matches a style element that holds nothing, and the defs
// element around it when it holds nothing else.
var (
	emptyDefsRE  = regexp.MustCompile(`<defs><style></style></defs>`)
	emptyStyleRE = regexp.MustCompile(`<style></style>`)
	idRE         = regexp.MustCompile(`\sid="([^"]+)"`)
)

// Clean returns the SVG of zuzu ready to be put inline in a page: without
// the embedded Excalifont, and with each id prefixed by prefix, so that two
// SVG elements of one page never share an id.
func Clean(svg []byte, prefix string) []byte {
	svg = fontFaceRE.ReplaceAll(svg, nil)
	svg = emptyDefsRE.ReplaceAll(svg, nil)
	svg = emptyStyleRE.ReplaceAll(svg, nil)
	ids := idRE.FindAllSubmatch(svg, -1)
	if len(ids) == 0 {
		return svg
	}
	var pairs []string
	for _, m := range ids {
		id := string(m[1])
		pairs = append(pairs,
			`id="`+id+`"`, `id="`+prefix+id+`"`,
			`url(#`+id+`)`, `url(#`+prefix+id+`)`,
			`href="#`+id+`"`, `href="#`+prefix+id+`"`,
		)
	}
	return []byte(strings.NewReplacer(pairs...).Replace(string(svg)))
}

// Prefix returns the prefix of the ids of a drawing: a short hash of its
// names, which starts with a letter.
func Prefix(names ...string) string {
	h := fnv.New32a()
	for _, n := range names {
		h.Write([]byte(n))
		h.Write([]byte{0})
	}
	return "z" + strconv.FormatUint(uint64(h.Sum32()), 36) + "-"
}

// sizeRE matches the width and the height of the root element of an SVG.
var sizeRE = regexp.MustCompile(`^<svg [^>]*?width="([0-9.]+)" height="([0-9.]+)"`)

// Size returns the width and the height of an SVG of zuzu, or zeros.
func Size(svg []byte) (float64, float64) {
	m := sizeRE.FindSubmatch(svg)
	if m == nil {
		return 0, 0
	}
	w, _ := strconv.ParseFloat(string(m[1]), 64)
	h, _ := strconv.ParseFloat(string(m[2]), 64)
	return w, h
}
