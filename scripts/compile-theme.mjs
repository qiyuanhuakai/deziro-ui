// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only
import { readFileSync, renameSync, rmSync, writeFileSync } from "node:fs";
import { randomUUID } from "node:crypto";
import { pathToFileURL } from "node:url";
import Ajv from "ajv";

const schema = JSON.parse(readFileSync(new URL("../design/theme-author.schema.json", import.meta.url), "utf8"));
const validate = new Ajv({ strict: true, allErrors: true, ownProperties: true }).compile(schema);
const coreColors = ["background", "surface", "popup", "text", "muted", "accent", "onAccent",
  "border", "focus", "selected", "success", "warning", "danger"];
const coreLengths = ["radius", "blur", "borderWidth"];
const layoutRanges = { controlHeight: [24, 64], controlPadding: [0, 32], fontSize: [8, 32], tabHeight: [24, 64], tabBorderWidth: [0, 8] };
const paintParts = ["fill", "text", "border"];
const states = ["default", "selected", "hover", "pressed", "invalid", "disabled"];
const components = ["button", "primaryButton", "tab", "field", "dialog", "menu", "menuItem", "card", "window"];
const partStates = ["default", "selected", "hover", "pressed", "focus", "invalid", "disabled"];
const materialComponents = new Set(["dialog", "menu", "window"]);
const textComponents = new Set(["button", "primaryButton", "tab", "field", "dialog", "menuItem"]);
const gradientComponents = new Set(["button", "primaryButton", "tab", "menuItem", "card", "window"]);

function resolveTokens(entries, required, mode, type, readValue) {
  const tokens = new Map(Object.entries(entries));
  const resolved = new Map();
  function visit(name, ancestors = []) {
    if (resolved.has(name)) return resolved.get(name);
    if (!tokens.has(name)) throw new Error(`${mode} has no ${type} token "${name}"`);
    if (ancestors.includes(name)) {
      throw new Error(`${mode} ${type} token cycle: ${[...ancestors, name].join(" -> ")}`);
    }
    const token = tokens.get(name);
    const value = token.ref === undefined ? readValue(token) : visit(token.ref, [...ancestors, name]);
    resolved.set(name, value);
    return value;
  }
  for (const name of [...required, ...tokens.keys()]) visit(name);
  return Object.fromEntries([...resolved.keys()].sort().map(name => [name, resolved.get(name)]));
}

