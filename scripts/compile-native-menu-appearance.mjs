// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

import { fillRange, rgba, shadows } from "./native-appearance.mjs";

function compileStyle(source) {
  const { fill, border, text, shadows: layers, fillOpacity, ...layout } = source;
  return {
    ...layout,
    fill: rgba(fill),
    border: rgba(border),
    text: rgba(text),
    ...(layers ? { shadows: shadows(layers) } : {}),
    ...(fillOpacity ? { fillRange: fillRange(fillOpacity) } : {}),
  };
}

export function compileNativeMenuAppearance({ common, roles, themes }, recipes, palette) {
  if (Object.keys(themes).length !== recipes.size || ![...recipes.keys()].every(id => themes[id])) {
    throw new Error("Native menu appearance must cover all built-in themes");
  }
  const output = {};
  for (const [id, recipe] of recipes) {
    output[id] = {};
    for (const mode of ["light", "dark"]) {
      const appearance = themes[id][mode];
      if (!appearance || Object.keys(appearance).some(role => !Object.hasOwn(roles, role))) {
        throw new Error(`Invalid Native menu appearance for ${id}/${mode}`);
      }
      const font = recipe.modes[mode].tokens.fontFamilies.join(", ");
      output[id][mode] = {
        transitionMs: palette[id][mode].TransitionMs,
        ...Object.fromEntries(Object.entries(roles).map(([name, base]) => [
          name, compileStyle({ ...common, ...base, font, ...appearance[name] }),
        ])),
      };
    }
  }
  return output;
}
