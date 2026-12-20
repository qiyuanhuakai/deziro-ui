// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

import { fillRange, rgba, shadows } from "./native-appearance.mjs";

const backupRoles = [
  "backdrop", "dialog", "title", "field", "label", "choices",
  "choice", "choiceSelected", "choiceHover", "choiceSelectedHover",
  "radio", "radioChecked", "input", "inputFocus", "pathRow", "browse",
  "browseHover", "actions", "cancel", "cancelHover", "submit",
  "submitHover", "submitDisabled", "preview", "previewRow",
  "replaceConfirmation", "replaceConfirmationChecked", "replaceMark",
  "replaceMarkChecked", "replaceMarkHover", "error",
];

function compileStyle(source, tokens) {
  const style = { ...source };
  for (const key of ["fill", "border", "text"]) {
    if (style[key] !== undefined) style[key] = rgba(style[key] === "$text" ? tokens.text : style[key]);
  }
  if (style.font === "$interface") style.font = tokens.fontFamilies.join(", ");
  if (style.font === "$mono") style.font = tokens.monospaceFontFamilies.join(", ");
  if (style.shadows) style.shadows = shadows(style.shadows);
  if (style.fillOpacity) {
    style.fillRange = fillRange(style.fillOpacity);
    delete style.fillOpacity;
  }
  return style;
}

export function compileNativeBackupAppearance({ common, variants, themes }, recipes) {
  if (Object.keys(themes).length !== recipes.size || ![...recipes.keys()].every(id => themes[id])) {
    throw new Error("Native backup appearance must cover all built-in themes");
  }
  const output = {};
  for (const [id, recipe] of recipes) {
    output[id] = {};
    for (const mode of ["light", "dark"]) {
      const layers = [common, themes[id].common, themes[id][mode]];
      const resolved = new Map();
      const resolving = new Set();
      function resolve(role) {
        if (resolved.has(role)) return resolved.get(role);
        if (!backupRoles.includes(role) || resolving.has(role)) {
          throw new Error(`Invalid Native backup role inheritance: ${role}`);
        }
        resolving.add(role);
        const parent = variants[role];
        const style = { ...(parent ? resolve(parent) : {}) };
        for (const layer of layers) Object.assign(style, layer[role]);
        for (const key of Object.keys(style)) {
          if (style[key] === null) delete style[key];
        }
        resolving.delete(role);
        resolved.set(role, style);
        return style;
      }

      output[id][mode] = Object.fromEntries(backupRoles.map(role => {
        const widget = "backup" + role[0].toUpperCase() + role.slice(1);
        return [widget, compileStyle(resolve(role), recipe.modes[mode].tokens)];
      }));
    }
  }
  return output;
}