export function compileTheme(source) {
  if (!validate(source)) {
    throw new Error(validate.errors.map(error => `${error.instancePath || "/"} ${error.message}`).join("\n"));
  }
  const { id, revision, name, author, license, tokens, modes, recipes } = source;
  const compiled = { format: "deziro-compiled-theme", schemaVersion: 1, id, revision, name, author, license, modes: {} };
  const parts = Object.keys(recipes).filter(name => name.includes(".")).sort();
  if (parts.length > 64) throw new Error("A theme supports at most 64 namespaced parts");
  for (const mode of ["light", "dark"]) {
    const overrides = modes[mode];
    const typography = { ...tokens.typography, ...overrides.typography };
    const colors = resolveTokens({ ...tokens.colors, ...overrides.colors }, coreColors, mode, "color", color => color.toLowerCase());
    const popupFallback = colors.popupFallback ?? colors.surface;
    if (popupFallback.length === 9 && !popupFallback.endsWith("ff")) {
      throw new Error(`${mode} popupFallback must be opaque when the surface is transparent`);
    }
    colors.popupFallback = popupFallback;
    const lengths = resolveTokens({ ...tokens.lengths, ...overrides.lengths }, coreLengths, mode, "length", length => length.value);
    const layout = Object.entries(layoutRanges).flatMap(([role, [minimum, maximum]]) => {
      if (!Object.hasOwn(lengths, role)) return [];
      const value = lengths[role];
      if (value < minimum || value > maximum) {
        throw new Error(`${mode} ${role} must be between ${minimum} and ${maximum} dip`);
      }
      return [[role, value]];
    });
    const resolvedRecipes = {};
    for (const component of [...components, ...parts]) {
      if (!Object.hasOwn(recipes, component)) continue;
      const recipe = {};
      for (const state of component.includes(".") ? partStates : states) {
        if (!Object.hasOwn(recipes[component], state)) continue;
        const authored = recipes[component][state];
        const paint = {};
        for (const part of paintParts) {
          const role = authored[part];
          if (role === undefined) continue;
          if (!Object.hasOwn(colors, role)) throw new Error(`${mode} ${component}.${state}.${part} uses unknown color "${role}"`);
          paint[part] = role;
        }
        if (authored.size !== undefined) {
          const size = lengths[authored.size];
          if (!Object.hasOwn(lengths, authored.size) || size < 8 || size > 64) {
            throw new Error(`${mode} ${component}.size must reference a length between 8 and 64 dip`);
          }
          paint.size = size;
        }
        if (authored.gradient !== undefined) {
          const { from, to, angle } = authored.gradient;
          if (!gradientComponents.has(component)) throw new Error(`${mode} ${component}.${state} does not support gradients`);
          if (paint.fill !== undefined) throw new Error(`${mode} ${component}.${state} cannot combine gradient and solid fill`);
          for (const role of [from, to]) {
            if (!Object.hasOwn(colors, role)) throw new Error(`${mode} ${component}.${state}.gradient uses unknown color "${role}"`);
          }
          paint.gradient = { from, to, angle };
        }
        const radius = authored.radius;
        if (radius !== undefined) {
          if (!Object.hasOwn(lengths, radius)) throw new Error(`${mode} ${component} uses unknown radius "${radius}"`);
          paint.radius = lengths[radius];
        }
        if (authored.shadow !== undefined) {
          const { x, y, blur, color } = authored.shadow;
          if (component === "menuItem") throw new Error(`${mode} menuItem does not support shadows`);
          if (!Object.hasOwn(colors, color)) throw new Error(`${mode} ${component}.${state}.shadow uses unknown color "${color}"`);
          paint.shadow = { x, y, blur, color };
        }
        if (authored.backdropBlur !== undefined) {
          if (!materialComponents.has(component)) {
            throw new Error(`${mode} ${component} does not support backdrop blur`);
          }
          if (!Object.hasOwn(lengths, authored.backdropBlur)) {
            throw new Error(`${mode} ${component} uses unknown backdrop blur "${authored.backdropBlur}"`);
          }
          paint.backdropBlur = lengths[authored.backdropBlur];
        }
        if (authored.opaqueFill !== undefined) {
          if (!materialComponents.has(component)) throw new Error(`${mode} ${component} does not support opaqueFill`);
          const value = Object.hasOwn(colors, authored.opaqueFill) && colors[authored.opaqueFill];
          if (!value || (value.length === 9 && !value.endsWith("ff"))) {
            throw new Error(`${mode} ${component}.${state}.opaqueFill must reference an opaque color`);
          }
          paint.opaqueFill = authored.opaqueFill;
        }
        if (authored.backdropSaturation !== undefined) {
          if (!materialComponents.has(component)) throw new Error(`${mode} ${component} does not support backdrop saturation`);
          paint.backdropSaturation = authored.backdropSaturation;
        }
        if (authored.typography !== undefined) {
          if (!textComponents.has(component)) throw new Error(`${mode} ${component} does not have a library-owned text role`);
          if (!Object.hasOwn(typography, authored.typography)) {
            throw new Error(`${mode} ${component}.${state} uses unknown typography role ${JSON.stringify(authored.typography)}`);
          }
          paint.typography = typography[authored.typography];
        }
        recipe[state] = paint;
      }
      resolvedRecipes[component] = recipe;
    }
    const resolvedTokens = Object.fromEntries([
      ...coreColors.map(role => [role, colors[role]]),
      ...coreLengths.map(role => [role, lengths[role]]),
      ...layout,
      ["popupFallback", popupFallback],
    ]);
    const letterSpacing = overrides.letterSpacing ?? tokens.letterSpacing;
    if (letterSpacing !== undefined) resolvedTokens.letterSpacing = letterSpacing;
    const blurStrength = overrides.blurStrength ?? tokens.blurStrength;
    if (blurStrength !== undefined) resolvedTokens.blurStrength = blurStrength;
    const saturation = overrides.backdropSaturation ?? tokens.backdropSaturation;
    if (saturation !== undefined) resolvedTokens.backdropSaturation = saturation;
    for (const role of ["fontFamilies", "monospaceFontFamilies"]) {
      const families = overrides[role] ?? tokens[role];
      if (families === undefined) continue;
      if (families.some(family => family !== family.trim())) {
        throw new Error(`${mode} ${role} must contain trimmed names`);
      }
      resolvedTokens[role] = [...families];
    }
    const tabOpacity = overrides.tabSurfaceOpacityReference ?? tokens.tabSurfaceOpacityReference;
    if (tabOpacity !== undefined) {
      if (!resolvedRecipes.tab?.default?.fill) throw new Error(`${mode} tab opacity requires a solid default tab fill`);
      resolvedTokens.tabSurfaceOpacityReference = tabOpacity;
    }
    compiled.modes[mode] = { id, mode, tokens: resolvedTokens, colors, recipes: resolvedRecipes };
  }
  return compiled;
}

if (process.argv[1] && import.meta.url === pathToFileURL(process.argv[1]).href) {
  const [source, output, check, ...extra] = process.argv.slice(2);
  if (!source || !output || extra.length || (check && check !== "--check")) {
    throw new Error("Usage: node scripts/compile-theme.mjs AUTHOR.json OUTPUT.json [--check]");
  }
  const serialized = JSON.stringify(compileTheme(JSON.parse(readFileSync(source, "utf8"))), null, 2) + "\n";
  if (check) {
    if (readFileSync(output, "utf8") !== serialized) throw new Error(`Compiled theme has drifted: ${output}`);
  } else {
    const temp = output + "." + randomUUID() + ".tmp";
    try {
      writeFileSync(temp, serialized, { flag: "wx" });
      renameSync(temp, output);
    } finally {
      rmSync(temp, { force: true });
    }
  }
}
