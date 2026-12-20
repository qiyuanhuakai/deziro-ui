// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

import { compileWebPresetVariables } from "./compile-web-preset-variables.mjs";

const roles = new Set([
  "accent", "ink", "muted", "default-font", "glass-scale", "retro-paper", "scifi-bar", "scifi-line",
  "scifi-outline", "scifi-shadow", "scifi-surface", "panel-padding", "panel-radius", "panel-overflow",
  "panel-entrance", "panel-enter-offset", "panel-enter-scale", "panel-enter-origin",
  "numeric-fill", "numeric-border", "numeric-radius", "numeric-shadow", "numeric-duration",
  "numeric-focus-border", "numeric-focus-shadow",
  "card-fill", "card-border", "card-edge-width", "card-gap", "card-open-padding", "card-overflow",
  "card-radius", "card-shadow", "card-transition",
  "heading-fill", "heading-border", "heading-border-width", "heading-padding", "heading-radius",
  "heading-shadow", "heading-transition", "open-heading-border", "open-heading-border-width",
  "open-heading-fill", "open-heading-padding", "open-heading-radius",
  "title-line-height", "title-padding", "title-radius", "title-size", "title-tracking",
  "rail-fill", "rail-ink", "rail-border", "rail-border-width", "rail-padding", "rail-radius",
  "rail-shadow", "rail-tint", "rail-transition", "rail-weight",
  "rail-active-border", "rail-active-fill", "rail-active-ink", "rail-active-shadow",
  "rail-hover-border", "rail-hover-fill", "rail-hover-offset", "rail-hover-shadow",
]);

export function compileWebSettingsAppearance(appearance, recipes) {
  return compileWebPresetVariables(appearance, recipes, { family: "settings", roles }) + `
@keyframes deziro-settings-panel-in {
  from {
    opacity: 0;
    transform: translateY(var(--settings-panel-enter-offset, -2px)) scaleY(var(--settings-panel-enter-scale, 1));
    transform-origin: var(--settings-panel-enter-origin, center);
  }
  to {
    opacity: 1;
    transform: translateY(0) scaleY(1);
    transform-origin: var(--settings-panel-enter-origin, center);
  }
}
`;
}
