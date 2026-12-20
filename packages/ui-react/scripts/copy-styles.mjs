import { cp, readFile, rm, writeFile } from "node:fs/promises";

const controlPaint = await readFile(new URL("../src/styles/control-paint.css", import.meta.url), "utf8");
const fieldSelector = /^\.deziro-field-input(?=$|:|\[)/;
const fieldRules = [];
let offset = 0;
// This source contains flat, comma-separated control rules. Keep their order
// and project only the field selectors onto the standalone opt-in class.
for (const rule of controlPaint.matchAll(/([^{}]+)\{([^{}]*)\}/g)) {
  if (rule.index !== offset || rule[1].trimStart().startsWith("@")) {
    throw new Error("Expected flat control paint rules");
  }
  offset += rule[0].length;
  const selectors = rule[1].split(",").map(selector => selector.trim())
    .filter(selector => fieldSelector.test(selector))
    .map(selector => selector.replace(fieldSelector, ".deziro-field-paint"));
  if (selectors.length > 0) fieldRules.push(selectors.join(",\n") + " {" + rule[2] + "}");
}
if (!fieldRules.length || controlPaint.slice(offset).trim()) {
  throw new Error("Could not extract all control paint rules");
}

await cp(new URL("../src/styles", import.meta.url), new URL("../dist/styles", import.meta.url), { recursive: true });
await writeFile(new URL("../dist/styles/field.css", import.meta.url), fieldRules.join("\n\n") + "\n");
// Incremental builds may still have the notice from v0.8.0 and earlier.
await rm(new URL("../dist/recipes/LICENSE-MIT", import.meta.url), { force: true });
await cp(new URL("../src/recipes", import.meta.url), new URL("../dist/recipes", import.meta.url), { recursive: true });
