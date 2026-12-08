// SPDX-License-Identifier: MIT

import { rgba, shadows } from "./native-appearance.mjs";

const parts = {
  toolbar: "historyActions",
  icon: "historyActionIcon",
  action: "historyAction",
  actionHover: "historyActionHover",
  actionPressed: "historyActionPressed",
  active: "historyActionActive",
  activeHover: "historyActionActiveHover",
  activePressed: "historyActionActivePressed",
  tags: "historyTags",
  tag: "historyTag",
  compactToolbar: "historyActionsCompact",
  compactIcon: "historyActionCompactIcon",
  compactAction: "historyActionCompact",
  compactActionHover: "historyActionCompactHover",
  compactActionPressed: "historyActionCompactPressed",
  compactActive: "historyActionCompactActive",
  compactActiveHover: "historyActionCompactActiveHover",
  compactActivePressed: "historyActionCompactActivePressed",
  compactTags: "historyTagsCompact",
  compactTag: "historyTagCompact",
  compactAnchor: "historyActionsCompactAnchor",
};
const labels = new Set(["action", "active", "tag", "compactAction", "compactActive", "compactTag"]);

export function compileNativeCardActionsAppearance({ common, themes }, recipes) {
  if (Object.keys(themes).length !== recipes.size || ![...recipes.keys()].every(id => themes[id])) {
    throw new Error("Native history actions must cover all built-in themes");
  }
  const output = {};
  for (const [id, recipe] of recipes) {
    output[id] = {};
    for (const mode of ["light", "dark"]) {
      const appearance = [common, themes[id].common, themes[id][mode]];
      if (appearance.some(layer => !layer || Object.keys(layer).some(part => !Object.hasOwn(parts, part)))) {
        throw new Error("Invalid Native history actions for " + id + "/" + mode);
      }
      const font = recipe.modes[mode].tokens.fontFamilies.join(", ");
      output[id][mode] = Object.fromEntries(Object.entries(parts).map(([part, name]) => {
        const { fill, border, text, shadows: layers, ...layout } = Object.assign({}, ...appearance.map(layer => layer[part]));
        return [name, {
          ...layout,
          ...(fill ? { fill: rgba(fill) } : {}),
          ...(border ? { border: rgba(border) } : {}),
          ...(text ? { text: rgba(text) } : {}),
          ...(layers ? { shadows: shadows(layers) } : {}),
          ...(labels.has(part) ? { font } : {}),
        }];
      }));
    }
  }
  return output;
}
