import type { ComponentProps, ReactNode } from "react";
import { HotkeyRemoveButton } from "./RemoveButton";
import { SettingHelp } from "./SettingHelp";
import { SettingsDataAction } from "./SettingsData";
import { ShortcutKeys, ShortcutRemove, type ShortcutKeysProps } from "../../src/shortcut-keys";
import { Button } from "../../src/controls";

function hotkeyKeys(value: string, platform = globalThis.navigator?.platform ?? ""): string[] {
  const modifier = /^win/i.test(platform) ? "Win" : /^linux/i.test(platform) ? "Super" : undefined;
  const keys = value.split("+");
  if (!modifier) return keys;
  return keys.map((key, index) => index < keys.length - 1 && /^(super|meta|win|windows|cmd|command)$/i.test(key.trim())
    ? modifier : key);
}

export interface HotkeyBindingProps {
  appearance?: ShortcutKeysProps["appearance"];
  platform?: string;
  label: string;
  value: string;
  placeholder: string;
  unset?: boolean;
  recordingLabel: string;
  recording: boolean;
  busy: boolean;
  disabled: boolean;
  helpLabel?: string;
  description?: string;
  clearLabel?: string;
  clearTitle?: string;
  error?: string | null;
  onClear?: () => void;
  onClick: ComponentProps<"div">["onClick"];
  onKeyDown: ComponentProps<"div">["onKeyDown"];
  onMouseDown: ComponentProps<"div">["onMouseDown"];
  onBlur: ComponentProps<"div">["onBlur"];
}

export interface HotkeyListProps {
  appearance?: ShortcutKeysProps["appearance"];
  platform?: string;
  values: readonly string[];
  emptyLabel: string;
  removeLabel: string;
  disabled?: boolean;
  canRemove?: (value: string) => boolean;
  onRemove?: (value: string) => void;
}

export function HotkeyListLayout({ children }: { children: ReactNode }) {
  return <div className="setting-item no-border column hotkey-list-editor">{children}</div>;
}

export function HotkeyList({ appearance = "desktop", platform, values, emptyLabel, removeLabel, disabled, canRemove, onRemove }: HotkeyListProps) {
  const Remove = appearance === "scoped" ? ShortcutRemove : HotkeyRemoveButton;
  return <div className="hotkey-list">
    {values.map((value, index) => {
      const keys = hotkeyKeys(value, platform);
      return <div key={value + index} className="hotkey-binding">
        <ShortcutKeys appearance={appearance} keys={keys} className="hotkey-binding-value" />
        {values.length > 1 && onRemove && (!canRemove || canRemove(value)) &&
          <Remove disabled={disabled} onClick={() => onRemove(value)} label={removeLabel + " " + keys.join("+")} />}
      </div>;
    })}
    {values.length === 0 && <ShortcutKeys appearance={appearance} keys={[]} placeholder={emptyLabel}
      className="hotkey-binding-value" unset />}
  </div>;
}

export function HotkeyError({ message }: { message?: string | null }) {
  return message ? <p className="hotkey-recording-error" role="alert">{message}</p> : null;
}

export function HotkeyBinding(props: HotkeyBindingProps) {
  const active = props.recording && !props.disabled;
  const keys = props.value ? hotkeyKeys(props.value, props.platform) : [];
  const canClear = Boolean(props.onClear && props.value);
  const ClearAction = props.appearance === "scoped" ? Button : SettingsDataAction;
  return <div className="setting-item setting-item--detail hotkey-recorder">
    <div className="item-label-group">
      <div className="settings-label-line">
        <span className="item-label">{props.label}</span>
        {(props.description || canClear) && <SettingHelp label={props.label} helpLabel={props.helpLabel ?? "Shortcut options"}>
          {props.description}
          {canClear && <ClearAction type="button" className="hotkey-clear-action" disabled={props.disabled || props.recording}
            onClick={props.onClear} title={props.clearTitle}>{props.clearLabel ?? "Clear shortcut"}</ClearAction>}
        </SettingHelp>}
      </div>
    </div>
    <div className="hotkey-binding">
      <ShortcutKeys appearance={props.appearance ?? "desktop"} keys={keys} recording={active}
        placeholder={active ? props.recordingLabel : props.placeholder} unset={props.unset}
        role="button" aria-label={props.label}
        aria-description={active ? props.recordingLabel : keys.length ? keys.join("+") : undefined}
        aria-pressed={active} aria-busy={props.busy} aria-disabled={props.disabled} tabIndex={props.disabled ? -1 : 0}
        onClick={props.onClick} onKeyDown={props.onKeyDown} onMouseDown={props.onMouseDown} onBlur={props.onBlur} />
    </div>
    <HotkeyError message={props.error} />
  </div>;
}
