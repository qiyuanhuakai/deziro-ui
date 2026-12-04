import { execFileSync } from "node:child_process";
import { copyFileSync, mkdtempSync, readFileSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { fileURLToPath } from "node:url";
import { writeCompiledThemes } from "./fixtures/theme-author/write-compiled.mjs";

const go = process.env.DEZIRO_GO ?? "go";
const env = { ...process.env, CGO_ENABLED: "0", GOWORK: "off" };
const native = new URL("../packages/ui-native/", import.meta.url);
const presets = new URL("../packages/ui-presets/", import.meta.url);
const toolchain = readFileSync(new URL("go.mod", native), "utf8").match(/^go .+$/m)?.[0];
if (!toolchain) throw Error("The Native package must declare its Go toolchain");

function verify(profile, legacy) {
  const workspace = mkdtempSync(join(tmpdir(), `deziro-${profile}-`));
  const localPath = url => JSON.stringify(fileURLToPath(url).replaceAll("\\", "/"));
  const prefix = "github.com/qiyuanhuakai/deziro-ui/packages";
  copyFileSync(new URL(`fixtures/native-controls/${profile}.go`, import.meta.url), join(workspace, "main.go"));
  if (!legacy) {
    writeCompiledThemes(workspace);
    for (const id of ["retro", "mica", "acrylic", "macos", "liquid-glass", "scifi"]) {
      const name = `${id}.json`;
      copyFileSync(new URL("recipes/" + name, presets), join(workspace, name));
    }
    copyFileSync(new URL("fixtures/native-controls/recipe.go", import.meta.url), join(workspace, "recipe.go"));
  }
  writeFileSync(join(workspace, "go.mod"), [
    `module deziro-${profile}-fixture`, "", toolchain, "",
    `require ${prefix}/ui-native v0.4.1`,
    `replace ${prefix}/ui-native => ${localPath(native)}`,
    ...(legacy ? [
      `require ${prefix}/ui-presets v0.4.1`,
      `replace ${prefix}/ui-presets => ${localPath(presets)}`,
    ] : []),
    "",
  ].join("\n"));
  execFileSync(go, ["run", "-mod=mod", "."], { cwd: workspace, env, stdio: "inherit" });
  const graph = execFileSync(go, ["list", "-mod=readonly", "-deps", "."], { cwd: workspace, env, encoding: "utf8" });
  if (!legacy && /github\.com\/qiyuanhuakai\/(?:dezirclip|deziro-ui\/packages\/ui-(?:presets|native\/uikit))/.test(graph)) {
    throw Error("The independent Native controls pulled in a product or legacy preset");
  }
  console.log(`Verified ${profile} Native consumer (${graph.trim().split(/\r?\n/).length} dependency packages)`);
}

verify("mit", false);
verify("legacy", true);
