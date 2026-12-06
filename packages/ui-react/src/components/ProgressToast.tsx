import { ProgressToastStack, type ProgressToastStackProps } from "../notifications.js";

export type { ProgressToastItem } from "../notifications.js";

export default function ProgressToast({ toasts, onDismiss }: Pick<ProgressToastStackProps, "toasts" | "onDismiss">) {
  return <ProgressToastStack appearance="desktop" toasts={toasts} onDismiss={onDismiss} />;
}
