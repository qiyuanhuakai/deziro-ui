export const BUILTIN_THEMES = ["retro", "mica", "acrylic", "liquid-glass", "macos", "scifi"] as const;
export type BuiltinTheme = typeof BUILTIN_THEMES[number];
export const isBuiltinTheme = (value: string): value is BuiltinTheme => BUILTIN_THEMES.some(theme => theme === value);
export type ThemeMode = "light" | "dark";
