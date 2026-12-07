import type { ComponentPropsWithRef, CSSProperties, KeyboardEvent } from "react";

export type SliderProps = Omit<ComponentPropsWithRef<"input">, "type" | "min" | "max" | "value"> & {
  min: number;
  max: number;
  value: number;
};

function stepHorizontalRtl(event: KeyboardEvent<HTMLInputElement>, min: number, max: number) {
  const { key, currentTarget: input } = event;
  if ((key !== "ArrowLeft" && key !== "ArrowRight") || event.defaultPrevented
    || event.nativeEvent.isComposing || event.altKey || event.ctrlKey || event.metaKey || event.shiftKey
    || input.matches(":disabled")) return;
  const view = input.ownerDocument.defaultView;
  const style = view?.getComputedStyle(input);
  if (!style || style.direction !== "rtl" || style.writingMode !== "horizontal-tb"
    || style.appearance === "slider-vertical" || input.getAttribute("orient") === "vertical") return;

  event.preventDefault();
  const before = input.valueAsNumber;
  const increase = key === "ArrowLeft";
  if (input.step.toLowerCase() === "any") {
    // Continuous native ranges use one hundredth of the range per arrow press.
    const step = max / 100 - min / 100;
    if (!(step > 0 && Number.isFinite(step))) return;
    input.valueAsNumber = Math.min(max, Math.max(min, before + (increase ? step : -step)));
  } else if (increase) {
    input.stepUp();
  } else {
    input.stepDown();
  }
  if (input.valueAsNumber === before) return;
  input.dispatchEvent(new Event("input", { bubbles: true, composed: true }));
  input.dispatchEvent(new Event("change", { bubbles: true }));
}

export function Slider({ min, max, value, style, className, onKeyDown, ...props }: SliderProps) {
  const progress = max > min ? Math.min(100, Math.max(0, ((value - min) / (max - min)) * 100)) : 0;
  return <input {...props} type="range" min={min} max={max} value={value}
    className={["deziro-slider", className].filter(Boolean).join(" ")}
    style={{ "--range-progress": `${progress}%`, ...style } as CSSProperties}
    onKeyDown={event => {
      onKeyDown?.(event);
      stepHorizontalRtl(event, min, max);
    }} />;
}
