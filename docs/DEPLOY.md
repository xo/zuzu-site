# Building and publishing the site

## The build

```bash
pnpm install --frozen-lockfile
pnpm run build
```

The build writes the site to `dist/`. It needs Go and Node.js, and no
network. `SITE_URL` sets the address of the site in the canonical links, the
sitemap and the structured data, and is `https://zuzu.xoxo.sh` by default.

The build is about 160 MB. The images of the gallery are 86 MB, and the
WebAssembly renderer is 39 MB. A server that sends SVG, JSON and WebAssembly
with gzip or brotli sends much less: the renderer is about 7.5 MB with
brotli.

## The host

GitHub Pages serves the site at `https://zuzu.xoxo.sh`. The workflow
`.github/workflows/check.yml` runs the local check on each push to `main`,
uploads `dist/`, and publishes it. The source of Pages is "GitHub Actions",
in the settings of the repository, and its custom domain is `zuzu.xoxo.sh`.
The DNS of `zuzu.xoxo.sh` points to GitHub Pages. "Enforce HTTPS" is on.

The file `CNAME` in the root of the repository is from the first setup of
Pages, which published the branch. The workflow does not read it.

GitHub Pages sends `application/wasm` for `.wasm`, compresses the files that
it sends, and sends `404.html` for a missing page.

After the site is up, submit `https://zuzu.xoxo.sh/sitemap-index.xml` to
Google Search Console and Bing Webmaster Tools. `docs/BACKLOG.md` lists the
rest of the work to make the site found.
