// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only
import { createHash } from "node:crypto";
import { readFileSync, writeFileSync } from "node:fs";
import { pathToFileURL } from "node:url";
import postcss from "postcss";
import { compileTheme } from "./compile-theme.mjs";

const maxBytes = 256 * 1024;
const legacyThemes = new Set(["retro", "mica", "acrylic", "liquid-glass", "macos", "scifi"]);
const colors = {
  "--dc-surface-window": "background",
  "--dc-surface-input": "surface",
  "--dc-surface-raised": "popup",
  "--dc-surface-panel": "cardFill",
  "--dc-text-primary": "text",
  "--dc-text-secondary": "muted",
  "--dc-text-on-accent": "onAccent",
  "--dc-border": "border",
  "--dc-accent": "accent",
  "--dc-accent-soft": "selected",
  "--dc-success": "success",
  "--dc-warning": "warning",
  "--dc-danger": "danger",
};
const radius = "--dc-radius";
const legacyKeys = new Set(["format", "version", "id", "name", "author", "description", "base", "css"]);

function validLegacyText(value, limit, required = false) {
  if (value == null) return !required;
  if (typeof value !== "string") return false;
  const text = value.trim();
  return (!required || text.length > 0) && [...text].length <= limit
    && !/[\u0000-\u001f\u007f-\u009f\ud800-\udfff]/u.test(text);
}

function readLegacy(source) {
  if (Buffer.byteLength(source) > maxBytes) throw new Error("Legacy theme file exceeds 256 KiB");
  const result = JSON.parse(source.replace(/^\uFEFF/, ""));
  if (!result || typeof result !== "object" || result.format !== "dezirclip-theme" || result.version !== 1
    || Object.keys(result).some(key => !legacyKeys.has(key))
    || !legacyThemes.has(result.base) || typeof result.css !== "string" || !result.css.trim()
    || typeof result.id !== "string" || result.id.trim() !== result.id
    || !/^[a-z0-9]+(?:-[a-z0-9]+)*$/.test(result.id) || result.id.length > 48
    || !validLegacyText(result.name, 80, true) || !validLegacyText(result.author, 80)
    || !validLegacyText(result.description, 240)) {
    throw new Error("Expected a DezirClip CSS theme export, version 1");
  }
  return result;
}

function portableSelector(selector) {
  const match = /^(?::root|html|body)?(?:\.(?:theme-custom|light-mode|dark-mode)){1,2}$/.exec(selector);
  if (!match) return undefined;
  const parts = selector.split(".");
  const [, ...classes] = parts;
  if (!classes.includes("theme-custom") || new Set(classes).size !== classes.length) return undefined;
  return {
    mode: classes.find(value => value.endsWith("-mode"))?.slice(0, -5),
    targets: parts[0] === "" ? ["root", "body"] : [parts[0] === "body" ? "body" : "root"],
    specificity: classes.length * 10 + (parts[0] === ":root" ? 10 : Number(parts[0] !== "")),
  };
}

function append(issueList, kind, node, message, extra = {}) {
  const loc = node?.source?.start;
  issueList.push({ kind, message, ...(loc ? { line: loc.line, column: loc.column } : {}), ...extra });
}

function collect(ast, issues) {
  const rules = [];
  for (const rule of ast.nodes) {
    if (rule.type === "comment") continue;
    if (rule.type !== "rule") {
      append(issues, "at-rule", rule, "Conditional and global CSS stays in the legacy theme.", { name: rule.name });
      continue;
    }
    const selectors = rule.selectors.flatMap(value => {
      const selector = value.trim();
      const shape = portableSelector(selector);
      if (!shape) append(issues, "selector", rule, "Selector is outside the portable theme palette.", { selector });
      return shape ? [shape] : [];
    });
    if (!selectors.length) continue;
    for (const node of rule.nodes) {
      if (node.type === "comment") continue;
      if (node.type !== "decl" || !/^--[A-Za-z0-9_-]+$/.test(node.prop)) {
        append(issues, "declaration", node, "Only mapped palette custom properties are converted.", { property: node.prop });
        continue;
      }
      rules.push({ node, selectors });
    }
  }
  return rules;
}

