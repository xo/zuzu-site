// Runs before `astro dev` and `astro build`. It makes the files of the site
// that Go makes, which git ignores:
//
// 1. `go run ./cmd/gen` draws the gallery, the comparisons and the images
//    of the programs, and writes src/data/generated/.
// 2. It builds the WebAssembly renderer, cmd/wasm, to public/wasm/zuzu.wasm,
//    and copies wasm_exec.js of the same Go to public/wasm/ (D5).
//
// Set ZUZU_SITE_SKIP_GO=1 to skip both, when the files are already there.
//
//   node scripts/prepare.mjs

import { execFileSync } from "node:child_process";
import { copyFileSync, existsSync, mkdirSync } from "node:fs";
import { join } from "node:path";

const root = new URL("..", import.meta.url).pathname;
const env = { ...process.env, GOWORK: "off" };
const run = (args, extra = {}) =>
  execFileSync("go", args, { cwd: root, stdio: "inherit", env: { ...env, ...extra } });

if (process.env.ZUZU_SITE_SKIP_GO === "1") {
  if (!existsSync(join(root, "src", "data", "generated", "gallery.json"))) {
    throw new Error("ZUZU_SITE_SKIP_GO=1, but src/data/generated/ is empty. Run go run ./cmd/gen");
  }
  process.exit(0);
}

run(["run", "./cmd/gen"]);
mkdirSync(join(root, "public", "wasm"), { recursive: true });
run(["build", "-trimpath", "-ldflags=-s", "-o", "public/wasm/zuzu.wasm", "./cmd/wasm"], {
  GOOS: "js",
  GOARCH: "wasm",
});
const goroot = execFileSync("go", ["env", "GOROOT"], { cwd: root, env }).toString().trim();
copyFileSync(
  join(goroot, "lib", "wasm", "wasm_exec.js"),
  join(root, "public", "wasm", "wasm_exec.js")
);
console.log("prepare: wrote public/wasm/zuzu.wasm and wasm_exec.js");
