import { AnimatePresence, motion, useReducedMotion } from "framer-motion";
import { useThemeMotion } from "./theme.js";
import "./styles/components/notifications.css";

export type ToastItem = { id: string | number; msg: string };

interface NotificationStackProps {
  className?: string;
  appearance?: "scoped" | "desktop";
}

export interface ToastStackProps extends NotificationStackProps {
  toasts: readonly ToastItem[];
}

function stackClass(base: string, className?: string) {
  return className ? `${base} ${className}` : base;
}

export function ToastStack({ toasts, className, appearance = "scoped" }: ToastStackProps) {
  const themeMotion = useThemeMotion();
  const systemReducedMotion = useReducedMotion();
  const reducedMotion = themeMotion === "reduce" || systemReducedMotion;
  const desktop = appearance === "desktop";
  return (
    <div className={stackClass(desktop ? "toast-container" : "deziro-toast-stack", className)}
      aria-live="polite" aria-relevant="additions text">
      <AnimatePresence>
        {toasts.map((toast) => (
          <motion.div
            key={toast.id}
            initial={reducedMotion ? false : { opacity: 0, y: 20, scale: 0.9 }}
            animate={{ opacity: 1, y: 0, scale: 1 }}
            exit={reducedMotion ? { transition: { duration: 0 } }
              : { opacity: 0, scale: 0.9, transition: { duration: 0.2 } }}
            className={desktop ? "toast-item" : "deziro-toast"}
          >
            {toast.msg}
          </motion.div>
        ))}
      </AnimatePresence>
    </div>
  );
}

export type ProgressToastItem = {
  id: string;
  message: string;
  progress: number;
  status: "running" | "done" | "error";
};

export interface ProgressToastStackProps extends NotificationStackProps {
  toasts: readonly ProgressToastItem[];
  onDismiss: (id: string) => void;
  dismissLabel?: string;
}

export function ProgressToastStack({
  toasts, onDismiss, dismissLabel = "Dismiss", className, appearance = "scoped",
}: ProgressToastStackProps) {
  const themeMotion = useThemeMotion();
  if (!toasts.length) return null;

  const desktop = appearance === "desktop";
  const progressClass = desktop ? "progress-toast" : "deziro-progress";
  const trackClass = desktop ? "progress-toast-bar-track" : "deziro-progress-track";
  const fillClass = desktop ? "progress-toast-bar-fill" : "deziro-progress-fill";
  return (
    <div className={stackClass(desktop ? "progress-toast-container" : "deziro-progress-stack", className)}
      data-deziro-progress-stack="" data-reduced-motion={themeMotion === "reduce" || undefined}>
      {toasts.map(({ id, status, message, progress }, index) => {
        const running = status === "running";
        const done = status === "done";
        const percent = Number.isFinite(progress) ? Math.min(100, Math.max(0, Math.round(progress * 100))) : 0;
        const fill = running ? percent : done ? 100 : 0;
        return (
          <div key={id} className={`${progressClass} ${progressClass}--${status}`}
            style={{ zIndex: 10000 - index }} data-testid={`progress-toast-${id}`}>
            <div className={`${progressClass}-header`}>
              <span className={`${progressClass}-message`} role={done ? "status" : status === "error" ? "alert" : undefined}>
                {message}
              </span>
              {running && <span className={`${progressClass}-percent`} aria-hidden="true">{percent}%</span>}
              {done && <span className={`${progressClass}-status`} aria-hidden="true">✓</span>}
              {status === "error" && (
                <button type="button" className={`${progressClass}-close`} onClick={() => onDismiss(id)}
                  aria-label={dismissLabel}>×</button>
              )}
            </div>
            <div className={trackClass} role={running ? "progressbar" : undefined} aria-label={running ? message : undefined}
              aria-valuemin={running ? 0 : undefined} aria-valuemax={running ? 100 : undefined}
              aria-valuenow={running ? percent : undefined}>
              <div className={fillClass} style={{ width: `${fill}%` }} />
            </div>
          </div>
        );
      })}
    </div>
  );
}
