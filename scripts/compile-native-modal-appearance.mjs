// SPDX-License-Identifier: MIT

import { fillRange, rgba, shadows } from "./native-appearance.mjs";

const roles = [
  "confirm", "confirmBackdrop", "confirmTitle", "confirmMessage", "confirmCancel", "confirmPrimary",
  "tag", "tagBackdrop", "tagTitle", "tagHeading", "tagClose", "tagCloseIcon",
  "tagField", "tagFieldLabel", "tagInput",
  "tagConfirmMessage", "tagConfirmActions", "tagConfirmCancel", "tagConfirmPrimary",
];

function compilePaint(source, tokens) {
  const style = { ...source };
  for (const key of ["fill", "border", "text"]) {
    if (style[key] !== undefined) style[key] = rgba(style[key] === "$text" ? tokens.text : style[key]);
  }
  if (style.font === "$interface") style.font = tokens.fontFamilies.join(", ");
  if (style.shadows) style.shadows = shadows(style.shadows);
  if (style.fillOpacity) {
    style.fillRange = fillRange(style.fillOpacity);
    delete style.fillOpacity;
  }
  return style;
}

export function compileNativeModalAppearance({ common, variants, themes }, recipes) {
  if (Object.keys(themes).length !== recipes.size || ![...recipes.keys()].every(id => themes[id])) {
    throw new Error("Native modal appearance must cover all built-in themes");
  }
  const output = {};
  for (const [id, recipe] of recipes) {
    output[id] = {};
    for (const mode of ["light", "dark"]) {
      const layers = [common, themes[id].common, themes[id][mode]];
      if (layers.some(layer => !layer || Object.keys(layer).some(role => !roles.includes(role)))) {
        throw new Error(`Invalid Native modal roles for ${id}/${mode}`);
      }
      const resolved = new Map();
      const resolving = new Set();
      function resolve(role) {
        if (resolved.has(role)) return resolved.get(role);
        if (!roles.includes(role) || resolving.has(role)) {
          throw new Error(`Invalid Native modal role inheritance: ${role}`);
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
      const tokens = recipe.modes[mode].tokens;
      output[id][mode] = Object.fromEntries(roles.map(role => [role, compilePaint(resolve(role), tokens)]));
    }
  }
  return output;
}
