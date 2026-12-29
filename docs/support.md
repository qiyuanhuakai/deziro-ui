# Support and evidence

[Component contracts](components.md) · [Author guide](authoring.md) · [Migration](migration-0.7.md) · [Verification commands](verification.md)

## Pick a version

Use [0.10.5](https://github.com/qiyuanhuakai/deziro-ui/releases/tag/v0.10.5)
for the [starters](../examples) and MyGo **v1.0.0-beta.17**.
The [release receipt](https://github.com/qiyuanhuakai/deziro-ui/releases/download/v0.10.5/release-candidate.json)
identifies the checked React archive, source revision, Go tags and verification attempt.
See [migration](migration-0.10.md) for host changes. Earlier rows record the release
where a feature first appeared.

| Scope | Available behavior | Evidence boundary |
| --- | --- | --- |
| **0.10.5** | Transparent Native canvases can preserve the system backdrop under Liquid Glass controls. | [Composition settings](native-skins.md#window-composition) |
| **0.10.3** | MyGo Liquid Glass for Native panes and local artwork. | [Window composition](native-skins.md#window-composition) |
| **0.10.2** | Native System mode retains focused editors and IME preedit when the host palette changes. | [Software event coverage](verification.md#native-input-continuity) and [Windows Chinese IME](native-live-verification.md#windows-x64-system-mode-preedit-in-v0102). Other input providers and OS dialogs require separate checks. |
| 0.10.1 | Native `dui`, scoped recipes and bindings, virtualized pickers, desktop layouts, [Explorer](explorer.md) and [qualified parts](extensions.md) | The starter modules use release pins. Independent consumers exercise local checkout and published package paths separately. |
| 0.7.2 | Typed desktop entry and separate status label/background roles | The original MIT Native release used MyGo beta.2. Later versions have different license options. |
| 0.7.3 | Default ComboBox scope/density, desktop card, dialog and primary paint, checked package guides and starter sources | Consumer jobs install the candidate React archive and use the candidate Go checkout. The changes remain in the current release. |
| 0.7.4 | MIT FlatWhite, Liquid Glass and Sci-Fi recipes in `ui-native/themes`, Go Presets and React | The standalone Native fixture exercises all three themes without `ui-presets`. Shared desktop appearance data remains GPL. See [license boundaries](../LICENSE.md). |
| 0.8.0 | [Native desktop skins](native-skins.md), typed variants, material fallback and bounded layers | Opt in via `desktop.CompileSkin` and `desktop.FromSkin`. The React archive retains the existing portable recipe API. |
| 0.8.1 | MyGo has eight presets, including Cove and Folio. Standalone Native includes five original recipes. FlatWhite and Liquid Glass automatically apply their desktop styles. React has six recipes. | The [dual licensing option](../LICENSE.md) covers original designs and code. The GPL alternative does not carry the MITNC exclusion. |
| 0.8.2 | Native backdrop values support live opacity updates. Status badges follow the light or dark control surface on transparent windows. `Form.StatusBadge` binds the recipe's status roles. | MyGo offscreen tests cover material updates, status colors, nested themes and high contrast. The host still controls system effects. |
| 0.8.3 | Sci-Fi gains a shared light and dark redesign and a Native skin. | Reload embedded Sci-Fi JSON and use matching styles. The ID and theme counts are unchanged. |
| 0.8.4 | Cove uses a uniform 16 DIP card and window radius. The Native blur material diffuses in-window artwork. | Refresh embedded Cove JSON and clip the host underlay to the window radius. React retains six built-in recipes. |
| 0.9.0 | Eight Native skin documents, composable control sets, typed painting and [offline packages](native-packages.md). | The [Iris example](../packages/ui-native/examples/iris) has no clipboard dependencies. CSS import remains opt-in. Host compositor availability is reported per window. |
| 0.9.1 | Native segmented choices size equal cells for the longest label in either state. | No API changes. Narrow forms still allow labels to wrap. |
| Historical desktop reports | The specific OS, assistive technology, toolkit and version listed in each report | Use these to identify tested combinations. Repeat a live scenario on the target release before making a new platform claim. |

## Entry stability

The project is on 0.x. These tiers guide migration and review. A 1.0 API
freeze has not been declared.

| Tier | Surface | Change policy |
| --- | --- | --- |
| Stable track | Standard inputs, scoped theme lookup, basic portable tokens, named React entries | Keep callers working across patch releases. Document deprecations, replacements and any required migration before removal. |
| Advanced | Data and navigation patterns, `desktop`, `paint`, material descriptors, offline packages, qualified part recipes | Pin matching modules and check the [migration guide](migration-0.10.md) on minor upgrades. Prefer new options and optional interfaces for capabilities. |
| Experimental | Platform work listed below, Explorer automation and its example IDs | APIs and results can change between minors. Review the test evidence for the exact environment. |

The [public API check](verification.md#public-api-review) tracks every tier.

| Scope | React | MyGo Native |
| --- | --- | --- |
| Supported core | `/controls`, `/patterns`, `/theme`, `/dialog`, `/styles/core.css`. CSS, JSON and ESM support required. | Go 1.27.3 or later. `dui`, `controls`, `patterns`, `theme`, `desktop`. Dual-licensed core, no required preset dependency. |
| Supported opt-ins | Metadata, compiled recipes, named CSS and helpers in the [export map](../packages/ui-react/package.json). Desktop select variables require explicit desktop appearance. | `searchtext`, five original recipes in `ui-native/themes`, the mixed `ui-presets/recipes` collection and GPL `ui-presets/recipes/native`. See [license boundaries](../LICENSE.md). |
| Maintained compatibility | Explicit [legacy desktop styles](../design/web-desktop/README.md), CSS markers, saved user skins and historical comparison gallery. | `presets.Imported`, `CSSStyles`, `csscompat` and typed widget appearances for saved user styles. Preserve the original CSS. |
| Experimental | Legacy conversion diagnostics and host transparent-window integration. | Narrator button speech, asynchronous GTK clipboard proxy editing, legacy conversion diagnostics and host-specific system materials. |
| Retired in 0.7.0 | Root import, product pages, `/components/*`, base and wildcard style exports, global loader, `/native-appearance`. | `uikit`, `Preset.Kit()` and showcase-only API. See the [retirement record](library-inventory.md#retirement-status). |

## Platform coverage

| Environment | What is checked | Limit |
| --- | --- | --- |
| React in Chromium | Installed archive, nested scopes, overlays inside dialogs, focus, keyboard and composition events, zoom, RTL, theme changes, reduced motion and contrast checks. | Simulated composition cannot confirm a system IME or screen reader. |
| Windows WebView2 and X11 WebKitGTK | [WebView2 input](webview2-live-acceptance.md) and [WebKitGTK input](webkitgtk-input-acceptance.md) record previous live host scenarios. | Window decorations, system backdrops and shortcut capture belong to the host. |
| Native software renderer | Independent Go controls and desktop consumers, sampled paint, selection, scrolling, focus and action dispatch. | A software image does not measure GPU performance or establish platform accessibility. |
| Windows Native | [Live UI Automation report](native-live-verification.md) covers focus, labels and edits. | **Experimental** The v0.10.0 Narrator follow-up read all labels on Windows 11 ARM64. On Windows Server 2025 x64 it missed the Native edit and buttons despite confirmed keyboard focus. |
| Linux Native | GTK 4.14+ desktop. [Linux report](native-linux-acceptance.md) covers X11/Wayland scenarios including Orca and IBus. | **Experimental** direct single-line AT-SPI editing was probed. The asynchronous clipboard proxy still has a widget-lifetime constraint. Keep it out of production paths. |
| macOS 26 on Apple Silicon and Intel | Verify runs the Native and preset suites, opens Explorer, checks for a visible window after a laid-out frame and renders an older local package. | Automated desktop launch and software PNGs. No VoiceOver, physical IME or compositor fidelity claim. |
| Mobile and SSR | Outside the current desktop matrix. | Verify a real application separately. |

## Fallbacks

* Dialogs and menus prefer authored `opaqueFill`, then `popupFallback`
  and finally an opaque surface. Use `material="opaque"` or
  `kit.WithOpaqueOverlays()` when the host cannot provide a backdrop.
  React also handles missing backdrop CSS support and reduced transparency.
  Native uses the renderer's preference flags. Blur is local to the
  surface. System wallpaper and OS window effects are separate.
* High contrast can replace colors, gradients and shadows with a
  high-contrast palette. Forced colors and reduced motion have
  [renderer-specific coverage](verification.md#scoped-recipe-contrast).
  Supply reduced-motion options on patterns that expose them.
* The schema rejects unsupported combinations at compile time. Cards
  permit a gradient and lack backdrop settings. Dialogs accept glass and
  cannot declare gradients. Native does not combine a window gradient
  with a frosted backdrop. Host slots and specialized desktop parts
  retain the boundaries in the [paint table](components.md#native-desktop-paint-boundaries).
* The library controls editing, navigation, focus and overlays. Host
  permissions, storage, file operations, search policy and release
  recovery are application responsibilities.

## Verification scope

The G0 performance baseline and A22 performance comparison were cancelled
for this round. Older timing samples remain historical. Functional checks
for bounded rows, pagination, cleanup and retained state still run. See
[the spec](specs/general-purpose-multitheme-library.md) and
[current evidence](verification.md#implementation-status).
