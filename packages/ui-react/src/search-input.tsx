import type { ComponentPropsWithRef, ReactNode } from "react";
import { Search } from "lucide-react";
import { useRecipeStyle } from "./recipe.js";

export interface SearchInputProps extends ComponentPropsWithRef<"input"> {
  appearance?: "scoped" | "desktop";
  containerClassName?: string;
  iconSize?: number;
  action?: ReactNode;
}

export function SearchInput({ appearance = "scoped", containerClassName, className, iconSize = 14,
  action, style, ...input }: SearchInputProps) {
  const scoped = appearance === "scoped";
  const paint = useRecipeStyle("field");
  const container = [scoped ? "deziro-search-field" : "search-container", containerClassName].filter(Boolean).join(" ");
  const field = [scoped ? "deziro-field-input deziro-search-input" : "search-input", className].filter(Boolean).join(" ");

  return <div className={container}>
    <Search className={scoped ? "deziro-search-icon" : "search-icon"} size={iconSize} aria-hidden="true" />
    <input {...input} className={field} style={scoped && paint ? { ...paint, ...style } : style} />
    {action}
  </div>;
}
