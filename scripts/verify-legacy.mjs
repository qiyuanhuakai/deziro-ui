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
runPackage("releasePins", "verify:versions");
runPackage("publicApi", "verify:api");
runPackage("generatedTokens", "surface:tokens", "--check");
run("nativeTests", process.execPath, ["scripts/verify-required-tests.mjs", "ui-native"]);
run("nativeBaseline", process.execPath, ["scripts/verify-native-baseline.mjs"]);
run("presetTests", process.execPath, ["scripts/verify-required-tests.mjs", "ui-presets"]);
run("galleryBuild", go, ["-C", "packages/ui-presets", "build", "-o", gallery, "./cmd/dzc-ui-gallery"]);
const fixtures = "app-header,clipboard-search,character-search,tag-search,tag-toolbar,tag-batch-toolbar,tag-suggestions,search-history,settings-toggle,settings-field,settings-section-card,settings-rail,settings-choices,hotkey-binding,hotkey-optional,hotkey-list,privacy-rules,privacy-detection,settings-update,settings-update-actions,settings-data,settings-remove,settings-footer,disclosure,theme-manager,background-settings,capture-actions,capture-engine,fixed-capture-renderer,scroll-to-top";
if (process.argv.includes("--all-themes")) {
  run("fullGallery", process.execPath, [
    "scripts/compare-ui-components.mjs", `native=${gallery}`, "required=1080",
    "fixture=" + fixtures + ",history-ocr,preview-toolbar,emoji-tabs,emoji-grid,character-panel",
  ]);
} else {
  run("legacyGallery", process.execPath, [
    "scripts/compare-ui-components.mjs", `native=${gallery}`, "theme=macos", "required=152", "fixture=" + fixtures,
  ]);
  run("themeGallery", process.execPath, [
    "scripts/compare-ui-components.mjs", `native=${gallery}`, "required=156",
    "fixture=hotkey-binding,privacy-rules,capture-actions,settings-choices",
  ]);
}
console.log(JSON.stringify({ profile: "legacy", elapsedMs: elapsed, gallery }, null, 2));
