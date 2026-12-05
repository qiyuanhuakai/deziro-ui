import { createContext, useContext, type CSSProperties } from "react";

const states = ["default", "selected", "hover", "pressed", "invalid", "disabled"] as const;
const parts = ["fill", "text", "border"] as const;
type Paint = Partial<Record<typeof parts[number], string>> & {
  radius?: number;
  gradient?: { from: string; to: string; angle: number };
  shadow?: { x: number; y: number; blur: number; color: string };
  backdropBlur?: number;
};
type ComponentRecipe = Partial<Record<typeof states[number], Paint>>;
type RecipeComponent = "button" | "primaryButton" | "tab" | "field" | "dialog" | "menu" | "menuItem" | "card";

export type Recipes = Readonly<Partial<Record<RecipeComponent, ComponentRecipe>>>;
export const RecipeContext = createContext<{
  colors: Readonly<Record<string, unknown>>;
  recipes: Recipes;
  opaque: boolean;
  strength?: number;
  saturation?: number;
  tabOpacityFactor?: number;
} | null>(null);

export function backdropFilter(blur: number, opaque: boolean, strength?: number, saturation?: number) {
  if (opaque || blur <= 0 || strength === 0) return "blur(0px)";
  const saturate = saturation === undefined || saturation === 1 ? "" : ` saturate(${saturation})`;
  const opacity = strength === undefined || strength === 1 ? "" : ` opacity(${strength})`;
  return `blur(${blur}px)${saturate}${opacity}`;
}

export function useRecipeStyle(component: RecipeComponent, fallback?: RecipeComponent): CSSProperties | undefined {
  const theme = useContext(RecipeContext);
  if (!theme) return undefined;
  const preferred = theme.recipes[component];
  const recipe = preferred ?? (fallback === undefined ? undefined : theme.recipes[fallback]);
  if (!recipe) return undefined;
  const style: Record<string, string> = {};
  const radius = recipe.default?.radius;
  if (typeof radius === "number" && radius >= 0 && radius <= 64) {
    style.borderRadius = `${radius}px`;
  }
  const blur = recipe.default?.backdropBlur;
  if (blur !== undefined) {
    style["--deziro-backdrop-filter"] = backdropFilter(blur, theme.opaque, theme.strength, theme.saturation);
  }
  for (const state of states) {
    if (!preferred && state === "selected") continue;
    for (const part of parts) {
      const role = recipe[state]?.[part];
      const value = role === undefined ? undefined : theme.colors[role];
      if (typeof value !== "string") continue;
      const key = `--deziro-recipe-${state}-${part}`;
      style[key] = value;
      if (component === "tab" && preferred && part === "fill" && role === preferred.default?.fill &&
          theme.tabOpacityFactor !== undefined && /^#[\da-f]{6}([\da-f]{2})?$/i.test(value)) {
        const alpha = value.length === 9 ? Number.parseInt(value.slice(7), 16) : 255;
        const applied = Math.min(255, Math.round(alpha * theme.tabOpacityFactor));
        style[key] = value.slice(0, 7) + applied.toString(16).padStart(2, "0");
      }
    }
    const gradient = recipe[state]?.gradient;
    if (gradient && gradient.angle >= 0 && gradient.angle <= 360) {
      const from = theme.colors[gradient.from];
      const to = theme.colors[gradient.to];
      if (typeof from === "string" && typeof to === "string") {
        style[`--deziro-recipe-${state}-fill`] = `linear-gradient(${gradient.angle}deg, ${from}, ${to})`;
      }
    }
    const shadow = recipe[state]?.shadow;
    const shadowColor = shadow && theme.colors[shadow.color];
    if (shadow && typeof shadowColor === "string") {
      style[`--deziro-recipe-${state}-shadow`] = `${shadow.x}px ${shadow.y}px ${shadow.blur}px ${shadowColor}`;
    }
  }
  return style as CSSProperties;
}
