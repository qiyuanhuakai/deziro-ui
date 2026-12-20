// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

import { fillRange, rgba, shadows } from "./native-appearance.mjs";

const parts = {
  header: "header",
  top: "headerTop",
  title: "headerTitle",
  button: "headerButton",
  hover: "headerButtonHover",
  pressed: "headerButtonPressed",
  active: "headerButtonActive",
  activeHover: "headerButtonActiveHover",
  activePressed: "headerButtonActivePressed",
};
const parent = {
  hover: "button",
  pressed: "hover",
  active: "button",
  activeHover: "active",
  activePressed: "active",
};

function widgetPaint({ fill, border, text, shadows: layers, fillOpacity, offset, ...metrics }) {
  return {
    ...metrics,
    fill: rgba(fill),
    border: rgba(border),
    opacity: 1,
    ...(text ? { text: rgba(text) } : {}),
    ...(offset ? { translateX: offset[0], translateY: offset[1] } : {}),
    ...(layers.length > 0 ? { shadows: shadows(layers) } : {}),
    ...(fillOpacity ? { fillRange: fillRange(fillOpacity) } : {}),
  };
}

// Keep the Native chrome and action states in an internal appearance
// companion. The public portable recipe continues to own its own controls.
export function compileNativeHeaderAppearance({ layout, paint, themes }, recipes) {
  if (Object.keys(themes).length !== recipes.size || ![...recipes.keys()].every(id => themes[id])) {
    throw new Error("Native header appearance must cover all built-in themes");
  }
  const output = {};
  for (const [id, recipe] of recipes) {
    const appearance = themes[id];
    output[id] = {};
    for (const mode of ["light", "dark"]) {
      const overrides = appearance[mode];
      if (!overrides || Object.keys(overrides).some(part => !Object.hasOwn(parts, part))) {
        throw new Error(`Invalid Native header parts for ${id}/${mode}`);
      }
      const font = recipe.modes[mode].tokens.fontFamilies.join(", ");
      const resolved = {};
      const styles = {};
      for (const [part, key] of Object.entries(parts)) {
        const geometry = Object.hasOwn(parent, part) ? "button" : part;
        resolved[part] = { ...(resolved[parent[part]] ?? paint[part]), ...overrides[part] };
        styles[key] = {
          ...layout[geometry],
          ...appearance.layout?.[geometry],
          ...(geometry === "title" || geometry === "button" ? { font } : {}),
          ...widgetPaint(resolved[part]),
        };
      }
      output[id][mode] = styles;
    }
  }
  return output;
}
