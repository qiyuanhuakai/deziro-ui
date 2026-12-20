// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

import { fillRange, rgba, shadows } from "./native-appearance.mjs";

const parts = {
  rest: ["historyCard", "standard"],
  selected: ["historyCardSelected", "standard", "rest"],
  hover: ["historyCardHover", "standard", "rest"],
  pressed: ["historyCardPressed", "standard", "hover"],
  compact: ["historyCardCompact", "compact", "rest"],
  compactHover: ["historyCardCompactHover", "compact", "hover", "hover"],
  compactPressed: ["historyCardCompactPressed", "compact", "pressed", "pressed"],
};

function compilePaint({ fill, border, outline, gradient, shadows: layers, fillOpacity }) {
  return {
    fill: rgba(fill),
    border: rgba(border),
    opacity: 1,
    ...(outline ? { outline: { width: outline.width, color: rgba(outline.color) } } : {}),
    ...(gradient ? { gradient: { angle: gradient.angle, from: rgba(gradient.from), to: rgba(gradient.to) } } : {}),
    ...(layers ? { shadows: shadows(layers) } : {}),
    ...(fillOpacity ? { fillRange: fillRange(fillOpacity) } : {}),
  };
}

export function compileNativeCardAppearance({ layout, themes }, recipes) {
  if (Object.keys(themes).length !== recipes.size || ![...recipes.keys()].every(id => themes[id])) {
    throw new Error("Native card appearance must cover all built-in themes");
  }
  const output = {};
  for (const id of recipes.keys()) {
    const appearance = themes[id];
    output[id] = {};
    for (const mode of ["light", "dark"]) {
      const paint = appearance[mode];
      if (!paint || Object.keys(paint).some(part => !Object.hasOwn(parts, part))) {
        throw new Error(`Invalid Native card parts for ${id}/${mode}`);
      }
      const resolved = {};
      const styles = {};
      for (const [part, [key, size, parent, motion = part]] of Object.entries(parts)) {
        const base = parent === undefined ? undefined : resolved[parent];
        resolved[part] = { ...base, ...appearance.paint?.[part], ...paint[part] };
        const offset = appearance.motion?.[motion];
        styles[key] = {
          ...layout[size],
          ...appearance.layout?.[size],
          ...(offset?.[0] ? { translateX: offset[0] } : {}),
          ...(offset?.[1] ? { translateY: offset[1] } : {}),
          ...compilePaint(resolved[part]),
        };
      }
      output[id][mode] = styles;
    }
  }
  return output;
}
