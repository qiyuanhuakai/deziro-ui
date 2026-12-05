import type { ReactNode } from "react";
import "./styles/components/status-actions.css";

export interface StatusActionsProps {
  status: string;
  positive?: boolean;
  className?: string;
  children?: ReactNode;
}

export function StatusActions({ status, positive, className, children }: StatusActionsProps) {
  return <div className={["deziro-status-actions", className].filter(Boolean).join(" ")}>
    <span role="status">
      <span className="deziro-status-badge" data-positive={positive || undefined}>
        <span className="deziro-status-badge-dot" aria-hidden="true" />
        {status}
      </span>
    </span>
    {children}
  </div>;
}
