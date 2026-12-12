# Migrate Deziro UI Native from v0.5 to v0.6.1

This historical example targets v0.6.1. See the [v0.7 migration guide](migration-0.7.md) before updating again.

Version 0.6.1 uses MyGo v1.0.0-beta.2 and requires Go 1.27.3. Upgrade the
MIT component module, and upgrade the optional GPL presets module if your
application already uses the built-in DezirClip themes.

```sh
go get github.com/qiyuanhuakai/deziro-ui/packages/ui-native@v0.6.1
# Run this too if the application imports the built-in presets.
go get github.com/qiyuanhuakai/deziro-ui/packages/ui-presets@v0.6.1
go mod tidy
```

The `uikit.Kit` and `presets.Select(id, mode).Kit()` entry points still
provide the same legacy kit. Update the view and its event handlers for
MyGo's retained API.

| v0.5 | v0.6.1 |
| --- | --- |
| Pass `func(c *ui.Context)` into a view or tester | Use `func()` and get the context with `ui.Current()` inside the view |
| Pass `*string` to `TextField` | Create a `ui.Signal[string]` once and pass it to `TextField` |
| Read the bool returned by `SettingsToggleField` on each render | Pass a `ui.Signal[bool]`, register `.OnChange(func())`, and read the updated signal in the callback |
| Pass a bool for disabled state | Pass a function that reads the disabled signal with `.Get()`, or pass `nil` when the field is enabled |
| Read the changed flag from `SettingsNumberField` | Bind a `ui.Signal[string]` and pass a commit callback. The callback receives the edited string on Enter or blur |
| Read `.Clicked()` on a button | Register `.OnClick(func())` |

Create signals outside the view so edits survive subsequent renders. Use
`.Get()` when rendering or evaluating a reactive property and `.Peek()`
when an event handler needs the current value. Use `.Set()` for
programmatic changes. For number fields, validate or persist inside the
commit callback so a draft can remain editable.

The following view uses only the MIT module. Applications that already
use built-in themes can obtain the kit with
`presets.Select("macos", "dark").Kit()`.

```go
import (
    "github.com/egoist/mygo/ui"
    "github.com/qiyuanhuakai/deziro-ui/packages/ui-native/uikit"
)

func preferencesView(saveEnabled func(bool), saveTimeout func(string)) func() {
    kit := uikit.Kit{Mode: "dark"}.WithInterfaceFont("sans-serif")
    name := ui.NewSignal("Project")
    enabled := ui.NewSignal(true)
    timeout := ui.NewSignal("30")

    return func() {
        c := ui.Current()
        kit.Apply(c)
        ui.Column().Children(func() {
            kit.TextField(c, name, "Project name")
            kit.SettingsToggleField(c, enabled, "Enable timeout", "", "", nil).
                OnChange(func() { saveEnabled(enabled.Peek()) })
            kit.SettingsNumberField(c, timeout, "Idle timeout", func() bool {
                return !enabled.Get()
            }, saveTimeout)
            kit.Button(c, uikit.ButtonOptions{Label: "Reset project name"}).
                OnClick(func() { name.Set("Project") })
        })
    }
}
```

The external consumer fixtures exercise the MIT module by itself and a
migrated `uikit` application with the optional presets and the newer scoped
theme recipes. From a checkout of the repository, run
`node scripts/verify-native-consumers.mjs --published v0.6.1` against the
published modules.