function winningDeclarations(rules, mode, target) {
  const result = new Map();
  for (const { node, selectors } of rules) {
    for (const selector of selectors) {
      if ((selector.mode && selector.mode !== mode) || !selector.targets.includes(target)) continue;
      const prior = result.get(node.prop);
      const rank = Number(node.important === true) * 100 + selector.specificity;
      if (!prior || rank >= prior.rank) result.set(node.prop, { node, rank });
    }
  }
  return result;
}

function resolveExpression(value, resolve, depth = 0) {
  if (depth >= 32) throw new Error("Custom property expansion exceeds 32 references.");
  const source = value.trim();
  const variable = /^var\(\s*(--[A-Za-z0-9_-]+)\s*(?:,\s*([\s\S]+))?\)$/.exec(source);
  if (!variable) return source;
  const answer = resolve(variable[1]);
  if (answer !== undefined) return answer;
  if (variable[2]) return resolveExpression(variable[2], resolve, depth + 1);
  throw new Error(`Unresolved custom property ${variable[1]}.`);
}

function declarationsResolver(rules, parent, consumed) {
  function resolve(name, chain = []) {
    const definition = rules.get(name);
    if (!definition) return parent(name);
    if (chain.length >= 32 || chain.includes(name)) throw new Error(`Cyclic or excessively deep reference to ${name}.`);
    const value = resolveExpression(definition.node.value, next => resolve(next, [...chain, name]));
    consumed.add(definition.node);
    return value;
  }
  return resolve;
}

function cssColor(value) {
  const hash = /^#([\da-f]{3}|[\da-f]{4}|[\da-f]{6}|[\da-f]{8})$/i.exec(value);
  if (hash) {
    const digits = hash[1].toLowerCase();
    if (digits.length >= 6) return "#" + digits;
    return "#" + [...digits].map(digit => digit.repeat(2)).join("");
  }
  const rgb = /^rgba?\(\s*(\d+)\s*,\s*(\d+)\s*,\s*(\d+)(?:\s*,\s*(\d*\.?\d+))?\s*\)$/i.exec(value)
    ?? /^rgba?\(\s*(\d+)\s+(\d+)\s+(\d+)(?:\s*\/\s*(\d*\.?\d+))?\s*\)$/i.exec(value);
  if (rgb) {
    const channels = rgb.slice(1, 4).map(Number);
    const alpha = rgb[4] === undefined ? 1 : Number(rgb[4]);
    if (channels.every(channel => channel <= 255) && alpha <= 1) {
      if (alpha !== 1) channels.push(Math.round(alpha * 255));
      return "#" + channels.map(channel => channel.toString(16).padStart(2, "0")).join("");
    }
  }
  throw new Error("Use a hex color or integer RGB channels with a unit alpha.");
}

function cssRadius(value) {
  if (value === "0") return { value: 0, unit: "dip" };
  const pixels = /^(\d+(?:\.\d+)?)px$/.exec(value);
  if (!pixels || Number(pixels[1]) > 32) throw new Error("Only a single radius between 0 and 32 px is portable.");
  return { value: Number(pixels[1]), unit: "dip" };
}

function legacyBaseValue(property, base) {
  if (property === radius) return base.tokens.radius + "px";
  const color = colors[property];
  if (color === "cardFill") return base.colors[base.recipes.card?.default?.fill ?? "surface"];
  return Object.hasOwn(colors, property) ? base.colors[color] : undefined;
}

function unusedColorRole(base, preferred) {
  let role = preferred;
  for (let suffix = 2; Object.values(base.modes).some(mode => Object.hasOwn(mode.colors, role)); suffix++) {
    role = preferred + suffix;
  }
  return role;
}

function applyCardFill(candidate, compiled, converted) {
  const modes = Object.entries(converted);
  const paintedModes = modes.filter(([, patch]) => patch.colors.cardFill !== undefined);
  if (!paintedModes.length) return;

  candidate.recipes.card ??= {};
  const paint = candidate.recipes.card.default ??= {};
  if (paint.gradient && paintedModes.length < modes.length) {
    // The shared recipe still draws the base gradient in the untouched mode.
    const gradient = paint.gradient;
    const from = unusedColorRole(compiled, "cardFillFrom");
    const to = unusedColorRole(compiled, "cardFillTo");
    for (const [mode, patch] of modes) {
      const baseColors = compiled.modes[mode].colors;
      patch.colors[from] = patch.colors.cardFill ?? baseColors[gradient.from];
      patch.colors[to] = patch.colors.cardFill ?? baseColors[gradient.to];
      delete patch.colors.cardFill;
    }
    paint.gradient = { ...gradient, from, to };
    return;
  }

  const fillRole = unusedColorRole(compiled, "cardFill");
  for (const [mode, patch] of modes) {
    const fill = patch.colors.cardFill ?? legacyBaseValue("--dc-surface-panel", compiled.modes[mode]);
    delete patch.colors.cardFill;
    patch.colors[fillRole] = fill;
  }
  delete paint.gradient;
  paint.fill = fillRole;
}

