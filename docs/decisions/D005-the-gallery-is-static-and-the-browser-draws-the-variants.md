# D5. The gallery is static, and the browser draws the variants

Status: Proposed.

The gallery shows 883 examples in 187 schemes, 2 modes and 2 looks. The build
draws each example in the scheme `zuzu`, in the light and the dark mode, with
the standard look: 86 MB of SVG in about 3 seconds. These images are in the
static HTML, so that a crawler sees them and a page works without JavaScript.

For any other scheme, or for the look drawn by hand, the page loads zuzu built
for WebAssembly from `cmd/wasm`, and draws each example in the browser when it
comes into view. The renderer is 39 MB, about 7.5 MB with brotli, and loads
once. The look drawn by hand was too large to draw at build time: about
461 MB for each mode.

The choice of the menus is state in the query of the address, such as
`?scheme=nord&look=excalidraw`, so that a reader can share it. The canonical
link of a page names the page with no query, so that a search engine indexes
one address.

The page puts each SVG in the document, not in an `img`, so that its text
draws in the fonts of the site. `internal/gallery` gives the ids of each SVG
a prefix of their own, so that two SVGs on one page do not share an id.
