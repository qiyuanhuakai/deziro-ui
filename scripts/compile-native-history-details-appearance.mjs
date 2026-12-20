// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

import { rgba, shadows } from "./native-appearance.mjs";

const parts = {
  meta: "historyMeta",
  compactMeta: "historyMetaCompact",
  source: "historySource",
  time: "historyTime",
  content: "historyContent",
  compactContent: "historyContentCompact",
  concealed: "historyConcealed",
  compactPin: "historyCompactPin",
  previewPlaceholder: "historyPreviewPlaceholder",
  richContent: "historyRichContent",
  compactRichContent: "historyRichContentCompact",
  code: "historyCode",
  ocrDone: "historyOCRBadgeDone",
  ocrProcessing: "historyOCRBadgeProcessing",
  ocrFailed: "historyOCRBadgeFailed",
  ocrUnsupported: "historyOCRBadgeUnsupported",
  ocrSection: "historyOCRSection",
  ocrButton: "historyOCRButton",
  ocrContent: "historyOCRContent",
};
const labels = new Set([
  "source", "time", "content", "compactContent", "concealed", "previewPlaceholder",
  "richContent", "compactRichContent", "code", "ocrDone", "ocrProcessing", "ocrFailed",
  "ocrUnsupported", "ocrButton", "ocrContent",
]);

export function compileNativeHistoryDetailsAppearance({ common, themes }, recipes) {
  if (Object.keys(themes).length !== recipes.size || ![...recipes.keys()].every(id => themes[id])) {
    throw new Error("Native history details must cover all built-in themes");
  }
  const output = {};
  for (const [id, recipe] of recipes) {
    output[id] = {};
    for (const mode of ["light", "dark"]) {
      const appearance = [common, themes[id].common, themes[id][mode]];
      if (appearance.some(layer => !layer || Object.keys(layer).some(part => !Object.hasOwn(parts, part)))) {
        throw new Error("Invalid Native history details for " + id + "/" + mode);
      }
      const tokens = recipe.modes[mode].tokens;
      output[id][mode] = Object.fromEntries(Object.entries(parts).map(([part, name]) => {
        const { fill, border, text, shadows: layers, ...layout } = Object.assign({}, ...appearance.map(layer => layer[part]));
        const fonts = layout.usesMonoFont ? tokens.monospaceFontFamilies : tokens.fontFamilies;
        return [name, {
          ...layout,
          ...(fill ? { fill: rgba(fill) } : {}),
          ...(border ? { border: rgba(border) } : {}),
          ...(text ? { text: rgba(text) } : {}),
          ...(layers ? { shadows: shadows(layers) } : {}),
          ...(labels.has(part) ? { font: fonts.join(", ") } : {}),
        }];
      }));
    }
  }
  return output;
}
