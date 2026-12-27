# Add a themed control

Start with the [volume dial](../packages/ui-native/examples/knob/knob.go) and
[standalone mixer](../examples/native/cmd/knob/main.go). Copy the Native
starter and run these commands from its root.

```sh
go test ./...
go run ./cmd/knob
```

Drag the dial horizontally. Use arrows, Page Up/Down, Home and End. The
caller supplies the percentage signal. A MyGo step slider handles capture,
keyboard input, disabled state, bounds and accessible value. Painting runs
inside that element. Supply an `Indicator` function to replace the needle.
Keep an accessible name and focus ring when replacing a visual part.

## Name the parts

The widget provides a complete default style. Themes can override it by
adding keys under `components` in an [author file](authoring.md). For a
working example see [Harbor](../examples/harbor.json). No runtime registry,
global hook or executable code in a theme is needed.

```json
{
  "community.audio.knob": {
    "default": { "size": "knobDiameter", "fill": "surface", "border": "panelBorder", "text": "accent" },
    "hover": { "fill": "selected" },
    "pressed": { "border": "tideDown" },
    "focus": { "border": "focus" },
    "disabled": { "text": "muted" }
  },
  "community.audio.knob.pointer": {
    "default": { "fill": "accent" },
    "pressed": { "fill": "tideDown" },
    "disabled": { "fill": "muted" }
  }
}
```

* Use three to five dot-separated segments. Each starts with a lowercase ASCII letter and contains up to 24 lowercase letters, digits or hyphens. Choose an owner, family and part. Keep names stable. A theme may add up to 64 qualified names.
* Supply a `default` state. Resolve solid `fill`, `text` and `border` through color tokens. Optional `size` (8–64) and `radius` (0–64) belong to the default state. Lengths use logical pixels. A widget may impose a larger minimum hit target or retain a circular shape.
* Overlay states in order from default through selected, hover, pressed, focus, invalid and disabled. Disabled suppresses hover, pressed and focus. Each specified color replaces only its own channel. Leave other keys at the widget fallback. There is no implicit inheritance between the dial and its pointer.
* Keep keyboard commands, hit testing, accessible roles and values in the widget. Make selection, errors and action results the responsibility of the caller. A part is a paint contract. New behaviors require code in the application or library.

## Read the same recipe on either renderer

In Native, resolve `kit := dui.Current().Controls()` while building a view.
Keep it for later draw callbacks. Call `kit.Part(name, fallback, state)` using
`controls.PartStyle` and `controls.PartState`. Use the default size during
layout, then sample real interaction flags during paint. A missing name
leaves the fallback intact. The [knob tests](../packages/ui-native/examples/knob/knob_test.go)
exercise both the public slider and the replaceable drawing slot.

React exposes `useThemePart` on `@deziro/ui-react/theme`. Call it under a
`ThemeRoot` with the compiled mode. The following example resolves paint
for a child of the interactive element.

```tsx
import { useThemePart } from "@deziro/ui-react/theme";

export function Pointer({ pressed, disabled }: { pressed: boolean; disabled: boolean }) {
  const paint = useThemePart("community.audio.knob.pointer", {
    fill: "#145b76", text: "#ffffff", border: "#163145", size: 12, radius: 2,
  }, { pressed, disabled });
  return <span aria-hidden style={{ display: "inline-block", width: paint.size,
    height: 3, background: paint.fill, borderRadius: paint.radius }} />;
}
```

Update the author file, recompile it with the [versioned compiler](authoring.md)
and test both palettes with and without your extension. If an application
still runs a strict older reader, distribute the original recipe until the
application is upgraded. See [migration](migration-0.10.md).
