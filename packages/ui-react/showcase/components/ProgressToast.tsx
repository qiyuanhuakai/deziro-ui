import { ProgressToastStack, type ProgressToastStackProps } from "../../src/notifications.js";

export type { ProgressToastItem } from "../../src/notifications.js";

export default function ProgressToast({ toasts, onDismiss }: Pick<ProgressToastStackProps, "toasts" | "onDismiss">) {
  return <ProgressToastStack appearance="desktop" toasts={toasts} onDismiss={onDismiss} />;
}
