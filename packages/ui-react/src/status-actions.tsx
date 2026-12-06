import type { ReactNode } from "react";
import "./styles/components/status-actions.css";

export interface StatusActionsProps {
  status: string;
  positive?: boolean;
  variant?: "badge" | "message";
  leading?: ReactNode;
  className?: string;
  children?: ReactNode;
}

export function StatusActions({ status, positive, variant = "badge", leading, className, children }: StatusActionsProps) {
  return <div className={["deziro-status-actions", className].filter(Boolean).join(" ")} data-variant={variant}>
    {leading}
    <span role="status">
      {variant === "message" ? status : <span className="deziro-status-badge" data-positive={positive || undefined}>
        <span className="deziro-status-badge-dot" aria-hidden="true" />
        {status}
      </span>}
    </span>
    {children}
  </div>;
}
