// SPDX-License-Identifier: MIT
import { mkdirSync, readFileSync, readdirSync, writeFileSync } from "node:fs";
import { compileTheme } from "./compile-theme.mjs";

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
  const output = compiled.id + ".json";
  if (recipes.has(output)) throw new Error(`Duplicate builtin theme ID: ${compiled.id}`);
  recipes.set(output, JSON.stringify(compiled, null, 2) + "\n");
}
if (recipes.size === 0) throw new Error("No builtin theme descriptors found");

for (const destination of destinations) {
  if (!check) mkdirSync(destination, { recursive: true });
  for (const name of readdirSync(destination)) {
    if (name.endsWith(".json") && !recipes.has(name)) throw new Error(`Orphaned builtin recipe: ${new URL(name, destination)}`);
  }
  for (const [name, expected] of recipes) {
    const output = new URL(name, destination);
    if (check) {
      if (readFileSync(output, "utf8") !== expected) throw new Error(`Compiled builtin recipe has drifted: ${output}`);
    } else {
      writeFileSync(output, expected);
    }
  }
}
