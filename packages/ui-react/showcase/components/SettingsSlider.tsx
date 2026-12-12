import { Slider, type SliderProps } from "../../src/slider.js";

export type SettingsSliderProps = SliderProps;

export function SettingsSlider({ style, ...props }: SettingsSliderProps) {
  return <Slider {...props} style={{
    width: "100%",
    cursor: "pointer",
    accentColor: "var(--accent-color)",
    ...style,
  }} />;
}
