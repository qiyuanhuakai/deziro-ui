// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

import { fillRange, rgba, shadows } from "./native-appearance.mjs";

const variants = ["header", "character", "tagSearch", "tagRailSearch", "tagPickerSearch"];
const modes = ["light", "dark"];

const nonnegative = value => Number.isFinite(value) && value >= 0;
const positive = value => nonnegative(value) && value > 0;

// Compile a built-in companion into the widget style representation shared by
// Native presets and the imported CSS base. Portable themes use the existing
// public compiler and never consume this companion.
export function compileNativeSearchAppearance({ fontWeight, placeholder: fallbackPlaceholder, layouts, themes }, recipes) {
  if (!Number.isInteger(fontWeight) || fontWeight < 1 || fontWeight > 1000) {
    throw new Error("Native search font weight must be between 1 and 1000");
  }
  if (Object.keys(layouts).length !== variants.length || !variants.every(variant => layouts[variant]) ||
      Object.keys(themes).length !== recipes.size || ![...recipes.keys()].every(id => themes[id])) {
    throw new Error("Native search appearance must cover all search variants and built-in themes");
  }
  const output = {};
  for (const [id, recipe] of recipes) {
    const appearance = themes[id];
    const { radius, borderWidth, layout } = appearance;
    if (!nonnegative(radius) || !nonnegative(borderWidth)) {
      throw new Error(`Invalid Native search border geometry for ${id}`);
    }
    output[id] = {};
    for (const mode of modes) {
      const paint = appearance[mode];
      const tokens = recipe.modes[mode].tokens;
      const text = rgba(paint.text ?? tokens.text);
      const font = tokens.fontFamilies.join(", ");
      const input = {
        fill: rgba(paint.fill), text, border: rgba(paint.border), borderWidth, radius, font, weight: fontWeight, opacity: 1,
        ...(paint.shadows ? { shadows: shadows(paint.shadows) } : {}),
        ...(paint.fillOpacity ? { fillRange: fillRange(paint.fillOpacity) } : {}),
      };
      const hint = rgba(paint.placeholder ?? fallbackPlaceholder);
      const iconColor = paint.icon ? rgba(paint.icon) : text;
      const styles = {};
      for (const variant of variants) {
        const { height, padding, fontSize: size, icon } = { ...layouts[variant], ...layout?.[variant] };
        if (!positive(height) || !positive(size) || !positive(icon?.size) || !nonnegative(icon?.left) ||
            !Array.isArray(padding) || padding.length !== 4 || !padding.every(nonnegative)) {
          throw new Error(`Invalid Native search layout for ${id}/${variant}`);
        }
        styles[variant + "Input"] = { ...input, height, padding, size };
        styles[variant + "InputPlaceholder"] = { text: variant === "tagSearch" ? text : hint };
        styles[variant + "InputIcon"] = { text: iconColor, left: icon.left, width: icon.size, height: icon.size };
      }
      output[id][mode] = styles;
    }
  }
  return output;
}
