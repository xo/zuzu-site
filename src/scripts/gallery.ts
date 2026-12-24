// The script of the gallery, the showcase and the comparisons. Each figure
// with the class zz-card holds the image of the light mode, which
// src/lib/directives.mjs writes. This script replaces the image with the SVG
// of the variant that the menus select, inline, so that the SVG draws its
// text in the fonts of the site, which are the fonts that zuzu measured
// with.
//
// The build draws each example in the light and the dark mode, in the
// standard look and the scheme zuzu. For any other scheme, or for the look
// drawn by hand, the script loads zuzu built for WebAssembly, once, and
// draws the example in the browser (D5).
//
// The menus keep their choice in the address, as a query, and in the
// storage of the browser. The query is not a page of its own: the canonical
// link of each page names the page without it (D7).

type Mode = "site" | "light" | "dark";
type Pane = { mode: Mode; scheme: string; look: string };
type State = { a: Pane; b: Pane; compare: boolean };
type Drawing = { svg?: string; width?: number; height?: number; issues?: string[]; error?: string };

declare global {
  interface Window {
    Go?: new () => {
      importObject: WebAssembly.Imports;
      run(i: WebAssembly.Instance): Promise<void>;
    };
    zuzuDraw?: (req: Record<string, string>) => Promise<Drawing>;
    zuzuReady?: boolean;
  }
}

const storageKey = "zuzu-gallery";
const defaults: State = {
  a: { mode: "site", scheme: "zuzu", look: "standard" },
  b: { mode: "site", scheme: "catppuccin", look: "excalidraw" },
  compare: false,
};
// The names of the query of each setting.
const params: Record<"a" | "b", Record<keyof Pane, string>> = {
  a: { mode: "mode", scheme: "scheme", look: "look" },
  b: { mode: "mode2", scheme: "scheme2", look: "look2" },
};

let state: State = structuredClone(defaults);
let toolbar: HTMLElement | null = null;
let status: HTMLElement | null = null;
const visible = new Set<HTMLElement>();
const texts = new Map<string, Promise<string>>();
let wasm: Promise<void> | null = null;
// The drawings of the WebAssembly renderer run one at a time.
let queue: Promise<unknown> = Promise.resolve();

/** readState reads the state from the query, or else from the storage. */
function readState(): State {
  const s: State = structuredClone(defaults);
  try {
    const saved = JSON.parse(localStorage.getItem(storageKey) ?? "null");
    if (saved?.a && saved?.b) Object.assign(s, saved);
  } catch {
    // A broken value in the storage keeps the defaults.
  }
  const q = new URLSearchParams(location.search);
  for (const p of ["a", "b"] as const) {
    for (const k of ["mode", "scheme", "look"] as const) {
      const v = q.get(params[p][k]);
      if (v) (s[p] as Record<string, string>)[k] = v;
    }
  }
  if (q.has("side")) s.compare = q.get("side") === "1";
  return s;
}

/** saveState writes the state to the storage and to the query. */
function saveState() {
  localStorage.setItem(storageKey, JSON.stringify(state));
  const q = new URLSearchParams();
  for (const p of ["a", "b"] as const) {
    if (p === "b" && !state.compare) continue;
    for (const k of ["mode", "scheme", "look"] as const) {
      if (state[p][k] !== defaults[p][k]) q.set(params[p][k], state[p][k]);
    }
  }
  if (state.compare) q.set("side", "1");
  const query = q.toString();
  history.replaceState(null, "", location.pathname + (query ? "?" + query : "") + location.hash);
}

/** siteMode returns the mode of the site: light or dark. */
function siteMode(): "light" | "dark" {
  return document.documentElement.dataset.theme === "dark" ? "dark" : "light";
}

/** say writes a line to the status of the toolbar. */
function say(text: string) {
  if (status) status.textContent = text;
}

