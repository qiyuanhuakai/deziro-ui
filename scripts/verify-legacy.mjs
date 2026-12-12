import { execFileSync } from "node:child_process";
import { mkdtempSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { performance } from "node:perf_hooks";
import { fileURLToPath } from "node:url";

const root = fileURLToPath(new URL("..", import.meta.url));
const pnpm = process.env.npm_execpath;
if (!pnpm) throw Error("Run through pnpm run verify:legacy");
const go = process.env.DEZIRO_GO ?? "go";
const output = mkdtempSync(join(tmpdir(), "deziro-ui-legacy-"));
const gallery = join(output, process.platform === "win32" ? "dzc-ui-gallery.exe" : "dzc-ui-gallery");
const elapsed = {};

function run(name, command, args) {
  const start = performance.now();
  execFileSync(command, args, { cwd: root, stdio: "inherit" });
  elapsed[name] = Math.round(performance.now() - start);
}

const pnpmInNode = /\.[cm]?js$/i.test(pnpm);
const runPackage = (name, ...args) => run(name, pnpmInNode ? process.execPath : pnpm,
  pnpmInNode ? [pnpm, "run", ...args] : ["run", ...args]);
runPackage("typescript", "check:types");
runPackage("reactBuild", "build:react");
runPackage("generatedTokens", "surface:tokens", "--check");
run("nativeTests", go, ["-C", "packages/ui-native", "test", "./..."]);
run("nativeBaseline", process.execPath, ["scripts/verify-native-baseline.mjs"]);
run("presetTests", go, ["-C", "packages/ui-presets", "test", "./..."]);
run("galleryBuild", go, ["-C", "packages/ui-presets", "build", "-o", gallery, "./cmd/dzc-ui-gallery"]);
run("legacyGallery", process.execPath, [
  "scripts/compare-ui-components.mjs", `native=${gallery}`, "theme=macos", "required=152",
  "fixture=app-header,clipboard-search,character-search,tag-search,tag-toolbar,tag-batch-toolbar,tag-suggestions,search-history,settings-toggle,settings-field,settings-section-card,settings-rail,settings-choices,hotkey-binding,hotkey-optional,hotkey-list,privacy-rules,privacy-detection,settings-update,settings-update-actions,settings-data,settings-remove,settings-footer,disclosure,theme-manager,background-settings,capture-actions,capture-engine,fixed-capture-renderer,scroll-to-top",
]);
console.log(JSON.stringify({ profile: "legacy", elapsedMs: elapsed, gallery }, null, 2));
