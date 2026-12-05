import type { ComponentPropsWithRef, ReactNode } from "react";

export type HeaderProps = ComponentPropsWithRef<"header"> & {
  heading: ReactNode;
  leading?: ReactNode;
  actions?: ReactNode;
  rowAttributes?: Record<`data-${string}`, string | boolean>;
};

export function Header({ heading, leading, actions, rowAttributes, children, ...props }: HeaderProps) {
  return <header {...props}>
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