/** fetchText returns the text of a file of the site, once for each file. */
function fetchText(url: string): Promise<string> {
  let p = texts.get(url);
  if (!p) {
    p = fetch(url).then((r) => {
      if (!r.ok) throw new Error(`${url}: ${r.status} ${r.statusText}`);
      return r.text();
    });
    p.catch(() => texts.delete(url));
    texts.set(url, p);
  }
  return p;
}

/** loadScript adds a script of the site to the page. */
function loadScript(src: string): Promise<void> {
  return new Promise((resolve, reject) => {
    const s = document.createElement("script");
    s.src = src;
    s.onload = () => resolve();
    s.onerror = () => reject(new Error(`loading ${src}`));
    document.head.append(s);
  });
}

/** loadWasm loads zuzu built for WebAssembly, once. */
function loadWasm(): Promise<void> {
  if (!wasm) {
    wasm = (async () => {
      say("Loading zuzu for WebAssembly, about 8 MB, to draw this in your browser…");
      await loadScript("/wasm/wasm_exec.js");
      if (!window.Go) throw new Error("wasm_exec.js did not define Go");
      const go = new window.Go();
      const resp = fetch("/wasm/zuzu.wasm");
      let instance: WebAssembly.Instance;
      try {
        ({ instance } = await WebAssembly.instantiateStreaming(resp, go.importObject));
      } catch {
        // A server that sends another type than application/wasm.
        const bytes = await (await fetch("/wasm/zuzu.wasm")).arrayBuffer();
        ({ instance } = await WebAssembly.instantiate(bytes, go.importObject));
      }
      void go.run(instance);
      for (let i = 0; i < 200 && !window.zuzuReady; i++) {
        await new Promise((r) => setTimeout(r, 25));
      }
      if (!window.zuzuDraw) throw new Error("zuzu.wasm did not start");
      say("zuzu runs in your browser now. It draws each example as it comes into view.");
    })();
    wasm.catch((err) => {
      wasm = null;
      say(`zuzu for WebAssembly did not load: ${err.message}`);
    });
  }
  return wasm;
}

/** hash returns a short hash of s, for the prefix of the ids of an SVG. */
function hash(s: string): string {
  let h = 2166136261;
  for (let i = 0; i < s.length; i++) {
    h ^= s.charCodeAt(i);
    h = Math.imul(h, 16777619);
  }
  return (h >>> 0).toString(36);
}

/** inject puts an SVG in a view, with the text of the image as its label. */
function inject(card: HTMLElement, view: HTMLElement, svg: string, note = "") {
  const label = card.querySelector("img")?.getAttribute("alt") ?? card.dataset.label ?? "";
  card.dataset.label = label;
  view.innerHTML = svg + (note ? `<p class="zz-view__note">${note}</p>` : "");
  const el = view.querySelector("svg");
  if (el) {
    el.setAttribute("role", "img");
    el.setAttribute("aria-label", label);
    // The first shape of zuzu is the background of the page. The view takes
    // its color, so that the image does not sit in a box of another color.
    view.style.background = el.querySelector(":scope > rect")?.getAttribute("fill") ?? "";
  }
}

