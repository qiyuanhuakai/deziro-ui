// SPDX-License-Identifier: MIT
import { mkdirSync, readFileSync, readdirSync, writeFileSync } from "node:fs";
import { compileTheme } from "./compile-theme.mjs";
import { compileWebMenuAppearance } from "./compile-web-menu-appearance.mjs";
import { compileWebSelectAppearance } from "./compile-web-select-appearance.mjs";
import { compileWebSettingsAppearance } from "./compile-web-settings-appearance.mjs";
import { compileNativeBackupAppearance } from "./compile-native-backup-appearance.mjs";
import { compileNativeCardAppearance } from "./compile-native-card-appearance.mjs";
import { compileNativeCardActionsAppearance } from "./compile-native-card-actions-appearance.mjs";
import { compileNativeCharacterAppearance } from "./compile-native-character-appearance.mjs";
import { compileNativeFieldAppearance } from "./compile-native-field-appearance.mjs";
import { compileNativeHeaderAppearance } from "./compile-native-header-appearance.mjs";
import { compileNativeHistoryDetailsAppearance } from "./compile-native-history-details-appearance.mjs";
import { compileNativeMediaAppearance } from "./compile-native-media-appearance.mjs";
import { compileNativeMenuAppearance } from "./compile-native-menu-appearance.mjs";
import { compileNativeModalAppearance } from "./compile-native-modal-appearance.mjs";
import { compileNativePalette } from "./compile-native-palette.mjs";
import { compileNativePreviewAppearance } from "./compile-native-preview-appearance.mjs";
import { compileNativeSearchCompatibilityAppearance } from "./compile-native-search-compatibility-appearance.mjs";
import { compileNativeSearchAppearance } from "./compile-native-search-appearance.mjs";
import { compileNativeSwitchAppearance } from "./compile-native-switch-appearance.mjs";
import { compileNativeTagAppearance } from "./compile-native-tag-appearance.mjs";
import { compileLayeredNativeAppearance } from "./native-appearance.mjs";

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

const paletteSource = new URL("../design/native-palette.json", import.meta.url);
const paletteOutput = new URL("../packages/ui-presets/builtin-presets.json", import.meta.url);
const palette = JSON.stringify(compileNativePalette(JSON.parse(readFileSync(paletteSource, "utf8")), recipes), null, 2) + "\n";
if (check) {
  if (readFileSync(paletteOutput, "utf8") !== palette) {
    throw new Error(`Compiled Native palette has drifted: ${paletteOutput}`);
  }
} else {
  writeFileSync(paletteOutput, palette, "utf8");
}

for (const [family, compile] of [
  ["menu", compileWebMenuAppearance],
  ["select", compileWebSelectAppearance],
  ["settings", compileWebSettingsAppearance],
]) {
  const source = new URL(`../design/web-${family}-appearance.json`, import.meta.url);
  const output = new URL(`../packages/ui-react/src/styles/preset-${family}.css`, import.meta.url);
  const data = compile(JSON.parse(readFileSync(source, "utf8")), recipes);
  if (check) {
    if (readFileSync(output, "utf8") !== data) {
      throw new Error(`Compiled Web ${family} appearance has drifted: ${output}`);
    }
  } else {
    writeFileSync(output, data, "utf8");
  }
}

for (const [family, compile] of [
  ["search", compileNativeSearchAppearance],
  ["search-compatibility", compileNativeSearchCompatibilityAppearance],
  ["backup", compileNativeBackupAppearance],
  ["header", compileNativeHeaderAppearance],
  ["switch", compileNativeSwitchAppearance],
  ["card", compileNativeCardAppearance],
  ["card-actions", compileNativeCardActionsAppearance],
  ["character", compileNativeCharacterAppearance],
  ["field", compileNativeFieldAppearance],
  ["modal", compileNativeModalAppearance],
  ["menu", compileNativeMenuAppearance],
  ["tag", compileNativeTagAppearance],
  ["preview", compileNativePreviewAppearance],
  ["media", compileNativeMediaAppearance],
  ["settings", compileLayeredNativeAppearance],
  ["select", compileLayeredNativeAppearance],
  ["feedback", compileLayeredNativeAppearance],
  ["history-details", compileNativeHistoryDetailsAppearance],
  ["privacy", compileLayeredNativeAppearance],
  ["hotkey", compileLayeredNativeAppearance],
  ["support", compileLayeredNativeAppearance],
]) {
  const source = new URL(`../design/native-${family}-appearance.json`, import.meta.url);
  const appearance = compile(JSON.parse(readFileSync(source, "utf8")), recipes, family);
  const output = new URL(`../packages/ui-presets/builtin-${family}-appearance.json`, import.meta.url);
  const data = JSON.stringify(appearance, null, 2)
    .replace(/\[\s+(-?\d[\d.,\s-]*)\]/g, (_, numbers) => "[" + numbers.trim().replace(/\s+/g, " ") + "]") + "\n";
  if (check) {
    if (readFileSync(output, "utf8") !== data) {
      throw new Error(`Compiled Native ${family} appearance has drifted: ${output}`);
    }
  } else {
    writeFileSync(output, data, "utf8");
  }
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
