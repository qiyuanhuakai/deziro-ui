// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

import { fillRange, rgba, shadows } from "./native-appearance.mjs";

const parts = {
  header: "headerSearch",
  headerFilters: "headerFilters",
  headerChoice: "headerFilter",
  headerSelected: "headerFilterSelected",
  filter: "filter",
  filterSelected: "filterSelected",
  filterAction: "filterAction",
  field: "searchInput",
  searchGlyph: "searchIcon",
  modes: "searchModes",
  mode: "searchMode",
  modeSelected: "searchModeSelected",
  modeGlyph: "searchModeIcon",
  modeLabel: "searchModeLabel",
  loading: "searchSpinner",
  error: "searchError",
  count: "searchCount",
  clear: "searchClear",
  mark: "mark",
  match: "match",
  history: "history",
  historyItem: "historyItem",
  historyIcon: "historyIcon",
  historyEmpty: "historyEmpty",
};
const labels = new Set([
  "headerChoice", "filter", "filterAction", "field", "modeGlyph", "modeLabel",
  "error", "count", "clear", "match", "historyItem", "historyEmpty",
]);

export function compileNativeSearchCompatibilityAppearance({ common, themes }, recipes) {
  if (Object.keys(themes).length !== recipes.size || ![...recipes.keys()].every(id => themes[id])) {
    throw new Error("Native compatibility search must cover all built-in themes");
  }
  const output = {};
  for (const [id, recipe] of recipes) {
    output[id] = {};
    for (const mode of ["light", "dark"]) {
      const appearance = [common, themes[id].common, themes[id][mode]];
      if (appearance.some(layer => !layer || Object.keys(layer).some(part => !Object.hasOwn(parts, part)))) {
        throw new Error("Invalid Native compatibility search for " + id + "/" + mode);
      }
      const font = recipe.modes[mode].tokens.fontFamilies.join(", ");
      output[id][mode] = Object.fromEntries(Object.entries(parts).map(([part, name]) => {
        const { fill, border, text, fillOpacity, shadows: layers, ...layout } = Object.assign({}, ...appearance.map(layer => layer[part]));
        return [name, {
          ...layout,
          ...(fill ? { fill: rgba(fill) } : {}),
          ...(border ? { border: rgba(border) } : {}),
          ...(text ? { text: rgba(text) } : {}),
          ...(fillOpacity ? { fillRange: fillRange(fillOpacity) } : {}),
          ...(layers ? { shadows: shadows(layers) } : {}),
          ...(labels.has(part) ? { font } : {}),
        }];
      }));
    }
  }
  return output;
}
