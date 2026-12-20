// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

import { fillRange, resolveAppearanceRoles, rgba, shadows } from "./native-appearance.mjs";

function compileStyle(style, tokens) {
  const result = { ...style };
  for (const key of ["fill", "border", "text"]) {
    const color = style[key];
    if (color !== undefined) result[key] = rgba(color.startsWith("$") ? tokens[color.slice(1)] : color);
  }
  if (style.font === "$interface") result.font = tokens.fontFamilies.join(", ");
  if (style.shadows) result.shadows = shadows(style.shadows);
  if (style.fillOpacity) {
    result.fillRange = fillRange(style.fillOpacity);
    delete result.fillOpacity;
  }
  return result;
}

export function compileNativeTagAppearance({ common, variants, themes }, recipes, palette) {
  if (Object.keys(themes).length !== recipes.size || ![...recipes.keys()].every(id => themes[id])) {
    throw new Error("Native tag appearance must cover all built-in themes");
  }
  const roles = Object.keys(common);
  const tags = {};
  const suggestions = {};
  for (const [id, recipe] of recipes) {
    tags[id] = {};
    suggestions[id] = {};
    for (const mode of ["light", "dark"]) {
      const layers = [common, themes[id].common, themes[id][mode]];
      const resolved = resolveAppearanceRoles(roles, variants, layers, "tag " + id + "/" + mode);
      const tokens = recipe.modes[mode].tokens;
      tags[id][mode] = {};
      suggestions[id][mode] = { transitionMs: palette[id][mode].TransitionMs };
      for (const [role, style] of resolved) {
        const target = role.startsWith("tagSuggestion") ? suggestions : tags;
        target[id][mode][role] = compileStyle(style, tokens);
      }
    }
  }
  return { tags, suggestions };
}
