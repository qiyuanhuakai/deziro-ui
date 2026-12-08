import { useId, useLayoutEffect, useRef, useState, type ComponentPropsWithoutRef, type ComponentPropsWithRef, type KeyboardEvent, type ReactNode } from "react";

type TriggerProps = ComponentPropsWithRef<"button">;

export interface TabOption<ID extends string = string> {
  id: ID;
  label: ReactNode;
  disabled?: boolean;
  panel: ReactNode;
}

export interface TabsProps<ID extends string = string> {
  label: string;
  tabs: readonly TabOption<ID>[];
  value: NoInfer<ID>;
  onChange: (id: ID) => void;
  activation?: "automatic" | "manual";
  orientation?: "horizontal" | "vertical";
  /** Set to false if the first meaningful content in each panel is already focusable. */
  focusPanel?: boolean;
}

export type TabsViewProps<ID extends string = string> = TabsProps<ID> & {
  listClassName?: string;
  panelClassName?: string;
  renderTab: (props: TriggerProps, selected: boolean) => ReactNode;
};

export function TabsView<ID extends string>({
  label, tabs, value, onChange, activation = "manual", orientation = "horizontal", focusPanel = true,
  listClassName, panelClassName, renderTab,
}: TabsViewProps<ID>) {
  const id = useId();
  const [focused, setFocused] = useState<ID | null>(null);
  const controls = useRef(new Map<ID, HTMLButtonElement>());
  const panelFocus = useRef<{ id: ID; node: HTMLDivElement } | null>(null);
  const enabled = tabs.filter(tab => !tab.disabled);
  const selected = tabs.find(tab => tab.id === value) ?? enabled[0];
  const entry = enabled.find(tab => tab.id === focused) ?? (selected?.disabled ? enabled[0] : selected);

  useLayoutEffect(() => {
    const previous = panelFocus.current;
    if (!previous || previous.id === selected?.id) return;
    panelFocus.current = null;
    const document = previous.node.ownerDocument;
    if (document.activeElement === document.body || previous.node.contains(document.activeElement)) {
      if (selected) controls.current.get(selected.id)?.focus({ preventScroll: true });
    }
  }, [selected?.id]);

  function select(tab: TabOption<ID>) {
    if (tab.id !== selected?.id) onChange(tab.id);
  }

  function navigate(event: KeyboardEvent<HTMLButtonElement>, tab: TabOption<ID>) {
    if (event.defaultPrevented || event.nativeEvent.isComposing || event.ctrlKey || event.altKey || event.metaKey) return;
    const vertical = orientation === "vertical";
    const reverse = !vertical && getComputedStyle(event.currentTarget).direction === "rtl";
    const previous = vertical ? "ArrowUp" : reverse ? "ArrowRight" : "ArrowLeft";
    const next = vertical ? "ArrowDown" : reverse ? "ArrowLeft" : "ArrowRight";
    const index = enabled.indexOf(tab);
    const destination = event.key === "Home" ? enabled[0] : event.key === "End" ? enabled.at(-1)
      : event.key === previous ? enabled[(index - 1 + enabled.length) % enabled.length]
      : event.key === next ? enabled[(index + 1) % enabled.length] : undefined;
    if (!destination) return;
    event.preventDefault();
    event.stopPropagation();
    controls.current.get(destination.id)?.focus();
    if (activation === "automatic") select(destination);
  }

  return <>
    <div role="tablist" aria-label={label} aria-orientation={orientation} className={listClassName}
      onBlur={event => {
        if (!event.currentTarget.contains(event.relatedTarget)) setFocused(null);
      }}>
      {tabs.map((tab, index) => {
        const active = tab === selected;
        return renderTab({
          key: tab.id, id: `${id}-tab-${index}`, type: "button", role: "tab", disabled: tab.disabled,
          "aria-selected": active, "aria-controls": `${id}-panel-${index}`,
          tabIndex: tab === entry ? 0 : -1, children: tab.label,
          ref: element => {
            if (element) controls.current.set(tab.id, element);
            else controls.current.delete(tab.id);
          },
          onFocus: () => setFocused(tab.id), onKeyDown: event => navigate(event, tab), onClick: () => select(tab),
        }, active);
      })}
    </div>
    {tabs.map((tab, index) => <div key={tab.id} id={`${id}-panel-${index}`} role="tabpanel"
      aria-labelledby={`${id}-tab-${index}`} hidden={tab !== selected} inert={tab !== selected} className={panelClassName}
      tabIndex={focusPanel && tab === selected ? 0 : undefined}
      onFocus={event => { panelFocus.current = { id: tab.id, node: event.currentTarget }; }}
      onBlur={event => {
        if (event.relatedTarget && !event.currentTarget.contains(event.relatedTarget)) panelFocus.current = null;
      }}>
      {tab.panel}
    </div>)}
  </>;
}

export interface DisclosureProps {
  label: ReactNode;
  open: boolean;
  onOpenChange: (open: boolean) => void;
  disabled?: boolean;
  className?: string;
  children: ReactNode;
}

export type DisclosureViewProps = DisclosureProps & ComponentPropsWithoutRef<"div"> & {
  panelClassName?: string;
  labelledPanel?: boolean;
  renderTrigger: (props: TriggerProps) => ReactNode;
};

export function DisclosureView({
  label, open, onOpenChange, disabled, children, panelClassName, labelledPanel, renderTrigger, ...container
}: DisclosureViewProps) {
  const id = useId();
  const triggerId = labelledPanel ? id + "-trigger" : undefined;
  const trigger = useRef<HTMLButtonElement>(null);
  const panel = useRef<HTMLDivElement>(null);
  const focusWithin = useRef(false);
  useLayoutEffect(() => {
    if (open || !focusWithin.current) return;
    const content = panel.current;
    const document = content?.ownerDocument;
    if (document && (document.activeElement === document.body || content?.contains(document.activeElement))) {
      trigger.current?.focus({ preventScroll: true });
    }
    focusWithin.current = false;
  }, [open]);

  return <div {...container}>
    {renderTrigger({
      id: triggerId, ref: trigger, type: "button", disabled, "aria-expanded": open, "aria-controls": id,
      onClick: () => onOpenChange(!open), children: label,
    })}
    <div id={id} ref={panel} className={panelClassName} hidden={!open} inert={!open}
      role={labelledPanel ? "group" : undefined} aria-labelledby={triggerId}
      onFocus={() => { focusWithin.current = true; }}
      onBlur={event => {
        if (event.relatedTarget && !event.currentTarget.contains(event.relatedTarget)) focusWithin.current = false;
      }}>
      {children}
    </div>
  </div>;
}
