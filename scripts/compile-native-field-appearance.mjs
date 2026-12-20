// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

import { fillRange, rgba, shadows } from "./native-appearance.mjs";

function compileStyle(source) {
  const { fill, border, text, shadows: layers, fillOpacity, ...layout } = source;
  return {
    ...layout,
    fill: rgba(fill),
    border: rgba(border),
    text: rgba(text),
    ...(layers ? { shadows: shadows(layers) } : {}),
    ...(fillOpacity ? { fillRange: fillRange(fillOpacity) } : {}),
  };
}

function variant(field, override) {
  const style = { ...field, ...override };
  for (const key of Object.keys(style)) {
    if (style[key] === null) delete style[key];
  }
  return style;
}

export function compileNativeFieldAppearance({ common, textLayout, numberLayout, themes }, recipes, palette) {
  if (Object.keys(themes).length !== recipes.size || ![...recipes.keys()].every(id => themes[id])) {
    throw new Error("Native field appearance must cover all built-in themes");
  }
  const output = {};
  for (const [id, recipe] of recipes) {
    output[id] = {};
    for (const mode of ["light", "dark"]) {
      const appearance = themes[id][mode];
      if (!appearance) throw new Error(`Missing Native field appearance for ${id}/${mode}`);
      const font = recipe.modes[mode].tokens.fontFamilies.join(", ");
      const text = variant({ ...common, font, ...textLayout }, appearance.text);
      const number = variant({ ...text, ...numberLayout }, appearance.number);
      output[id][mode] = {
        transitionMs: palette[id][mode].TransitionMs,
        textField: compileStyle(text),
        textFieldFocus: compileStyle(variant(text, appearance.textFocus)),
        numberField: compileStyle(number),
        numberFieldFocus: compileStyle(variant(number, appearance.numberFocus)),
      };
    }
  }
  return output;
}
