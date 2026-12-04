import { readFileSync, writeFileSync } from "node:fs";
import { join } from "node:path";
import { compileTheme } from "../../compile-theme.mjs";
import { reviewLegacyTheme } from "../../review-legacy-theme.mjs";

const read = name => readFileSync(new URL(name, import.meta.url), "utf8");

export function writeCompiledThemes(directory) {
  const plain = JSON.parse(read("plain.json"));
  const switchyard = JSON.parse(read("switchyard.json"));
  const flatWhite = JSON.parse(read("../../../design/theme-recipes/flatwhite.json"));
  const liquidGlass = JSON.parse(read("../../../design/theme-recipes/liquid-glass.json"));
  const source = read("legacy-rail-sample.json");
  // Use a fixture palette for the registered base ID. The six real bases
  // need their own authored migration and independent comparisons.
  const migrated = reviewLegacyTheme(source, { ...plain, id: "mica" });
  if (migrated.status !== "partial" || !migrated.recipe) {
    throw Error("The known legacy export must produce a partial migration with diagnostic records");
  }
  for (const theme of [plain, switchyard, flatWhite, liquidGlass, migrated.recipe]) {
    writeFileSync(join(directory, theme.id + ".json"), JSON.stringify(compileTheme(theme)));
  }
}
