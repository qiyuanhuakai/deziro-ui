import { createContext, useContext, type CSSProperties } from "react";

const states = ["default", "selected", "hover", "pressed", "invalid", "disabled"] as const;
const parts = ["fill", "text", "border"] as const;
type Paint = Partial<Record<typeof parts[number], string>> & {
  radius?: number;
  gradient?: { from: string; to: string; angle: number };
};
type ComponentRecipe = Partial<Record<typeof states[number], Paint>>;
type RecipeComponent = "button" | "primaryButton" | "field" | "dialog" | "menu" | "menuItem" | "card";

export type Recipes = Readonly<Partial<Record<RecipeComponent, ComponentRecipe>>>;
export const RecipeContext = createContext<{
  colors: Readonly<Record<string, unknown>>;
  recipes: Recipes;
} | null>(null);

export function useRecipeStyle(component: RecipeComponent): CSSProperties | undefined {
  const theme = useContext(RecipeContext);
  const recipe = theme?.recipes[component];
  if (!recipe) return undefined;
  const style: Record<string, string> = {};
  const radius = recipe.default?.radius;
  if (typeof radius === "number" && radius >= 0 && radius <= 64) {
    style.borderRadius = `${radius}px`;
  }
  for (const state of states) {
    for (const part of parts) {
      const role = recipe[state]?.[part];
      const value = role === undefined ? undefined : theme.colors[role];
      if (typeof value === "string") style[`--deziro-recipe-${state}-${part}`] = value;
    }
    const gradient = recipe[state]?.gradient;
    if (gradient && gradient.angle >= 0 && gradient.angle <= 360) {
      const from = theme.colors[gradient.from];
      const to = theme.colors[gradient.to];
      if (typeof from === "string" && typeof to === "string") {
        style[`--deziro-recipe-${state}-fill`] = `linear-gradient(${gradient.angle}deg, ${from}, ${to})`;
      }
    }
  }
  return style as CSSProperties;
}
