// SPDX-License-Identifier: MIT
const variants = ["header", "character", "tagSearch", "tagRailSearch", "tagPickerSearch"];
const modes = ["light", "dark"];

const nonnegative = value => Number.isFinite(value) && value >= 0;
const positive = value => nonnegative(value) && value > 0;

function rgba(hex) {
  if (typeof hex !== "string" || !/^#[\da-f]{6}(?:[\da-f]{2})?$/i.test(hex)) {
    throw new Error(`Invalid Native search color: ${hex}`);
  }
  return [1, 3, 5, 7].map(offset => offset === 7 && hex.length === 7 ? 255 : parseInt(hex.slice(offset, offset + 2), 16));
}

function opacityRange(stops) {
  if (!stops) return {};
  if (stops[0]?.percent !== 0 || stops.at(-1)?.percent !== 100 ||
      stops.some(({ percent }, index) => !Number.isInteger(percent) || index > 0 && stops[index - 1].percent >= percent)) {
    throw new Error("Native search opacity stops must increase from 0 to 100");
  }
  const colors = stops.map(({ percent, color }) => ({ percent, rgba: rgba(color) }));
  return { fillRange: { clear: colors[0].rgba, full: colors.at(-1).rgba, stops: colors } };
}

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
        ...(paint.shadows ? { shadows: paint.shadows.map(({ color, x, y, blur, spread, inset }) => ({
          color: rgba(color), values: [x, y, blur, spread], ...(inset ? { inset } : {}),
        })) } : {}),
        ...opacityRange(paint.fillOpacity),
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
