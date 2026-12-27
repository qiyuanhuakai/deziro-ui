import assert from "node:assert/strict";
import { execFileSync } from "node:child_process";
import { copyFileSync, mkdirSync, mkdtempSync, readFileSync, realpathSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { fileURLToPath } from "node:url";
import { stageNativeStarter } from "./verify-starters.mjs";
import { stageNativeGuide, stageNativeTable } from "./guide-examples.mjs";
import { writeCompiledThemes } from "./fixtures/theme-author/write-compiled.mjs";

const go = process.env.DEZIRO_GO ?? "go";
const env = { ...process.env, CGO_ENABLED: "0", GOFLAGS: "", GOWORK: "off" };
const native = new URL("../packages/ui-native/", import.meta.url);
const presets = new URL("../packages/ui-presets/", import.meta.url);
const toolchain = readFileSync(new URL("go.mod", native), "utf8").match(/^go .+$/m)?.[0];
if (!toolchain) throw Error("The Native package must declare its Go toolchain");
const candidateVersion = "v" + JSON.parse(readFileSync(new URL("../packages/ui-react/package.json", import.meta.url))).version;
const [mode, version, ...extra] = process.argv.slice(2);
if (mode && (mode !== "--published" || version !== candidateVersion || extra.length)) {
  throw Error(`Usage: pnpm run verify:native-consumers [--published ${candidateVersion}]`);
}
const published = mode === "--published";
const prefix = "github.com/qiyuanhuakai/deziro-ui/packages";

function verify(profile) {
  const standalone = profile === "standalone" || profile === "originals";
  const legacy = profile === "legacy";
  const workspace = mkdtempSync(join(tmpdir(), `deziro-${profile}-`));
  const localPath = url => JSON.stringify(fileURLToPath(url).replaceAll("\\", "/"));
  const modules = [[`${prefix}/ui-native`, native]];
  if (!standalone) modules.push([`${prefix}/ui-presets`, presets]);
  copyFileSync(new URL(`fixtures/native-controls/${profile}.go`, import.meta.url), join(workspace, "main.go"));
  if (profile === "standalone") {
    stageNativeGuide(workspace);
    stageNativeTable(workspace);
    stageNativeStarter(workspace);
    mkdirSync(join(workspace, "notebook"));
    for (const file of ["main.go", "main_test.go"]) {
      copyFileSync(new URL("cmd/themeview/" + file, native), join(workspace, "notebook", file));
    }
    writeCompiledThemes(workspace);
    let recipes = fileURLToPath(new URL("recipes/", presets));
    if (published) {
      // The standalone Native fixture renders the public preset data as input
      // without adding the GPL presets module to its Go dependency graph.
      const cwd = mkdtempSync(join(tmpdir(), "deziro-published-recipes-"));
      const moduleName = `${prefix}/ui-presets`;
      const download = JSON.parse(execFileSync(go, ["mod", "download", "-json", `${moduleName}@${version}`],
        { cwd, env, encoding: "utf8" }));
      assert.equal(download.Path, moduleName);
      assert.equal(download.Version, version);
      assert.ok(download.Dir && download.Sum, "Published preset recipe module was not verified");
      recipes = join(download.Dir, "recipes");
    }
    for (const id of ["retro", "mica", "acrylic", "macos", "liquid-glass", "scifi", "cove", "folio"]) {
      const name = `${id}.json`;
      copyFileSync(join(recipes, name), join(workspace, name));
    }
    for (const file of ["recipe.go", "desktop.go"]) {
      copyFileSync(new URL(`fixtures/native-controls/${file}`, import.meta.url), join(workspace, file));
    }
  } else {
    copyFileSync(new URL("fixtures/native-controls/packaged-recipe.go", import.meta.url), join(workspace, "recipe.go"));
  }
  writeFileSync(join(workspace, "go.mod"), [
    `module deziro-${profile}-fixture`, "", toolchain, "",
    ...modules.map(([name]) => `require ${name} ${candidateVersion}`),
    ...(!published ? modules.map(([name, checkout]) => `replace ${name} => ${localPath(checkout)}`) : []),
    "",
  ].join("\n"));
  const runGo = (...args) => execFileSync(go, args, { cwd: workspace, env, encoding: "utf8" });
  execFileSync(go, ["run", "-mod=mod", "."], { cwd: workspace, env, stdio: "inherit" });
  if (profile === "standalone") {
    execFileSync(go, ["test", "-mod=mod", "./starter/...", "./notebook", "./quickstart"], { cwd: workspace, env, stdio: "inherit" });
  }
  const resolved = modules.map(([name, checkout]) => {
    const module = JSON.parse(runGo("list", "-mod=readonly", "-m", "-json", name));
    assert.equal(module.Path, name);
    assert.equal(module.Version, candidateVersion);
    if (published) {
      assert.equal(module.Replace, undefined, `${name} unexpectedly resolved through a replacement`);
    } else {
      assert.ok(module.Replace?.Dir, `${name} must resolve to the candidate checkout`);
      assert.equal(realpathSync(module.Replace.Dir), realpathSync(checkout));
    }
    return { module: name, version: module.Version, candidateCheckout: Boolean(module.Replace) };
  });
  if (published) runGo("mod", "verify");
  const graph = runGo("list", "-mod=readonly", "-deps", ".").trim().split(/\r?\n/);
  const retired = prefix + "/ui-native/uikit";
  assert.ok(!graph.includes(retired), "Native consumers must not import the retired uikit package");
  if (legacy) {
    assert.ok(graph.includes(prefix + "/ui-native/csscompat"), "The CSS import fixture must exercise the saved style adapter");
  } else {
    const forbidden = ["github.com/qiyuanhuakai/dezirclip", `${prefix}/ui-native/csscompat`, "github.com/tdewolff/parse/v2"];
    assert.ok(graph.every(name => forbidden.every(path => name !== path && !name.startsWith(path + "/"))),
      "The scoped consumer pulled in a product, legacy controls or CSS parser");
    assert.ok(!graph.includes(`${prefix}/ui-presets`), "The scoped consumer loads the legacy preset catalog");
  }
  if (standalone) {
    const moduleGraph = runGo("list", "-mod=readonly", "-m", "-f", "{{.Path}}", "all").split(/\r?\n/);
    assert.ok(!moduleGraph.includes(`${prefix}/ui-presets`), "The standalone consumer requires the GPL preset module");
  } else if (!legacy) {
    assert.ok(graph.includes(`${prefix}/ui-presets/recipes/native`), "The form must consume the scoped native appearance");
    assert.ok(graph.includes(`${prefix}/ui-presets/recipes`), "The scoped presets consumer must use the packaged recipe entry");
  }
  console.log(JSON.stringify({
    profile,
    modules: resolved,
    passed: ["module-resolution", "build-and-run", "dependency-graph"],
    dependencyPackages: graph.length,
  }));
}

verify("originals");
verify("standalone");
verify("preset-recipes");
verify("legacy");
