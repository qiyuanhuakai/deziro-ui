// SPDX-License-Identifier: MIT

const backupRoles = [
  "backdrop", "dialog", "title", "field", "label", "choices",
  "choice", "choiceSelected", "choiceHover", "choiceSelectedHover",
  "radio", "radioChecked", "input", "inputFocus", "pathRow", "browse",
  "browseHover", "actions", "cancel", "cancelHover", "submit",
  "submitHover", "submitDisabled", "preview", "previewRow",
  "replaceConfirmation", "replaceConfirmationChecked", "replaceMark",
  "replaceMarkChecked", "replaceMarkHover", "error",
];

function rgba(color) {
  if (typeof color !== "string" || !/^#[\da-f]{6}([\da-f]{2})?$/i.test(color)) {
    throw new Error(`Invalid Native backup color: ${color}`);
  }
  const bytes = color.slice(1).match(/../g).map(part => parseInt(part, 16));
  return bytes.length === 3 ? [...bytes, 255] : bytes;
}

function fillRange(stops) {
  if (stops[0]?.percent !== 0 || stops.at(-1)?.percent !== 100 ||
      stops.some(({ percent }, index) => !Number.isInteger(percent) || (index > 0 && percent <= stops[index - 1].percent))) {
    throw new Error("Native backup fill opacity stops must increase from 0 to 100");
  }
  const colors = stops.map(({ percent, color }) => ({ percent, rgba: rgba(color) }));
  return { clear: colors[0].rgba, full: colors.at(-1).rgba, stops: colors };
}

function compileStyle(source, tokens) {
  const style = { ...source };
  for (const key of ["fill", "border", "text"]) {
    if (style[key] !== undefined) style[key] = rgba(style[key] === "$text" ? tokens.text : style[key]);
  }
  if (style.font === "$interface") style.font = tokens.fontFamilies.join(", ");
  if (style.font === "$mono") style.font = tokens.monospaceFontFamilies.join(", ");
  if (style.shadows) {
    style.shadows = style.shadows.map(({ color, x, y, blur, spread, inset }) => ({
      color: rgba(color), values: [x, y, blur, spread], ...(inset ? { inset } : {}),
    }));
  }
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
