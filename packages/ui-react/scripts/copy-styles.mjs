import postcss from "postcss";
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

// Only opt-in documents with existing desktop widgets need the original
// interaction states. Never import shell, global layout or another panel.
const controls = /^(?:select)?\.(?:btn-icon|search-input|search-bar__input|setting-input|setting-btn|tag-chip|confirm-dialog(?:-[\w-]+)?|modal-overlay|modal-content|segmented-control|segment-btn)(?=$|[:.\s>])/;
const palette = /^(?::root|body)(?:\.(?:light|dark)-mode)?$/;

function desktopWidgetPaint(id, source) {
  const mark = ".theme-" + id;
  const scope = ':where(html[data-deziro-desktop-widgets="' + id + '"])';
  const output = postcss.root();
  for (const rule of postcss.parse(source).nodes) {
    if (rule.type !== "rule") continue;
    const tokens = [], widgets = [];
    for (const selector of rule.selectors) {
      const [context, tail] = selector.split(mark);
      if (tail === undefined) continue;
      if (!tail && palette.test(context)) {
        tokens.push((context.startsWith("body") ? scope + " > " : scope) + selector);
      } else if (tail.startsWith(" ") && controls.test(tail.trimStart())) {
        widgets.push(scope + " " + selector);
      }
    }
    if (tokens.length) {
      const values = rule.nodes.filter(n => n.type === "decl" &&
        n.prop.startsWith("--") && !/^--(?:font-|dc-|system-backdrop-|radius-window$)/.test(n.prop));
      if (values.length) output.append(postcss.rule({ selectors: tokens }).append(values.map(n => n.clone())));
    }
    if (widgets.length) {
      const widget = rule.clone();
      widget.selectors = widgets;
      output.append(widget);
    }
  }
  return output.toString().trim();
}

const widgetSheets = ["/* SPDX-License-Identifier: GPL-3.0-only */"];
for (const id of ["retro", "macos", "liquid-glass", "scifi", "mica", "acrylic"]) {
  const source = await readFile(new URL(`../src/styles/themes/${id}.css`, import.meta.url), "utf8");
  const paint = desktopWidgetPaint(id, source);
  if (!paint) throw new Error(`Missing desktop widget styles for ${id}`);
  widgetSheets.push(paint);
}
await writeFile(new URL("../dist/styles/desktop-widgets.css", import.meta.url), widgetSheets.join("\n\n") + "\n");
