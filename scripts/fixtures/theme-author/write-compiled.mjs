import { readFileSync, writeFileSync } from "node:fs";
import { join } from "node:path";
import { compileTheme } from "../../compile-theme.mjs";
import { reviewLegacyTheme } from "../../review-legacy-theme.mjs";

const read = name => readFileSync(new URL(name, import.meta.url), "utf8");

export function writeCompiledThemes(directory) {
  const plain = JSON.parse(read("plain.json"));
  const switchyard = JSON.parse(read("switchyard.json"));
  const source = read("legacy-rail-sample.json");
  // Use a fixture palette for the registered base ID. The six real bases
  // need their own authored migration and independent comparisons.
  const migrated = reviewLegacyTheme(source, { ...plain, id: "mica" });
  if (migrated.status !== "partial" || !migrated.recipe) {
    throw Error("The known legacy export must produce a partial migration with diagnostic records");
  }
  // Keep the global palette unchanged. Only the component roles differ, so a
  // composite that just copies surface/accent or an outer preset must fail.
  const station = structuredClone(switchyard);
  station.id = "station";
  Object.assign(station.tokens.colors, {
    paper: "#fff3b6", sky: "#94e4fa", heading: "#52153b", frost: "#eefff580",
    solid: "#fbebcf", apply: "#f6cf53", applyHover: "#f2b970", applyDown: "#efa379",
    applyInk: "#132642", disabledInk: "#352659", dim: "#bab9da",
  });
  Object.assign(station.tokens.lengths, {
    arc: { value: 18, unit: "dip" }, frostBlur: { value: 10, unit: "dip" },
    controlHeight: { value: 38, unit: "dip" },
  });
  station.tokens.typography = { label: { weight: 600, lineHeight: 1.25 } };
  station.recipes.field = {
    ...station.recipes.field,
    default: { fill: "paper", text: "heading", border: "rail", radius: "arc", typography: "label",
      shadow: { x: 0, y: 2, blur: 4, color: "rail" } },
    hover: { border: "focus" }, pressed: { fill: "sky" },
  };
  station.recipes.menu.default = {
    fill: "frost", opaqueFill: "solid", radius: "arc", border: "rail", backdropBlur: "frostBlur",
  };
  station.recipes.menuItem.default = { text: "heading", typography: "label" };
  station.recipes.card.default = {
    gradient: { from: "paper", to: "sky", angle: 90 },
    border: "rail", radius: "arc", text: "heading",
  };
  station.recipes.dialog.default = {
    fill: "frost", opaqueFill: "solid", text: "heading", border: "rail", radius: "arc",
    backdropBlur: "frostBlur", backdropSaturation: 1.2,
  };
  station.recipes.primaryButton = {
    default: { fill: "apply", text: "applyInk", radius: "arc", border: "rail" },
    hover: { fill: "applyHover", text: "heading" },
    pressed: { fill: "applyDown", text: "applyInk" },
    disabled: { fill: "dim", text: "disabledInk" },
  };
  for (const theme of [plain, switchyard, station, migrated.recipe]) {
    writeFileSync(join(directory, theme.id + ".json"), JSON.stringify(compileTheme(theme)));
  }
}
