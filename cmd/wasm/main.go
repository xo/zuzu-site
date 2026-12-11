//go:build js && wasm

// Command wasm is zuzu built for the browser. The gallery loads it when a
// reader picks a scheme or a look that the build did not draw (D5). Build
// it with:
//
//	GOOS=js GOARCH=wasm go build -trimpath -ldflags=-s -o public/wasm/zuzu.wasm ./cmd/wasm
//
// scripts/prepare.mjs builds it before each build of the site.
//
// It sets the global function zuzuDraw(request), which returns a promise of
// the drawing. The request is an object with these fields: src, the text of
// the source; dialect, as gallery.Example names it; mode, light or dark;
// scheme, a name of theme.Schemes; look, standard or excalidraw; and
// prefix, the prefix of the ids of the SVG. The drawing is an object with
// svg, width, height and issues, or with error.
//
// A spec reads its data from /examples/, the copy of the folder examples
// that cmd/gen writes. The renderer has the icons of the gallery, and not
// the font of the emoji, which is too large to send to each reader.
package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/url"
	"path"
	"sync"
	"syscall/js"

	"github.com/xo/zuzu"
	"github.com/xo/zuzu/icons/carbon"
	"github.com/xo/zuzu/icons/fa"
	"github.com/xo/zuzu/icons/k8s"
	"github.com/xo/zuzu/icons/mdi"
	"github.com/xo/zuzu/theme"

	"github.com/xo/zuzu-site/internal/gallery"
)

func main() {
	js.Global().Set("zuzuDraw", js.FuncOf(draw))
	js.Global().Set("zuzuReady", true)
	// The program must not end, so that the page can call zuzuDraw.
	select {}
}

// draw is zuzuDraw. It returns a promise, and draws in a goroutine, because
// the loader waits for fetch, and a function that JavaScript calls must not
// wait.
func draw(_ js.Value, args []js.Value) any {
	if len(args) != 1 {
		return js.ValueOf(map[string]any{"error": "zuzuDraw takes one request"})
	}
	req := args[0]
	src := req.Get("src").String()
	dialect := req.Get("dialect").String()
	modeName := req.Get("mode").String()
	schemeName := req.Get("scheme").String()
	look := theme.Look(req.Get("look").String())
	prefix := req.Get("prefix").String()
	var handler js.Func
	handler = js.FuncOf(func(_ js.Value, a []js.Value) any {
		resolve := a[0]
		go func() {
			defer handler.Release()
			resolve.Invoke(js.ValueOf(drawSource(src, dialect, modeName, schemeName, look, prefix)))
		}()
		return nil
	})
	return js.Global().Get("Promise").New(handler)
}

// drawSource draws a source and returns the drawing as a map for
// js.ValueOf.
func drawSource(src, dialect, modeName, schemeName string, look theme.Look, prefix string) map[string]any {
	mode := theme.Light
	if modeName == "dark" {
		mode = theme.Dark
	}
	scheme, ok := theme.Lookup(schemeName)
	if !ok {
		return map[string]any{"error": fmt.Sprintf("zuzu has no scheme %q", schemeName)}
	}
	if !look.Known() {
		return map[string]any{"error": fmt.Sprintf("zuzu has no look %q", look)}
	}
	ropts := append(gallery.RenderOptions(loader),
		zuzu.WithMode(mode),
		zuzu.WithScheme(scheme),
		zuzu.WithIcons("fa", fa.Pack()),
		zuzu.WithIcons("mdi", mdi.Pack()),
		zuzu.WithIcons("carbon", carbon.Pack()),
		zuzu.WithIcons("k8s", k8s.Pack()),
	)
	d, report, err := gallery.Draw(context.Background(), []byte(src), dialect, look, prefix, nil, ropts)
	if err != nil {
		return map[string]any{"error": err.Error()}
	}
	issues := make([]any, 0, len(report))
	for _, is := range report {
		issues = append(issues, is.Error())
	}
	return map[string]any{"svg": string(d.SVG), "width": d.Width, "height": d.Height, "issues": issues}
}

// loader reads the data of a spec from /examples/ with fetch, and keeps
// each file it read.
var loader = zuzu.LoaderFunc(func(ctx context.Context, req zuzu.LoadRequest) (io.ReadCloser, error) {
	u, err := url.Parse(req.URL)
	if err != nil || u.Scheme != "" || u.Host != "" {
		return nil, fmt.Errorf("the gallery reads only the files of /examples/, not %q", req.URL)
	}
	p := path.Join("/examples", path.Clean("/"+u.Path))
	b, err := fetch(ctx, p)
	if err != nil {
		return nil, err
	}
	return io.NopCloser(bytes.NewReader(b)), nil
})

// cache holds the files that fetch read, by path.
var cache sync.Map

// fetch returns the body of the file at path on this site.
func fetch(ctx context.Context, p string) ([]byte, error) {
	if b, ok := cache.Load(p); ok {
		return b.([]byte), nil
	}
	type result struct {
		b   []byte
		err error
	}
	ch := make(chan result, 1)
	var onBody, onResp, onErr js.Func
	release := func() {
		onBody.Release()
		onResp.Release()
		onErr.Release()
	}
	onErr = js.FuncOf(func(_ js.Value, a []js.Value) any {
		ch <- result{err: errors.New(a[0].Call("toString").String())}
		return nil
	})
	onBody = js.FuncOf(func(_ js.Value, a []js.Value) any {
		arr := js.Global().Get("Uint8Array").New(a[0])
		b := make([]byte, arr.Get("length").Int())
		js.CopyBytesToGo(b, arr)
		ch <- result{b: b}
		return nil
	})
	onResp = js.FuncOf(func(_ js.Value, a []js.Value) any {
		resp := a[0]
		if !resp.Get("ok").Bool() {
			ch <- result{err: fmt.Errorf("reading %s: %s", p, resp.Get("statusText").String())}
			return nil
		}
		resp.Call("arrayBuffer").Call("then", onBody, onErr)
		return nil
	})
	js.Global().Call("fetch", p).Call("then", onResp, onErr)
	select {
	case r := <-ch:
		release()
		if r.err != nil {
			return nil, r.err
		}
		cache.Store(p, r.b)
		return r.b, nil
	case <-ctx.Done():
		// The callbacks can still run, so they are not released.
		return nil, ctx.Err()
	}
}
