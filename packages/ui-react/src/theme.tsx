import { createContext, useContext, useState, type CSSProperties, type ReactNode } from "react";
import { createPortal } from "react-dom";
import { backdropFilter, RecipeContext, useRecipeStyle, type PartRecipe, type Recipes } from "./recipe.js";

export interface ThemeTokens {
  background: string;
  surface: string;
  popup: string;
  text: string;
  muted: string;
  accent: string;
  onAccent: string;
  border: string;
  focus: string;
  selected: string;
  radius: number;
  blur: number;
  blurStrength?: number;
  backdropSaturation?: number;
  borderWidth?: number;
  popupFallback?: string;
  controlHeight?: number;
  controlPadding?: number;
  fontSize?: number;
  letterSpacing?: number;
  fontFamilies?: readonly string[];
  monospaceFontFamilies?: readonly string[];
  tabHeight?: number;
  tabBorderWidth?: number;
  tabSurfaceOpacityReference?: number;
  success?: string;
  warning?: string;
  danger?: string;
}

export interface ResolvedTheme {
  id: string;
  mode: "light" | "dark";
  tokens: Readonly<ThemeTokens>;
  colors?: Readonly<Record<string, string>>;
  recipes?: Recipes;
}

export type PartStyle = { size: number; radius: number; fill: string; text: string; border: string };
export type PartState = Partial<Record<"selected" | "hovered" | "pressed" | "focused" | "invalid" | "disabled", boolean>>;

/** Resolve a third-party component's solid paint. The component owns input,
 * accessible semantics and focus indication. Unknown parts keep the fallback. */
