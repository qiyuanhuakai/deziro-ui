import type { BuiltinTheme } from "../src/theme-ids.js";
export { BUILTIN_THEMES, isBuiltinTheme, type BuiltinTheme, type ThemeMode } from "../src/theme-ids.js";

const themeCss = {
  retro: () => import("../../../design/web-desktop/retro.css"),
  mica: () => import("../../../design/web-desktop/mica.css"),
  acrylic: () => import("../../../design/web-desktop/acrylic.css"),
  "liquid-glass": () => import("../../../design/web-desktop/liquid-glass.css"),
  macos: () => import("../../../design/web-desktop/macos.css"),
  scifi: () => import("../../../design/web-desktop/scifi.css"),
} satisfies Record<BuiltinTheme, () => Promise<unknown>>;

const loadedStyles = new Map<BuiltinTheme, Promise<void>>();

export function loadBuiltinTheme(theme: BuiltinTheme): Promise<void> {
  const loaded = loadedStyles.get(theme);
  if (loaded) return loaded;
  const pending = themeCss[theme]().then(() => {}, error => {
    loadedStyles.delete(theme);
    throw error;
  });
  loadedStyles.set(theme, pending);
  return pending;
}
