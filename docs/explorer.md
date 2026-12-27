# Native Explorer

Explore 30 examples from one MyGo window. The application uses the published
[Native](../packages/ui-native) and [presets](../packages/ui-presets) modules.
It runs independently of any product or web server.

![The volume example and preview controls](explorer/volume.png)

## Run

Use Go 1.27.3 or later. Set up GTK 4.14+ for a live Linux window.

```sh
go install github.com/qiyuanhuakai/deziro-ui/packages/ui-presets/cmd/deziro-explorer@v0.10.0
deziro-explorer
```

If your Go bin directory is outside PATH, run the full command path or
use `go run github.com/qiyuanhuakai/deziro-ui/packages/ui-presets/cmd/deziro-explorer@v0.10.0`.
Inside a checkout, use `go -C packages/ui-presets run ./cmd/deziro-explorer`.

1. Search for **Data table**. Sort a column, select a row, then compare **Tree table**.
2. Choose a design and a light or dark palette. The preview has a local scope so the inspector stays readable when testing a new skin.
3. Select **Button** and force a state such as **focus**. Forced states and simulated preferences render a still frame with the MyGo tester. Restore **live**, 100% scale and text, default preferences and a preview up to 460 × 360 to interact directly.
4. Use the code panel to copy the example body. The source comes from the same [example functions](../packages/ui-presets/cmd/deziro-explorer/stories.go) as the preview. Start with a [window and scope](../README.md#第一个-mygo-窗口) and keep durable values outside the view. State simulation is a viewer feature.
5. Choose **Open theme** to preview a local `.dezirotheme` bundle. The full-catalog compiler validates the file before replacing the preview. The application leaves the source file untouched. See [offline packages](native-packages.md).

Use `macos` for FlatWhite, `liquid-glass` for Liquid Glass or one of `scifi`, `cove`, `folio`, `retro`, `mica`, `acrylic`. Changing a palette does not activate a native system backdrop. Test actual system materials in the host application.

## Automate a review

```sh
deziro-explorer -list
deziro-explorer -component table -code
deziro-explorer -component knob -theme cove -state hover -screenshot explorer.png
deziro-explorer -theme folio -component grid -width 320 -height 380 -text 130 -scale 150 -render grid.png
deziro-explorer -open path/to/example.dezirotheme -dark -component button -state focus -contrast -opaque -reduced-motion -render focus.png
```

| Option | Meaning |
| --- | --- |
| `-component`, `-state` | Use the IDs and states printed by `-list`. Each example has its own set. Omit `-state` for live interaction. |
| `-width`, `-height` | Preview area in device-independent pixels, 220–1440 × 160–1024. |
| `-scale`, `-text` | Display scale 75–250% and text scale 75–200%. Both default to 100%. |
| `-contrast`, `-opaque`, `-reduced-motion` | Request high contrast, reduced transparency or reduced motion for the preview. |
| `-render`, `-screenshot` | Save a software-rendered PNG of the preview or the entire Explorer without opening a window. Fonts can vary by system. |
| `-smoke` | Launch a real window and exit after a nonempty frame and a visibility check. Requires a desktop session. |

Invalid dimensions, unknown designs, unsupported states and unreadable bundles return a nonzero exit code. Software captures cover composition and interaction states. Check hardware rendering, screen readers and physical input separately.
