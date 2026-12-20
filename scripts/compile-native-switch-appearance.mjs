// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

import { fillRange, rgba, shadows } from "./native-appearance.mjs";

const states = ["Track", "TrackOn", "Thumb", "ThumbOn", "Left", "LeftOn", "Right", "RightOn"];

function compilePaint(source, tokens) {
  const style = { opacity: 1, ...source };
  for (const key of ["fill", "border", "text"]) {
    if (style[key] !== undefined) style[key] = rgba(style[key]);
  }
  if (style.font === "$interface") style.font = tokens.fontFamilies.join(", ");
  if (style.shadows) style.shadows = shadows(style.shadows);
  if (style.gradient) {
    const { angle, from, to } = style.gradient;
    style.gradient = { angle, from: rgba(from), to: rgba(to) };
  }
  if (style.fillOpacity) {
    style.fillRange = fillRange(style.fillOpacity);
    delete style.fillOpacity;
  }
  return style;
}

export function compileNativeSwitchAppearance({ layouts, themes }, recipes) {
  if (Object.keys(themes).length !== recipes.size || ![...recipes.keys()].every(id => themes[id])) {
    throw new Error("Native switch appearance must cover all built-in themes");
  }
  const output = {};
  for (const [id, recipe] of recipes) {
    const { layout, disabledOpacity, common } = themes[id];
    const geometry = layouts[layout];
    if (!geometry || !Number.isFinite(disabledOpacity) || disabledOpacity < 0 || disabledOpacity > 1) {
      throw new Error(`Invalid Native switch layout or disabled opacity for ${id}`);
    }
    const { width, height, thumb, labels } = geometry;
    if (![width, height, thumb.width, thumb.height, thumb.top, thumb.left, thumb.leftOn].every(Number.isFinite) ||
        width <= 0 || height <= 0 || thumb.width < 0 || thumb.height < 0) {
      throw new Error(`Invalid Native switch dimensions for ${id}`);
    }
    output[id] = {};
    for (const mode of ["light", "dark"]) {
      const tokens = recipe.modes[mode].tokens;
      const modePaint = themes[id][mode];
      const widgets = {
        settingsSwitch: { width, height },
        settingsSwitchDisabled: { opacity: disabledOpacity },
      };
      for (const state of states) {
        const key = "settingsSwitch" + state;
        const paint = { ...common[state], ...modePaint[state] };
        if (state.startsWith("Track")) {
          widgets[key] = compilePaint(paint, tokens);
        } else if (state.startsWith("Thumb")) {
          widgets[key] = {
            ...compilePaint(paint, tokens),
            width: thumb.width, height: thumb.height, top: thumb.top,
            left: state === "ThumbOn" ? thumb.leftOn : thumb.left,
          };
        } else {
          const label = labels?.[state];
          widgets[key] = label ? { ...compilePaint(paint, tokens), ...label } : {};
        }
      }
      output[id][mode] = widgets;
    }
  }
  return output;
}