/** drawView draws one side of a card in the variant of a pane. */
async function drawView(card: HTMLElement, view: HTMLElement, pane: Pane) {
  const mode = pane.mode === "site" ? siteMode() : pane.mode;
  const key = `${mode}|${pane.scheme}|${pane.look}`;
  if (view.dataset.key === key) return;
  view.dataset.key = key;
  const base = card.dataset.base ?? "";
  const staticURL = card.dataset.staticNames
    ? `${base}${card.dataset.staticNames}-${mode}.svg`
    : `${base}${mode}-standard.svg`;
  view.classList.add("is-drawing");
  try {
    if (pane.scheme === "zuzu" && pane.look === "standard") {
      const svg = await fetchText(staticURL);
      if (view.dataset.key === key) inject(card, view, svg);
      return;
    }
    if (card.dataset.live !== "true") {
      const svg = await fetchText(staticURL);
      if (view.dataset.key === key) {
        inject(
          card,
          view,
          svg,
          "This example needs the emoji font, which the renderer of the browser leaves out, so it shows the scheme zuzu in the standard look."
        );
      }
      return;
    }
    await loadWasm();
    const src = await fetchText(card.dataset.file ?? "");
    const d = (await (queue = queue.then(
      () =>
        window.zuzuDraw!({
          src,
          dialect: card.dataset.dialect ?? "",
          mode,
          scheme: pane.scheme,
          look: pane.look,
          prefix: `w${hash(base + key)}-`,
        }),
      () => undefined
    ))) as Drawing;
    if (view.dataset.key !== key) return;
    if (d.error || !d.svg) {
      view.style.background = "";
      view.innerHTML = `<p class="zz-error">zuzu could not draw this: ${d.error ?? "no SVG"}</p>`;
      return;
    }
    inject(card, view, d.svg);
  } catch (err) {
    if (view.dataset.key === key) {
      view.dataset.key = "";
      view.insertAdjacentHTML("beforeend", `<p class="zz-error">${(err as Error).message}</p>`);
    }
  } finally {
    view.classList.remove("is-drawing");
  }
}

/** drawCard draws the sides of a card that the state shows. */
function drawCard(card: HTMLElement) {
  const a = card.querySelector<HTMLElement>('.zz-view[data-pane="a"]');
  const b = card.querySelector<HTMLElement>('.zz-view[data-pane="b"]');
  // A card of a page with no toolbar follows the site, in the scheme zuzu.
  const paneA = toolbar ? state.a : defaults.a;
  if (a) void drawView(card, a, paneA);
  if (b) {
    b.hidden = !(toolbar && state.compare);
    if (!b.hidden) void drawView(card, b, state.b);
  }
}

/** drawVisible draws each card in view. */
function drawVisible() {
  for (const card of visible) drawCard(card);
}

/** setupToolbar connects the menus of the toolbar to the state. */
function setupToolbar() {
  toolbar = document.querySelector<HTMLElement>("[data-toolbar]");
  if (!toolbar) return;
  status = toolbar.querySelector("[data-status]");
  state = readState();
  const compare = toolbar.querySelector<HTMLInputElement>('input[data-name="compare"]');
  const paneB = toolbar.querySelector<HTMLElement>('fieldset[data-pane="b"]');
  const apply = () => {
    document.body.classList.toggle("zz-side", state.compare);
    if (paneB) paneB.hidden = !state.compare;
  };
  for (const sel of toolbar.querySelectorAll<HTMLSelectElement>("select")) {
    const p = sel.dataset.pane as "a" | "b";
    const k = sel.dataset.name as keyof Pane;
    if ([...sel.options].some((o) => o.value === state[p][k])) sel.value = state[p][k];
    else (state[p] as Record<string, string>)[k] = sel.value;
    sel.addEventListener("change", () => {
      (state[p] as Record<string, string>)[k] = sel.value;
      saveState();
      drawVisible();
    });
  }
  if (compare) {
    compare.checked = state.compare;
    compare.addEventListener("change", () => {
      state.compare = compare.checked;
      apply();
      saveState();
      drawVisible();
    });
  }
  apply();
}

/** setup finds the cards of the page and draws each one as it comes into view. */
function setup() {
  const cards = document.querySelectorAll<HTMLElement>(".zz-card");
  if (cards.length === 0) return;
  setupToolbar();
  const io = new IntersectionObserver(
    (entries) => {
      for (const e of entries) {
        const card = e.target as HTMLElement;
        if (e.isIntersecting) {
          visible.add(card);
          drawCard(card);
        } else {
          visible.delete(card);
        }
      }
    },
    { rootMargin: "600px 0px" }
  );
  for (const c of cards) io.observe(c);
  // The theme menu of Starlight sets data-theme on the root element.
  new MutationObserver(drawVisible).observe(document.documentElement, {
    attributes: true,
    attributeFilter: ["data-theme"],
  });
}

if (document.readyState === "loading") document.addEventListener("DOMContentLoaded", setup);
else setup();

export {};
