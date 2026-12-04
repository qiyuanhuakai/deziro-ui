import type { ComponentPropsWithRef, CSSProperties } from "react";

export type SliderProps = Omit<ComponentPropsWithRef<"input">, "type" | "min" | "max" | "value"> & {
  min: number;
  max: number;
  value: number;
};

export function Slider({ min, max, value, style, className, ...props }: SliderProps) {
  const progress = max > min ? Math.min(100, Math.max(0, ((value - min) / (max - min)) * 100)) : 0;
  return <input {...props} type="range" min={min} max={max} value={value}
    className={["deziro-slider", className].filter(Boolean).join(" ")}
    style={{ "--range-progress": `${progress}%`, ...style } as CSSProperties} />;
}
