import { cp, copyFile, readFile, writeFile } from "node:fs/promises";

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
const capabilityStyle = await readFile(new URL("../src/styles/capability-status.css", import.meta.url), "utf8");
const legacyWaylandStyle = capabilityStyle
  .replaceAll("[data-deziro-capability-report]", ".wayland-capabilities")
  .replaceAll("[data-deziro-capability-boundary]", ".native-feature-boundary")
  .replaceAll("[data-deziro-capability-reason]", ".native-feature-reason")
  .replaceAll("var(--text-secondary, var(--deziro-border))", "var(--text-secondary)")
  .replaceAll("var(--text-primary, var(--deziro-text))", "var(--text-primary)")
  .replaceAll("var(--text-secondary, var(--deziro-muted))", "var(--text-secondary)");
await writeFile(new URL("../dist/styles/components/wayland.css", import.meta.url), legacyWaylandStyle);
await cp(new URL("../src/recipes", import.meta.url), new URL("../dist/recipes", import.meta.url), { recursive: true });
await copyFile(new URL("../src/base.css", import.meta.url), new URL("../dist/base.css", import.meta.url));