export function reviewLegacyTheme(source, base) {
  const legacy = readLegacy(source);
  const compiled = compileTheme(base);
  if (legacy.base !== base.id) throw new Error("The authored base ID does not match the legacy theme's base");
  const digest = createHash("sha256").update(source).digest("hex");
  const report = {
    format: "deziro-legacy-theme-review",
    schemaVersion: 1,
    legacy: { id: legacy.id, base: legacy.base, name: legacy.name, sourceSha256: digest },
    base: { id: base.id, revision: base.revision, license: base.license },
    diagnostics: [],
    recipe: null,
  };
  let ast;
  try {
    ast = postcss.parse(legacy.css);
  } catch (error) {
    append(report.diagnostics, "syntax", undefined, error.reason ?? error.message, { line: error.line, column: error.column });
    return { ...report, status: "blocked" };
  }
  const rules = collect(ast, report.diagnostics);
  const candidate = structuredClone(base);
  Object.assign(candidate, {
    id: legacy.id, revision: `legacy-${digest.slice(0, 16)}`,
    name: legacy.name.trim(), author: legacy.author?.trim() || "Unspecified legacy author",
    license: "NOASSERTION",
  });
  const consumed = new Set();
  let changed = false;
  const converted = {};
  for (const mode of ["light", "dark"]) {
    const palette = compiled.modes[mode];
    const root = winningDeclarations(rules, mode, "root");
    const body = winningDeclarations(rules, mode, "body");
    const inherited = declarationsResolver(root, property => legacyBaseValue(property, palette), consumed);
    const resolve = declarationsResolver(body, inherited, consumed);
    const patch = { colors: {}, lengths: {} };
    converted[mode] = patch;
    for (const property of [...Object.keys(colors), radius]) {
      const declaration = body.get(property) ?? root.get(property);
      if (!declaration) continue;
      try {
        if (property === radius) patch.lengths.radius = cssRadius(resolve(property));
        else patch.colors[colors[property]] = cssColor(resolve(property));
        changed = true;
      } catch (error) {
        append(report.diagnostics, "value", declaration.node, error.message, { property, mode });
      }
    }
  }
  for (const { node } of rules) {
    if (!Object.hasOwn(colors, node.prop) && node.prop !== radius && !consumed.has(node)) {
      append(report.diagnostics, "custom-property", node, "Custom property is outside the portable palette.", { property: node.prop });
    }
  }
  if (changed) {
    applyCardFill(candidate, compiled, converted);
    for (const mode of ["light", "dark"]) {
      const patch = converted[mode];
      const palette = compiled.modes[mode];
      if (patch.colors.surface?.length === 9) patch.colors.popupFallback = palette.tokens.popupFallback;
      candidate.modes[mode].colors = { ...candidate.modes[mode].colors, ...patch.colors };
      candidate.modes[mode].lengths = { ...candidate.modes[mode].lengths, ...patch.lengths };
    }
    try {
      compileTheme(candidate);
      report.recipe = candidate;
    } catch (error) {
      append(report.diagnostics, "recipe", undefined, error.message);
    }
  }
  return { ...report, status: !report.recipe ? "blocked" : report.diagnostics.length ? "partial" : "convertible" };
}

if (process.argv[1] && import.meta.url === pathToFileURL(process.argv[1]).href) {
  const [legacy, base, output, ...extra] = process.argv.slice(2);
  if (!legacy || !base || !output || extra.length) {
    throw new Error("Usage: node scripts/review-legacy-theme.mjs LEGACY.json BASE-AUTHOR.json NEW-REVIEW.json");
  }
  const text = new TextDecoder("utf-8", { fatal: true, ignoreBOM: true }).decode(readFileSync(legacy));
  const report = reviewLegacyTheme(text, JSON.parse(readFileSync(base, "utf8")));
  writeFileSync(output, JSON.stringify(report, null, 2) + "\n", { flag: "wx" });
}
