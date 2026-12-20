// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

import { fillRange, rgba, shadows } from "./native-appearance.mjs";

const parts = {
  panel: "previewToolbar",
  title: "previewToolbarTitle",
  action: "previewToolbarButton",
  actionHover: "previewToolbarButtonHover",
  selected: "previewToolbarActive",
  selectedHover: "previewToolbarActiveHover",
  actualSize: "previewToolbarActual",
  actualSizeHover: "previewToolbarActualHover",
  opacityTrack: "previewOpacityTrack",
  opacityThumb: "previewOpacityThumb",
};

function compilePart({ fill, border, text, fillOpacity, borderOpacity, shadows: layers, ...layout }) {
  return {
    ...layout,
    ...(fill ? { fill: rgba(fill) } : {}),
    ...(border ? { border: rgba(border) } : {}),
    ...(text ? { text: rgba(text) } : {}),
    ...(fillOpacity ? { fillRange: fillRange(fillOpacity) } : {}),
    ...(borderOpacity ? { borderRange: fillRange(borderOpacity) } : {}),
    ...(layers ? { shadows: shadows(layers) } : {}),
  };
}

export function compileNativePreviewAppearance({ common, themes }, recipes) {
  if (Object.keys(themes).length !== recipes.size || ![...recipes.keys()].every(id => themes[id])) {
    throw new Error("Native preview toolbar must cover all built-in themes");
  }
  const output = {};
  for (const [id, recipe] of recipes) {
    output[id] = {};
    for (const mode of ["light", "dark"]) {
      const appearance = [common, themes[id].common, themes[id][mode]];
      if (appearance.some(layer => !layer || Object.keys(layer).some(part => !Object.hasOwn(parts, part)))) {
        throw new Error(`Invalid Native preview toolbar parts for ${id}/${mode}`);
      }
      if (themes[id].squareFrame !== undefined && typeof themes[id].squareFrame !== "boolean") {
        throw new Error("Invalid preview frame for " + id);
      }
      const font = recipe.modes[mode].tokens.fontFamilies.join(", ");
      output[id][mode] = Object.fromEntries(Object.entries(parts).map(([part, name]) => [
        name, compilePart(Object.assign(
          part === "title" || part === "actualSize" ? { font } : {}, ...appearance.map(layer => layer[part]),
        )),
      ]));
      output[id][mode].frame = { Square: themes[id].squareFrame ?? false };
    }
  }
  return output;
}
