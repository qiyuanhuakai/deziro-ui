// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only
import { readFileSync, readdirSync } from "node:fs";
import { compileDesktopWidgets } from "./compile-desktop-widgets.mjs";
import { replaceLegacyScrollbarAppearance } from "./compile-web-scrollbar-appearance.mjs";
import { replaceLegacySemanticAppearance } from "./compile-web-semantic-appearance.mjs";

// The historical documents remain independently maintained. Only their marked
// semantic and scrollbar sections are mirrors of the modern author sources.
export function maintainLegacyDesktop(recipes, compat, scrollbar, writeAppearance) {
  const dir = new URL("../design/web-desktop/", import.meta.url);
  for (const file of readdirSync(dir)) {
    if (file.endsWith(".css") && !recipes.has(file.slice(0, -4))) throw new Error("Unowned legacy stylesheet " + file);
  }
  for (const [id, rules] of compat) {
    const output = new URL(`../design/web-desktop/${id}.css`, import.meta.url);
    writeAppearance(output, replaceLegacySemanticAppearance(readFileSync(output, "utf8"), id, rules));
  }

  const legacyGlass = new URL("../design/web-desktop/liquid-glass.css", import.meta.url);
  writeAppearance(legacyGlass, replaceLegacyScrollbarAppearance(readFileSync(legacyGlass, "utf8"), scrollbar.compatibility));
  const widgetThemes = ["retro", "macos", "liquid-glass", "scifi", "mica", "acrylic"];
  if (recipes.size !== widgetThemes.length || !widgetThemes.every(id => recipes.has(id))) {
    throw new Error("Desktop widget paint must cover all built-in recipes");
  }
  writeAppearance(new URL("../packages/ui-react/src/styles/desktop-widgets.css", import.meta.url),
    compileDesktopWidgets(widgetThemes.map(id => [id, readFileSync(new URL("../design/web-desktop/" + id + ".css", import.meta.url), "utf8")])));
}
