// SPDX-License-Identifier: MIT

import { fillRange, resolveAppearanceRoles, rgba, shadows } from "./native-appearance.mjs";

function compilePaint(source, tokens) {
  const style = { ...source };
  for (const key of ["fill", "border", "text"]) {
    const color = source[key];
    if (color !== undefined) style[key] = rgba(color.startsWith("$") ? tokens[color.slice(1)] : color);
  }
  if (source.font === "$interface") style.font = tokens.fontFamilies.join(", ");
  if (source.gradient) {
    const { angle, from, to } = source.gradient;
    style.gradient = { angle, from: rgba(from), to: rgba(to) };
  }
  if (source.shadows) style.shadows = shadows(source.shadows);
  if (source.fillOpacity) {
    style.fillRange = fillRange(source.fillOpacity);
    delete style.fillOpacity;
  }
  return style;
}

export function compileNativeSettingsAppearance({ common, variants, themes }, recipes) {
  if (Object.keys(themes).length !== recipes.size || ![...recipes.keys()].every(id => themes[id])) {
    throw new Error("Native settings appearance must cover all built-in themes");
  }
  const roles = Object.keys(common);
  const output = {};
  for (const [id, recipe] of recipes) {
    output[id] = {};
    for (const mode of ["light", "dark"]) {
      const layers = [common, themes[id].common, themes[id][mode]];
      const resolved = resolveAppearanceRoles(roles, variants, layers, "settings " + id + "/" + mode);
      const tokens = recipe.modes[mode].tokens;
      output[id][mode] = Object.fromEntries(resolved.map(([role, style]) => [role, compilePaint(style, tokens)]));
    }
  }
  return output;
}