export function useThemePart(name: string, fallback: PartStyle, state: PartState = {}): PartStyle {
  const ctx = useContext(RecipeContext);
  if (!ctx || !/^[a-z][a-z0-9-]{0,23}(?:\.[a-z][a-z0-9-]{0,23}){2,4}$/.test(name)) return fallback;
  const part = ctx.recipes[name as `${string}.${string}.${string}`];
  if (!part?.default) return fallback;
  const style = { ...fallback };
  const { size, radius } = part.default;
  if (typeof size === "number" && size >= 8 && size <= 64) style.size = size;
  if (typeof radius === "number" && radius >= 0 && radius <= 64) style.radius = radius;
  const colors = ctx.colors;
  function apply(key: keyof PartRecipe) {
    const paint = part?.[key];
    if (!paint) return;
    for (const key of ["fill", "text", "border"] as const) {
      const role = paint[key];
      const color = role && colors[role];
      if (typeof color === "string" && /^#[\da-f]{6}(?:[\da-f]{2})?$/i.test(color)) style[key] = color;
    }
  }
  apply("default");
  if (state.selected) apply("selected");
  if (!state.disabled) {
    if (state.hovered) apply("hover");
    if (state.pressed) apply("pressed");
    if (state.focused) apply("focus");
  }
  if (state.invalid) apply("invalid");
  if (state.disabled) apply("disabled");
  return style;
}

const OverlayContext = createContext<HTMLElement | null>(null);
const MotionContext = createContext<"system" | "reduce">("system");
const ThemeLayoutContext = createContext("");
const genericFontFamilies = new Set(["sans-serif", "serif", "monospace", "system-ui", "cursive", "fantasy"]);

function fontStack(families?: readonly string[]) {
  return families?.map(name => genericFontFamilies.has(name.toLowerCase())
    ? name : JSON.stringify(name)).join(", ");
}

export function useThemeMotion() {
  return useContext(MotionContext);
}

export function useThemeLayout() {
  return useContext(ThemeLayoutContext);
}

export function OverlayHost({ children }: { children: ReactNode }) {
  const [host, setHost] = useState<HTMLDivElement | null>(null);
  return (
    <OverlayContext.Provider value={host}>
      {children}
      <div ref={setHost} data-deziro-overlay-host="" style={{ display: "contents" }} />
    </OverlayContext.Provider>
  );
}

export function OverlayPortal({ children }: { children: ReactNode }) {
  const host = useOverlayHost();
  return host && createPortal(children, host);
}

export function useOverlayHost() {
  return useContext(OverlayContext);
}

/** Paint the scoped window material while letting the host own window geometry. */
export function WindowSurface({ children, className }: { children: ReactNode; className?: string }) {
  const style = useRecipeStyle("window");
  return <div className={["deziro-window-surface", className].filter(Boolean).join(" ")} style={style}>
    {children}
  </div>;
}

export interface ThemeRootProps {
  theme: ResolvedTheme;
  overrides?: Readonly<Partial<ThemeTokens>>;
  density?: "comfortable" | "compact";
  motion?: "system" | "reduce";
  dir?: "ltr" | "rtl";
  className?: string;
  material?: "auto" | "opaque";
  surfaceOpacity?: number;
  children: ReactNode;
}

export function ThemeRoot({
  theme, overrides, density = "comfortable", motion, dir, className, material = "auto", surfaceOpacity, children,
}: ThemeRootProps) {
  const inheritedMotion = useContext(MotionContext);
  const resolvedMotion = motion ?? inheritedMotion;
  const tokens = { ...theme.tokens, ...overrides };
  const compact = density === "compact";
  const opaque = material === "opaque";
  const tabOpacityFactor = surfaceOpacity !== undefined && Number.isFinite(surfaceOpacity) && tokens.tabSurfaceOpacityReference
    ? Math.min(100, Math.max(0, surfaceOpacity)) / tokens.tabSurfaceOpacityReference : undefined;
  const typography = Object.entries(theme.recipes ?? {}).map(([name, recipe]) => [name, recipe?.default && "typography" in recipe.default ? recipe.default.typography : undefined]);
  const layout = JSON.stringify([theme.id, theme.mode, density, dir, tokens.fontSize, tokens.letterSpacing, tokens.controlHeight,
    tokens.controlPadding, tokens.borderWidth, tokens.tabHeight, tokens.tabBorderWidth, tokens.fontFamilies, tokens.monospaceFontFamilies,
    typography]);
  const recipeTheme = theme.recipes ? {
    colors: { ...theme.colors, ...tokens }, recipes: theme.recipes,
    opaque, blur: tokens.blur, strength: tokens.blurStrength, saturation: tokens.backdropSaturation, tabOpacityFactor,
  } : null;
  const family = fontStack(tokens.fontFamilies);
  const style = {
    colorScheme: theme.mode,
    fontSize: tokens.fontSize === undefined ? undefined : `${tokens.fontSize}px`,
    letterSpacing: tokens.letterSpacing === undefined ? "normal" : `${tokens.letterSpacing}px`,
    fontFamily: family ? `var(--deziro-font-family-override, ${family})` : undefined,
    "--deziro-font-monospace": `var(--deziro-font-monospace-override, ${fontStack(tokens.monospaceFontFamilies) || "monospace"})`,
    "--deziro-background": tokens.background,
    "--deziro-surface": tokens.surface,
    "--deziro-popup": tokens.popup,
    "--deziro-text": tokens.text,
    "--deziro-muted": tokens.muted,
    "--deziro-status-positive-text": theme.colors?.statusPositiveText ?? tokens.text,
    "--deziro-status-positive-background": theme.colors?.statusPositiveBackground ?? tokens.popupFallback ?? tokens.background,
    "--deziro-status-positive-indicator": theme.colors?.statusPositiveIndicator ?? tokens.success ?? tokens.accent,
    "--deziro-status-neutral-text": theme.colors?.statusNeutralText ?? tokens.text,
    "--deziro-status-neutral-background": theme.colors?.statusNeutralBackground ?? tokens.popupFallback ?? tokens.background,
    "--deziro-danger": tokens.danger ?? (theme.mode === "dark" ? "#ff9aa2" : "#a72736"),
    "--deziro-accent": tokens.accent,
    "--deziro-on-accent": tokens.onAccent,
    "--deziro-border": tokens.border,
    "--deziro-focus": tokens.focus,
    "--deziro-selected": tokens.selected,
    "--deziro-radius": `${tokens.radius}px`,
    "--deziro-backdrop-filter": backdropFilter(tokens.blur, opaque, tokens.blurStrength, tokens.backdropSaturation),
    "--deziro-popup-fallback": tokens.popupFallback ?? tokens.surface,
    "--deziro-material-fallback": material === "opaque" ? tokens.popupFallback ?? tokens.surface : "initial",
    "--deziro-window-fallback": material === "opaque" ? tokens.background : "initial",
    "--deziro-border-width": `${tokens.borderWidth ?? 1}px`,
    "--deziro-control-height": tokens.controlHeight === undefined
      ? (compact ? "1.875rem" : "2.25rem") : `${tokens.controlHeight * (compact ? 5 / 6 : 1)}px`,
    "--deziro-control-padding": tokens.controlPadding === undefined
      ? (compact ? "0.5rem" : "0.75rem") : `${tokens.controlPadding * (compact ? 2 / 3 : 1)}px`,
    "--deziro-tab-height": tokens.tabHeight === undefined
      ? "initial" : `${tokens.tabHeight * (compact ? 5 / 6 : 1)}px`,
    "--deziro-tab-border-width": tokens.tabBorderWidth === undefined ? "initial" : `${tokens.tabBorderWidth}px`,
    "--deziro-field-gap": compact ? "0.25rem" : "0.35rem",
    "--deziro-transition": resolvedMotion === "reduce" ? "0ms" : "120ms",
  } as CSSProperties;

  return (
    <div className={["deziro-theme", className].filter(Boolean).join(" ")}
      data-deziro-theme={theme.id} data-mode={theme.mode} data-density={density} data-motion={resolvedMotion}
      dir={dir} style={style}>
      <MotionContext.Provider value={resolvedMotion}>
        <RecipeContext.Provider value={recipeTheme}>
          <ThemeLayoutContext.Provider value={layout}>
            <OverlayHost>{children}</OverlayHost>
          </ThemeLayoutContext.Provider>
        </RecipeContext.Provider>
      </MotionContext.Provider>
    </div>
  );
}
