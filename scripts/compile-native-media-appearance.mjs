// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

import { rgba } from "./native-appearance.mjs";

const parts = {
  name: "attachmentName",
  compactName: "attachmentNameCompact",
  icon: "attachmentIcon",
  image: "attachmentImage",
  compactImage: "attachmentImageCompact",
  pending: "attachmentImagePending",
  compactPending: "attachmentImageCompactPending",
  unavailable: "attachmentImageUnavailable",
  compactUnavailable: "attachmentImageCompactUnavailable",
  missing: "attachmentImageMissing",
  compactMissing: "attachmentImageCompactMissing",
};
const labels = new Set(["name", "compactName", "unavailable", "compactUnavailable", "missing", "compactMissing"]);

export function compileNativeMediaAppearance({ common, themes }, recipes) {
  if (Object.keys(themes).length !== recipes.size || ![...recipes.keys()].every(id => themes[id])) {
    throw new Error("Native media appearance must cover all built-in themes");
  }
  const output = {};
  for (const [id, recipe] of recipes) {
    output[id] = {};
    for (const mode of ["light", "dark"]) {
      const appearance = [common, themes[id].common, themes[id][mode]];
      if (appearance.some(layer => !layer || Object.keys(layer).some(part => !Object.hasOwn(parts, part)))) {
        throw new Error("Invalid Native media appearance parts for " + id + "/" + mode);
      }
      const font = recipe.modes[mode].tokens.fontFamilies.join(", ");
      output[id][mode] = Object.fromEntries(Object.entries(parts).map(([part, name]) => {
        const { fill, border, text, ...layout } = Object.assign({}, ...appearance.map(layer => layer[part]));
        return [name, {
          ...layout,
          ...(fill ? { fill: rgba(fill) } : {}),
          ...(border ? { border: rgba(border) } : {}),
          ...(text ? { text: rgba(text) } : {}),
          ...(labels.has(part) ? { font } : {}),
        }];
      }));
    }
  }
  return output;
}
