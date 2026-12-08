// SPDX-License-Identifier: MIT
import { mkdirSync, readFileSync, readdirSync, writeFileSync } from "node:fs";
import { compileTheme } from "./compile-theme.mjs";
import { compileNativeSearchAppearance } from "./compile-native-search-appearance.mjs";

const args = process.argv.slice(2);
if (args.length > 1 || (args.length === 1 && args[0] !== "--check")) {
  throw new Error("Usage: node scripts/compile-builtin-themes.mjs [--check]");
}
const check = args[0] === "--check";
const source = new URL("../design/theme-recipes/", import.meta.url);
const destinations = [
  new URL("../packages/ui-react/src/recipes/", import.meta.url),
  new URL("../packages/ui-presets/recipes/", import.meta.url),
];

const recipes = new Map();
for (const name of readdirSync(source).filter(name => name.endsWith(".json")).sort()) {
  const compiled = compileTheme(JSON.parse(readFileSync(new URL(name, source), "utf8")));
  if (recipes.has(compiled.id)) throw new Error(`Duplicate builtin theme ID: ${compiled.id}`);
  recipes.set(compiled.id, compiled);
}
if (recipes.size === 0) throw new Error("No builtin theme descriptors found");

const nativeSearchSource = new URL("../design/native-search-appearance.json", import.meta.url);
const nativeSearch = compileNativeSearchAppearance(JSON.parse(readFileSync(nativeSearchSource, "utf8")), recipes);
const nativeSearchOutput = new URL("../packages/ui-presets/builtin-search-appearance.json", import.meta.url);
const nativeSearchData = JSON.stringify(nativeSearch, null, 2)
  .replace(/\[\s+(-?\d[\d.,\s-]*)\]/g, (_, numbers) => "[" + numbers.trim().replace(/\s+/g, " ") + "]") + "\n";
if (check) {
  if (readFileSync(nativeSearchOutput, "utf8") !== nativeSearchData) {
    throw new Error(`Compiled Native search appearance has drifted: ${nativeSearchOutput}`);
  }
} else {
  writeFileSync(nativeSearchOutput, nativeSearchData, "utf8");
}

for (const destination of destinations) {
  if (!check) mkdirSync(destination, { recursive: true });
  for (const name of readdirSync(destination)) {
    if (name.endsWith(".json") && !recipes.has(name.slice(0, -5))) throw new Error(`Orphaned builtin recipe: ${new URL(name, destination)}`);
  }
  for (const [id, compiled] of recipes) {
    const output = new URL(id + ".json", destination);
    const expected = JSON.stringify(compiled, null, 2) + "\n";
    if (check) {
      if (readFileSync(output, "utf8") !== expected) throw new Error(`Compiled builtin recipe has drifted: ${output}`);
    } else {
      writeFileSync(output, expected);
    }
  }
}
