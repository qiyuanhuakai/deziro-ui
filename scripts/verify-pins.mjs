// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

import assert from "node:assert/strict";
import { readFileSync } from "node:fs";

const read = file => readFileSync(new URL("../" + file, import.meta.url), "utf8");
const json = file => JSON.parse(read(file));
const react = json("packages/ui-react/package.json");
const tag = "v" + react.version;
const live = "scripts/fixtures/native-live/";
const archive = "https://github.com/qiyuanhuakai/deziro-ui/releases/download/" + tag +
  "/deziro-ui-react-" + react.version + ".tgz";
const toolkit = "github.com/egoist/mygo";
const prefix = "github.com/qiyuanhuakai/deziro-ui/packages/";
const native = prefix + "ui-native";
const presets = prefix + "ui-presets";
const pins = new Map();
function versionOf(text, dependency) {
  const tokens = text.split(/\r?\n/).map(line => line.trim().replace(/^require\s+/, "").split(/\s+/));
  return tokens.find(([name]) => name === dependency)?.[1];
}
const mygo = versionOf(read("packages/ui-native/go.mod"), toolkit);
assert.match(mygo, /^v\d+\.\d+\.\d+/);
const modules = [
  ["packages/ui-native", []], ["packages/ui-presets", [native]], ["examples/native", [native]],
  [live + "windows-ime", [native]], [live + "linux-gtk", [native, presets]], [live + "windows-webview2", []],
];
for (const [directory, deps] of modules) {
  const manifest = read(directory + "/go.mod");
  const sums = read(directory + "/go.sum").split(/\r?\n/);
  assert.doesNotMatch(manifest, /^replace\s/m, directory + " must be installable away from this checkout");
  for (const name of [toolkit, ...deps]) {
    const version = name === toolkit ? mygo : tag;
    assert.equal(versionOf(manifest, name), version, directory + " must pin " + name + " " + version);
    for (const suffix of ["", "/go.mod"]) {
      const id = name + " " + version + suffix;
      const lines = sums.filter(line => line.startsWith(id + " h1:"));
      assert.equal(lines.length, 1, directory + "/go.sum missing exact pin " + id);
      if (pins.has(id)) assert.equal(lines[0], pins.get(id), directory + " disagrees on " + id);
      pins.set(id, lines[0]);
    }
  }
}
assert.ok(read("packages/go.work").includes("replace " + native + " " + tag + " => ./ui-native"));
const webview = live + "windows-webview2";
for (const dir of ["examples/react", webview]) {
  assert.equal(json(dir + "/package.json").dependencies[react.name], archive, dir + " needs the current archive");
}
const lock = read("examples/react/pnpm-lock.yaml");
const references = lock.match(/https:\/\/github\.com\/qiyuanhuakai\/deziro-ui\/releases\/download\/[^\s'(){}]+\.tgz/g);
assert.ok(references?.length && references.every(url => url === archive), "React starter lock uses another archive");
const locked = json(webview + "/package-lock.json").packages;
assert.equal(locked[""].dependencies[react.name], archive);
assert.equal(locked["node_modules/" + react.name].resolved, archive);
assert.equal(locked["node_modules/" + react.name].version, react.version);
for (const path of ["README.md", "packages/ui-react/README.md"]) {
  assert.ok(read(path).includes(archive), path + " has stale installation instructions");
}
for (const path of ["README.md", "examples/native/README.md", "examples/react/README.md", "docs/authoring.md",
  "docs/explorer.md", "packages/ui-presets/README.md", "packages/ui-native/README.md"]) {
  assert.ok(read(path).includes(tag), path + " must reference " + tag);
}
for (const path of ["README.md", "packages/ui-native/README.md", "examples/native/README.md"]) {
  assert.ok(read(path).includes(mygo), path + " must reference " + mygo);
}
console.log("Verified release pins", tag, "MyGo", mygo);
