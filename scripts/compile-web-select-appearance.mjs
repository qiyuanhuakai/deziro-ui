// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

import { compileWebPresetVariables } from "./compile-web-preset-variables.mjs";

const roles = new Set([
  "control-bg", "control-border", "control-radius", "control-shadow", "control-focus-border",
  "control-focus-shadow", "single-value-color", "placeholder-color", "indicator-color", "menu-bg",
  "menu-border", "menu-shadow", "option-color", "option-focus-bg", "option-focus-color",
  "option-selected-bg", "option-selected-color",
]);
export function compileWebSelectAppearance(appearance, recipes) {
  return compileWebPresetVariables(appearance, recipes, {
    family: "select", roles,
    baseDeclarations: { "deziro-select-opacity-scale": "calc(var(--deziro-select-opacity, .65) / .65)" },
  });
}
