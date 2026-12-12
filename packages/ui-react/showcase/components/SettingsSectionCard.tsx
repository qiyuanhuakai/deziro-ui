import type { ComponentPropsWithRef, ReactNode } from "react";
import { ChevronDown, ChevronRight } from "lucide-react";
import { DisclosureView } from "../../src/sections.js";

export const PANE_TWO_COLUMNS_MIN_WIDTH = 700;
export const PANE_THREE_COLUMNS_MIN_WIDTH = 1000;

export function settingsPaneColumns(width: number): 1 | 2 | 3 {
  if (width >= PANE_THREE_COLUMNS_MIN_WIDTH) return 3;
  if (width >= PANE_TWO_COLUMNS_MIN_WIDTH) return 2;
  return 1;
}

type SettingsGroupHeaderProps = {
  title: ReactNode;
  collapsed: boolean;
  onToggle?: () => void;
};

function GroupHeader({ title, collapsed, trigger }: Omit<SettingsGroupHeaderProps, "onToggle"> & {
  trigger?: ComponentPropsWithRef<"button">;
}) {
  const Chevron = collapsed ? ChevronRight : ChevronDown;
  return <div className={trigger ? "group-header group-header--toggle" : "group-header group-header--static"}>
    <h3 style={{ margin: 0 }}>{trigger ? <button {...trigger} className="settings-group-toggle">
      <span>{title}</span><Chevron size={16} aria-hidden="true" />
    </button> : title}</h3>
  </div>;
}

export function SettingsGroupHeader({ title, collapsed, onToggle }: SettingsGroupHeaderProps) {
  const trigger = onToggle ? { type: "button" as const, onClick: onToggle, "aria-expanded": !collapsed } : undefined;
  return <GroupHeader title={title} collapsed={collapsed} trigger={trigger} />;
}

export function SettingsSectionCard({ title, collapsed, onToggle, className, children }: SettingsGroupHeaderProps & {
  className?: string;
  children: ReactNode;
}) {
  return <DisclosureView className={["settings-group", collapsed && "collapsed", className].filter(Boolean).join(" ")}
    label={title} open={!collapsed} onOpenChange={() => onToggle?.()} panelClassName="group-content" labelledPanel={Boolean(onToggle)}
    renderTrigger={trigger => <GroupHeader title={title} collapsed={collapsed} trigger={onToggle ? trigger : undefined} />}>
    {!collapsed && children}
  </DisclosureView>;
}
