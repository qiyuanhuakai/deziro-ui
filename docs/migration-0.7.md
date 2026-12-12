# Upgrade to Deziro UI 0.7

**Breaking release.** Migrate the imports on 0.6.5 first. Keep the React
archive and both Go module versions pinned together. If a page still needs
a removed entry, stay on [0.6.5](https://github.com/qiyuanhuakai/deziro-ui/releases/tag/v0.6.5)
until the host owns that page. No installed theme or user file needs deletion.

## React

| Retired import | Replacement |
| --- | --- |
| Package root and `/components/*` | Import inputs, choices, actions and overlays from `/controls`. Use `/patterns` for cards, lists, pickers, menus and toolbars. Keep clipboard commands, routes and data in the app. |
| Product dialogs | Compose `Dialog`, `DialogView` and `DialogActions` with host-owned labels and confirmation callbacks. See the [project form](../scripts/fixtures/react-controls/main.tsx). |
| `/styles/base.css` and wildcard CSS access | Load `/styles/core.css` for scoped controls. Keep resets, page layout and global styles in your document. Opt into the desktop shell, widgets, preset layers and named component styles through the [export map](../packages/ui-react/package.json). |
| `loadBuiltinTheme` | Use the recipe under `/recipes/*.json` with `ThemeRoot`. `/themes` and `/theme-ids` provide metadata only. Keep the `macos` ID for FlatWhite. |
| `/native-appearance` | Use the compiled Native appearance data from `ui-presets/recipes/native`. Generating a catalog no longer requires a browser sampler. |

The [independent example](../scripts/fixtures/react-controls/scope.tsx)
covers light and dark themes, custom recipes, modal scope and focus. The
[React guide](../packages/ui-react/README.md) documents desktop opt-ins.

## MyGo Native

| Retired Go entry | Replacement |
| --- | --- |
| `ui-native/uikit` | Use `controls.NewKit` or a scoped recipe. Use `patterns` for composed controls. Pass labels, signals and callbacks from the host. |
| `Preset.Kit()` | Read a recipe with `recipes.Read` and use the compiled recipe's `Kit(mode)`. Use `recipes/native` for typed appearances. The [preset example](../scripts/fixtures/native-controls/preset-recipes.go) exercises the six built-ins. |
| `Preset.ShowcasePadding` | Keep spacing for screenshot fixtures in the gallery. |

The MIT core works without GPL data. For existing CSS, keep the original
source and opt into `presets.Imported` and `Preset.CSSStyles` as shown
in the [saved theme example](../scripts/fixtures/native-controls/legacy.go).
Review [conversion diagnostics](legacy-theme-migration.md) before adopting
a converted recipe. The host decides when to switch.

## Verification and limits

Run `pnpm run verify:legacy` and `pnpm run verify:consumers` from a clean
checkout. The gallery retains its own compositions outside the React archive.
A checksum-pinned 0.6.5 fixture exercises 57 historical Native tests against
the current implementations. It is used only during verification.

Native Windows Narrator button speech and GTK asynchronous clipboard edits
through accessibility proxies remain experimental. See the
[platform evidence](verification.md#implementation-status) for the tested
focus, composition and accessibility paths. The [inventory](library-inventory.md#retirement-status)
records the two preceding minor releases and consumer migration.
