// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

const colors = {
  Background: "background",
  Panel: "surface",
  Text: "text",
  Muted: "muted",
  Accent: "accent",
  Selected: "selected",
  Border: "border",
};
const geometry = ["Radius", "FontSize", "Padding", "Gap", "RowHeight", "SearchHeight", "TransitionMs", "RegularWeight", "EmphasisWeight"];
const overrides = new Set([...Object.keys(colors), ...geometry, "FontFamilies", "SurfaceTint", "SystemBackdropTintPower"]);
const opaqueColor = /^#[\da-f]{6}$/i;

export function compileNativePalette({ defaults, themes }, recipes) {
  if (Object.keys(themes).length !== recipes.size || ![...recipes.keys()].every(id => themes[id])) {
    throw new Error("Native palette must cover all built-in themes");
  }
  const output = {};
  for (const [id, theme] of Object.entries(themes)) {
    output[id] = {};
    for (const mode of ["light", "dark"]) {
      const source = theme[mode];
      if (!source || Object.keys(source).some(name => !overrides.has(name))) {
        throw new Error(`Invalid Native palette fields for ${id}/${mode}`);
      }
      const values = { ...defaults, ...source };
      const tokens = recipes.get(id).modes[mode].tokens;
      const palette = Object.fromEntries(Object.entries(colors).map(([field, token]) => [field, values[field] ?? tokens[token]]));
      if (Object.values(palette).some(color => !opaqueColor.test(color))) {
        throw new Error(`Invalid Native palette colors for ${id}/${mode}`);
      }
      for (const key of geometry) {
        if (!Number.isInteger(values[key]) || values[key] < 0) {
          throw new Error(`Invalid Native palette size ${key} for ${id}/${mode}`);
        }
        palette[key] = values[key];
        if (key === "FontSize") {
          palette.FontFamilies = values.FontFamilies ?? tokens.fontFamilies.slice(0, 1);
          if (!Array.isArray(palette.FontFamilies) || !palette.FontFamilies.length ||
              palette.FontFamilies.some(font => typeof font !== "string" || !font.trim())) {
            throw new Error(`Invalid Native palette fonts for ${id}/${mode}`);
          }
        }
      }
      if (values.SurfaceTint !== undefined) {
        if (!opaqueColor.test(values.SurfaceTint)) {
          throw new Error(`Invalid Native surface tint for ${id}/${mode}`);
        }
        palette.SurfaceTint = values.SurfaceTint;
      }
      if (values.SystemBackdropTintPower !== undefined) {
        if (!Number.isFinite(values.SystemBackdropTintPower) || values.SystemBackdropTintPower <= 0) {
          throw new Error(`Invalid Native system backdrop power for ${id}/${mode}`);
        }
        palette.SystemBackdropTintPower = values.SystemBackdropTintPower;
      }
      output[id][mode] = palette;
    }
  }
  return output;
}
