// Draws original.svg of each folder of compare/ with the other program, as
// the field draw of its item.json says. The originals are committed, because
// the build of the site does not have these programs. Run it in the root of
// the repository when a comparison changes:
//
//   ZUZU=~/src/go/src/github.com/xo/zuzu node scripts/originals.mjs [id...]
//
// It needs these programs, at the versions that each item.json names:
//
// - dot of Graphviz, on the PATH, for draw "dot".
// - mmdc of mermaid-cli, on the PATH, for draw "mmdc". mmdc asks for one
//   exact version of chrome-headless-shell, so the script gives it the
//   newest one in the cache of puppeteer, ~/.cache/puppeteer or
//   PUPPETEER_CACHE_DIR, as test/cmd/review of zuzu does.
// - Node.js and a checkout of zuzu in ZUZU, with npm install done in
//   test/oracle, for draw "vega" and "vegalite". The script runs
//   test/oracle/svg.mjs of zuzu, which draws with vega.js and vega-lite.js
//   in the time zone UTC.
//
// An item with draw "copy" keeps the original that it holds, and the script
// skips it. docs/CONTENT.md says where such an original comes from.

import { execFileSync } from "node:child_process";
import { existsSync, mkdtempSync, readdirSync, readFileSync, writeFileSync } from "node:fs";
import { homedir, tmpdir } from "node:os";
import { join, relative, resolve } from "node:path";

const root = resolve(new URL("..", import.meta.url).pathname);
const only = process.argv.slice(2);
const ids = readdirSync(join(root, "compare")).filter(
  (id) =>
    existsSync(join(root, "compare", id, "item.json")) && (only.length === 0 || only.includes(id))
);

/** puppeteerConfig writes a configuration of puppeteer that names the newest
 * chrome-headless-shell of the cache, and returns its path. */
function puppeteerConfig() {
  const cache = process.env.PUPPETEER_CACHE_DIR ?? join(homedir(), ".cache", "puppeteer");
  const dir = join(cache, "chrome-headless-shell");
  const versions = existsSync(dir) ? readdirSync(dir).sort(byVersion) : [];
  if (versions.length === 0) {
    throw new Error(`${dir} holds no shell: npx puppeteer browsers install chrome-headless-shell`);
  }
  const shell = join(
    dir,
    versions.at(-1),
    "chrome-headless-shell-linux64",
    "chrome-headless-shell"
  );
  const file = join(mkdtempSync(join(tmpdir(), "zuzu-site-")), "puppeteer.json");
  writeFileSync(file, JSON.stringify({ executablePath: shell, headless: "shell" }));
  return file;
}

/** byVersion compares two folders such as linux-157.0.8103.78 by version. */
function byVersion(a, b) {
  const pa = a
    .replace(/^[^-]*-/, "")
    .split(".")
    .map(Number);
  const pb = b
    .replace(/^[^-]*-/, "")
    .split(".")
    .map(Number);
  for (let i = 0; i < Math.max(pa.length, pb.length); i++) {
    if ((pa[i] ?? 0) !== (pb[i] ?? 0)) return (pa[i] ?? 0) - (pb[i] ?? 0);
  }
  return 0;
}

let puppeteer = "";

for (const id of ids) {
  const dir = join(root, "compare", id);
  const item = JSON.parse(readFileSync(join(dir, "item.json"), "utf8"));
  const src = join(dir, item.source);
  const out = join(dir, "original.svg");
  switch (item.draw) {
    case "dot":
      execFileSync("dot", ["-Tsvg", src, "-o", out], { stdio: "inherit" });
      break;
    case "mmdc":
      puppeteer ||= puppeteerConfig();
      execFileSync("mmdc", ["-q", "-p", puppeteer, "-i", src, "-o", out], { stdio: "inherit" });
      break;
    case "vega":
    case "vegalite": {
      const zuzu = process.env.ZUZU;
      if (!zuzu) throw new Error(`${id}: set ZUZU to a checkout of zuzu`);
      // svg.mjs reads a spec as a path in the folder of the corpus, which
      // is examples/ here, so that the spec finds its data in data/.
      const corpus = join(root, "examples");
      const job = JSON.stringify({ spec: relative(corpus, src), dialect: item.draw, out });
      execFileSync("node", [join(zuzu, "test", "oracle", "svg.mjs"), corpus], {
        input: job + "\n",
        stdio: ["pipe", "inherit", "inherit"],
        env: { ...process.env, TZ: "UTC" },
      });
      if (existsSync(out + ".err")) {
        throw new Error(`${id}: vega.js could not draw it: ${readFileSync(out + ".err", "utf8")}`);
      }
      break;
    }
    case "copy":
      console.log(`${id}: keeps its original`);
      continue;
    default:
      throw new Error(`${id}: draw must be dot, mmdc, vega, vegalite or copy, not ${item.draw}`);
  }
  console.log(`${id}: wrote compare/${id}/original.svg`);
}
