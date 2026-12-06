import { ToastStack } from "../notifications.js";

export type ToastItem = { id: number; msg: string };

export default function ToastContainer({ toasts }: { toasts: ToastItem[] }) {
  return <ToastStack appearance="desktop" toasts={toasts} />;
}
