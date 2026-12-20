import { useContext, type ComponentPropsWithRef, type ReactNode } from "react";
import { RecipeContext } from "./recipe.js";

export type HeaderProps = ComponentPropsWithRef<"header"> & {
  heading: ReactNode;
  leading?: ReactNode;
  actions?: ReactNode;
  rowAttributes?: Record<`data-${string}`, string | boolean>;
};

export function Header({ heading, leading, actions, rowAttributes, children, style, ...props }: HeaderProps) {
  const grid = useContext(RecipeContext)?.colors.consoleGrid;
  const decoration = typeof grid === "string" ? { "--deziro-console-grid": grid, ...style } : undefined;
  return <header data-deziro-console={decoration ? "" : undefined} style={decoration ?? style} {...props}>
    <div {...rowAttributes} className="header-top deziro-header-row">
      <div className="deziro-header-heading">
        {leading}
        <span className="header-title deziro-header-title">{heading}</span>
      </div>
      {actions != null && <div className="deziro-header-actions">{actions}</div>}
    </div>
    {children}
  </header>;
}
