// SPDX-License-Identifier: MIT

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

export function compileNativeTagAppearance({ common, variants, themes }, recipes) {
  if (Object.keys(themes).length !== recipes.size || ![...recipes.keys()].every(id => themes[id])) {
    throw new Error("Native tag appearance must cover all built-in themes");
  }
  const roles = Object.keys(common);
  const output = {};
  for (const [id, recipe] of recipes) {
    output[id] = {};
    for (const mode of ["light", "dark"]) {
      const layers = [common, themes[id].common, themes[id][mode]];
      const resolved = resolveAppearanceRoles(roles, variants, layers, "tag " + id + "/" + mode);
      const tokens = recipe.modes[mode].tokens;
      output[id][mode] = Object.fromEntries(resolved.map(([role, style]) => [role, compileStyle(style, tokens)]));
    }
  }
  return output;
}
