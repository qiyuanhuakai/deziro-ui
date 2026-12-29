# Verification

See [current support](support.md) for the versioned evidence boundaries,
[component contracts](components.md) for API coverage and [the starters](../examples)
to try the public packages. Measurements in this file describe past runs.
The matched performance comparison is cancelled for this round.

The [library inventory](library-inventory.md) records public entry points,
migration ownership, current callers and theme sources.

## Native input continuity

Run `go -C packages/ui-native test -count=1 -run '^TestSystem' ./dui`.
The tests compose `ni` at the middle of `ab`, check the same text client,
marked UTF-16 range, preedit string, selection and focus, then commit
`a你b`. They also cover cancellation next to an emoji, a nested fixed scope,
an open dialog, a searchable picker, text scaling and contrast. Settled
renderings are compared against fixed light and dark controls from the
same software renderer. The independent preset consumer repeats the
middle-caret check for all eight presets in both directions.

These tests inject MyGo input events. The [Windows input fixture](native-live-verification.md#windows-x64-system-mode-preedit-in-v0102)
records the separate on-device check and how to repeat it.

## Public API review

`pnpm run verify:api` compares public Go types, fields, methods, constants and
interfaces with [the Native baseline](../scripts/api/native.json). It follows
public aliases even when the underlying type is internal. It also emits
declarations in memory, follows TypeScript re-exports and local type imports
from the public export map and checks the [React baseline](../scripts/api/react.json).
The diff includes intentional additions and signature spelling changes. Review
each change before running `pnpm run verify:api --write`. Commit the reviewed
diff with migration notes and consumer tests. Adding a method to an interface
such as `desktop.Styles` can break callers that implement it.

## Desktop checks for 0.10

Windows and Linux run the API checks, required tests, screenshot comparisons,
an interactive Explorer launch and independent consumers. Two macOS 26 jobs
run both Go suites and start a real Explorer window. Their artifacts include
OS and module information and separate software captures of the Explorer and a
v0.9.1 bundle. A release requires the four desktop jobs to pass on the same
source and attempt. Only the Linux and Windows jobs produce React archives.
See [the workflow](../.github/workflows/verify.yml) and the verification run
referenced in each release receipt. Narrator is a separate opt-in published-module check.

The Native suite checks all eight themes and both palettes, including the
320 × 200 selection regression, committed selection and End navigation,
long lists with disabled rows, inherited control dimensions, retained input
state, third-party paint and accessibility metadata. The independent consumer
also builds the README window and mixer. The [older package fixture](../packages/ui-native/themefile/testdata/README.md)
exercises loading and repacking across releases.

Run the legacy profile with Go 1.27.3, Node and the pinned pnpm version.

```sh
pnpm install --frozen-lockfile
pnpm exec playwright install chromium
pnpm run verify:legacy
```

The hosted Ubuntu job installs Chromium's system dependencies and the
`fonts-noto-core` and `fonts-noto-mono` packages. Install the same fonts
for local screenshot comparisons. Set `PLAYWRIGHT_CHROMIUM_CHANNEL` to
use an installed Chrome or Edge. Set `DEZIRO_GO` to select a Go executable
outside PATH.

The [required test inventory](../scripts/required-tests.json) names the Go
and Node tests checked by each profile. Both reject missing required results,
skipped tests and empty runs. Packages without test files are excluded.

The [catalog check](../scripts/verify-catalog.mjs) opens the neutral showcase,
checks both starter instructions and filters by React and Go names. It
compares rendered Field and ComboBox dimensions, typography and colors
for all six built-ins plus Harbor in both modes and densities. It saves a
book in compact dark Sci-Fi at a narrow width and visits the migration gallery. Run `pnpm dev` to try it locally.

The legacy profile builds React, type-checks the showcase, checks the
generated tokens and tests both Go modules. Its [fixture list](../scripts/verify-legacy.mjs)
covers 30 components in FlatWhite light and dark. Each mode has 76 states.

| Group | Coverage |
| --- | --- |
| Navigation and search | Header, clipboard, character and tag searches, tag actions, suggestions and history |
| Settings | Switch, field, expandable section, navigation rail, choices and shortcuts |
| Privacy and updates | Rules, detection, update details and actions |
| Appearance and tools | Theme management, background, capture actions, engines and renderer |
| Other actions | Data, removal, footer, disclosure and scroll to top |

For the extended release comparison run `pnpm run verify:legacy --all-themes`.
This checks 1,080 cases across 35 components, six themes and two modes.
It expands the original set with OCR, preview toolbar, emoji tabs, grid and
character panel. The comparison uses the same thresholds in both profiles.

The six-theme check in the default profile also runs 156 comparisons of shortcut binding, privacy cards,
choices and capture commands, including 26 FlatWhite cases from the first pass.
All comparisons require the React browser and the Native gallery.
The check rejects an empty or incomplete plan, duplicate cases and
missing results. Update the expected count with any intentional changes
to the set of required scenarios.
The script prints the location of the PNGs and machine-readable comparison
report. The native input is the compiled gallery from the current checkout.

## Initial Windows baseline

The profile ran with Go 1.27.3, Node 22.23.5, pnpm 11.0.9 and the installed
Chromium browser channel. All 12 comparisons passed. These are one warm-run
wall-clock timings for the verification commands.

| Check | Time |
| --- | ---: |
| Type check | 6.3 s |
| React build | 6.2 s |
| Token generation check | 0.7 s |
| Native module tests | 4.4 s |
| Preset module tests | 3.0 s |
| Gallery build | 2.1 s |
| Browser and gallery comparisons | 8.5 s |

These historical timings measure verification commands. Runtime baselines
and matched performance measurements are outside the current acceptance
scope. For the scope decision see [§12](specs/general-purpose-multitheme-library.md#12-验收范围调整).

## Independent consumers

The [guide check](../scripts/guide-examples.mjs) extracts the React TSX
examples from the installed README and the repository guide. It resolves
public imports including CSS, checks runtime component names against the
[contract table](components.md) and compiles the examples alongside the
independent application. React values must be listed in the matching
entry column. The Go consumer also compiles each listed selector with
its documented receiver. The Go check compiles the Native README examples
in the standalone Native consumer. Both include the author guide and its minimal JSON.

The [starter check](../scripts/verify-starters.mjs) verifies the two
compiled copies of Harbor before staging their source files. The candidate
browser and Native tests enter a book title, change mode, add the book,
reorder entries and cancel or confirm clearing the list. To run the
released 0.10.3 versions use the [individual starter instructions](../examples).

### Component paint in the current source

* [Native](../scripts/fixtures/native-controls/desktop.go) compares
  Switchyard with a compiled variant that changes component roles while
  retaining the palette. It samples card fills, gradients, corners,
  selected and compact cards, information and choice cards, three dialog
  layouts, a two-color backdrop and the opaque fallback. It exercises
  safe focus, live busy guards, reduced transparency and high contrast.
  A separate loop finds actual submit glyphs and samples their backgrounds
  in six themes × two modes × three active states. The Windows and Ubuntu (WSL)
  software runs measured a minimum sampled ratio of 4.70:1. It covers
  these samples only.
* [React](../scripts/verify-react-scopes.mjs) nests the default ComboBox
  inside a desktop preset. It compares the result to Field before and
  after a density change, checks disabled, invalid and option paint, and
  changes mode with a filtered menu open. The desktop control beside it
  keeps the explicit preset appearance.

Run `pnpm run verify:consumers` after the React build. It compiles and runs
separate Go consumers for original dual-licensed recipes, core controls, preset recipes
and saved CSS. The [originals fixture](../scripts/fixtures/native-controls/originals.go)
uses only `ui-native`, checks the author and license, exercises all five
themes in both modes, and rejects upstream IDs. The controls fixture also
tests external JSON from all eight presets. Both dependency graphs exclude
the GPL preset module.
The React fixture installs a locally packed archive, checks the exported
TypeScript declarations and edits a project form in a browser. It also checks
the existing input export and confirms the core stylesheet leaves the host's
body margins alone.

The initial Go fixtures, packed React form and legacy profile passed in the
[Windows and Linux workflow](https://github.com/qiyuanhuakai/deziro-ui/actions/runs/47275116005).

## Release package verification

The read-only CI jobs retain the React archive installed by each isolated
consumer and a receipt with the checkout SHA, byte count and SHA-256. Use a
clean candidate checkout to produce a retained archive. The version below is
read from the candidate's package manifest.

```sh
pnpm run verify:consumers --retain /path/to/verified-react
version="v$(node -p "require('./packages/ui-react/package.json').version")"
source="$(git rev-parse HEAD)"
pnpm run verify:release-identity "$version" "$source" /path/to/verified-react
```

The identity check verifies the source, the React version, the preset module's
Native dependency, the retained archive and its file list. Existing matching
tags are reported alongside missing tags. A same-name tag at another
commit fails, including annotated tags. After all three tags are available,
repeat the command with `--require-tags`.

Run the same React fixture against the downloaded asset and the Native fixtures
from fresh modules after the tags have propagated. Verify the downloaded
archive's SHA-256 against the retained receipt before running its fixture.

```sh
pnpm run verify:react-consumer --archive "/path/to/downloaded-react.tgz"
pnpm run verify:native-consumers --published "$version"
```

The second command resolves the declared module versions without replacements
or a Go workspace. It runs separate standalone controls and GPL presets consumers and
verifies their module graphs. The local candidate profile resolves both
modules to the candidate checkout.

### Release workflow

Prepare the React package version, toolchain, presets requirement, checkout
workspace, starter and fixture pins in one candidate. Run `pnpm run verify:versions`
to catch stale references and check Go sums. The WebView2 lock must match the
Linux React tgz's SHA-512 integrity. The published packages contain no Go
replacement directives. The checkout uses `packages/go.work` for testing both
Go modules before the tags exist.

When this source enters the default branch, wait for the **Verify** push run.
Select an attempt where all four desktop jobs and their required steps passed. A PR's synthetic merge checkout produces development evidence
with its own identity.

Dispatch **Release library** on the default branch with the version (including
`v`), source SHA, Verify run ID and attempt number. The workflow checks
ancestry and confirms the candidate uses the triggering branch's workflow files.
It reads the Linux and Windows jobs' immutable archives by artifact ID and verifies their
GitHub digests. The Ubuntu tgz is the upload input. The version, source,
Verify attempt, package file list and checksums are frozen in
`release-candidate.json`.

The workflow pushes missing tags atomically and rechecks all three peeled
commits. It downloads both Go versions into a clean module cache, then runs
the independent consumers. Publishing uses a draft and authenticated byte
readback of its tgz and receipt. Finally it reads both assets from the public
URLs and installs the public tgz into the React consumer. The release
verification artifact records the Release and asset IDs and public result.

For interrupted publication, reuse the same source, version and Verify
attempt while the original artifacts are retained. Matching tags and
validated assets are reused. Conflicting identities, expired verification
artifacts or altered contents cause a failure before publication. A failure
after the Release becomes public can also be checked without publishing again.
Dispatch **Release library** with `operation=verify-public`, the original
version and source SHA, and the original publication run ID and attempt.
The read-only job verifies the frozen archive against the original Actions
artifact digest, checks all three published tags, and compares the public
release and asset IDs and downloaded bytes with the original publication
receipt. If GitHub restricts anonymous access to release metadata with HTTP
403 or 429, the job retries only that metadata request with its read token.
Both assets are still downloaded without credentials and the React consumer
runs from the original source checkout. The new
`library-public-readback-<attempt>` artifact contains the resulting receipt
and the original publication's identity.

## Scoped theme trial

The packed React fixture uses the `/theme` and `/controls` entries with the
core stylesheet. The desktop shell stylesheet is an explicit opt-in for a
single workspace. The fixture checks host style isolation, independent sibling
accents, nested theme, direction and motion, and a second React root.
It sends pointer and keyboard input to a Select and a Menu inside a modal,
verifies Escape and focus restoration, and moves an open popup with its
scrolling anchor. It removes a scope while a popup is open and checks that
its top-layer element is detached. Chromium input events exercise retaining
the caret, text selection and an active IME composition across palette changes.

The independent Native fixture uses `Kit.Scope` with nested and sibling
palettes. It changes a palette while editing and opens a deferred dialog
using `Kit.Capture`. The fixture checks the opening and host palettes,
dispatches a pointer action inside the dialog, and tests Escape and focus
restoration. MyGo's tester also keeps a composition active across a palette
change and commits the text at the previous caret.

Expanded primitive coverage and live desktop accessibility remain under the
[architecture specification](specs/general-purpose-multitheme-library.md).

## Author recipe trial

The [author schema](../design/theme-author.schema.json) and
[Switchyard fixture](../scripts/fixtures/theme-author/switchyard.json) exercise
a shared recipe in separate React and Native consumers.

```sh
node scripts/compile-theme.mjs scripts/fixtures/theme-author/switchyard.json switchyard.compiled.json
node scripts/compile-theme.mjs scripts/fixtures/theme-author/switchyard.json switchyard.compiled.json --check
```

The compiler resolves typed token references after applying the light or dark
overrides. Lengths use `dip` in the author file. Paint recipes name color roles.
Focus uses a separate role so an invalid field can retain both the error
border and the focus ring. Invalid source produces an error before replacing
the previous compiled file.

Both consumers use the same normalized data. The React core stylesheet renders
local control styles from the mode passed to `ThemeRoot`.
Native calls `controls.ReadCompiledTheme` and selects the mode with `Kit`.
The host can replace its current theme after successful compilation or
validation. Ajv is a development dependency of the compiler. The packaged
React and Go consumers use the generated data without invoking it.

The browser fixture checks the default, hovered, pressed and disabled button,
the invalid focused field, and light/dark differences in geometry and color.
It also opens a themed modal and its choice popup, checks card and choice
colors, and switches a translucent modal to its opaque fallback. The Native
fixture reads the JSON independently and samples the rendered button, field,
card and dialog. It uses the authored menu inside that dialog and checks
dismissal, action delivery and focus restoration. Compiler checks cover incompatible versions,
invalid types and units, unknown and cyclic references, deterministic output,
and preservation of the preceding artifact after a rejected edit.

The dark recipe exercises localized backdrop blur in both renderers. A caller
can opt into the author-supplied opaque popup color with React's
`material="opaque"` or Native's `Kit.WithOpaqueOverlays()`. The Web stylesheet
also applies that color when backdrop filtering is unavailable or when the
browser reports reduced transparency.

The [Plain fixture](../scripts/fixtures/theme-author/plain.json) adds a flat,
opaque sample with zero radius and border. Both renderers consume its authored
control height, inline padding and font size. The packed browser fixture
checks compact dimensions and the visible focus indicator in forced-colors
mode. The Native fixture checks the flat card edge and opaque modal.

The trial covers six component families across flat, framed and translucent
examples. The two packages share six built-in recipes in light and dark. Native additionally offers Cove and Folio.
The browser checks the Retro shadow states and distinct Mica and Acrylic
filters. Native pixel tests verify Retro's shadow offsets and both dark
blurred backdrops, including the opaque fallback.
Both consumers exercise tab selection and the tab recipe in each built-in
theme and mode. The independent Switchyard recipe also exercises hover,
press and disabled paint separately from the surrounding buttons.
See the [theme recipes and remaining migration work](legacy-theme-migration.md).

### Scoped recipe contrast

The source candidate's packed Chromium consumer checks 136 combinations across six themes and
two modes. It covers primary-button text at rest, on hover and when pressed,
field values, the keyboard focus outline against the adjoining card paint,
dialog titles, selected and unselected tabs and choices, window surfaces, and
Liquid Glass's translucent and opaque materials over the opposite canvas color.
For translucent or gradient paint,
it samples the rendered background with the text hidden and uses the computed
text color. It compares ordinary text and field focus against 4.5:1 and 3:1
respectively, without rounding before the comparison.
[Text contrast](https://www.w3.org/WAI/WCAG22/Understanding/contrast-minimum.html) ·
[Non-text contrast](https://www.w3.org/WAI/WCAG22/Understanding/non-text-contrast.html)

FlatWhite's scoped primary button now uses dark ink on its established blue
fill. The dark fill retains translucency at alpha 240/255. The Native
consumer separately checks the painted ink and the default and hover fills
for the FlatWhite and Liquid Glass primary buttons in both modes. The
Chromium samples cover the authored test canvases and do not represent all
wallpapers or assistive technologies.
The candidate's Liquid Glass automatic material meets 7.68:1 in light mode
over black and 7.87:1 in dark mode over white. The translucent dialog keeps
its 0.8-DIP backdrop blur. The v0.6.1 published fixture reported those
automatic-material canvases as diagnostics. The candidate applies its 4.5:1
assertion to both automatic and opaque modes.

The source candidate's Native tester renders all twelve built-in window
surfaces from the embedded preset recipes. It checks the Sci-Fi gradient,
the authored opaque fills, and live transparency and high-contrast changes
while an edited input keeps focus and the neighboring surface keeps its color.
Actual OS preferences and assistive technologies have their platform coverage
documented in the renderer matrix below.

The independent packed React fixture checks the rendered weight and line
height of actions, tabs, field values, menu choices and dialog titles in all
twelve theme modes. Native tests compare rendered button glyphs and multiline
dialog heights. Separate Native fixtures show that a reduced-motion ring or
picker row settles on its next frame while an adjacent pattern still animates,
and that changing the OS preference settles both.

### Reflow under document zoom

The packed Project Export example uses a 640-pixel viewport at 200% CSS
document zoom, an RTL dialog, and long Chinese and English labels. The
field and its labels reflow within the dialog. The dialog body scrolls
to the export action, and the choice popup stays inside the viewport.
The test selects a long option, exports the chosen format and verifies that
closing the dialog restores focus to its opener.

Popup placement converts measured rectangles and pointer positions to the
popup's CSS coordinate space. The WebKitGTK replay exercises the same form
on a browser that exposes the computed CSS zoom property alone.
[CSSOM View effective zoom](https://drafts.csswg.org/cssom-view/#dom-element-currentcsszoom)

The [legacy CSS review](legacy-theme-migration.md) has an independent
React and Go consumer fixture. It verifies depth of inheritance, separate
light/dark colors, an alpha color, inherited layout metrics and the Card
fill. The command tests diagnose unsupported selectors and CSS values and
preserve the original export, authored base and prior review.

### Host interface font override

The React package fixture applies and removes an interface font override from
a scoped button and field. The independent Go controls fixture verifies that
the override remains in its scope, preserves the original recipe and can be
cleared. Windows and Ubuntu passed both verification profiles at
`95be030f`. The retained React archives contain identical files across
the two jobs. [Host font verification run](https://github.com/qiyuanhuakai/deziro-ui/actions/runs/47730960620)

### Monospace role

The six built-in themes and the independent Switchyard recipe have a separate
monospace font stack. The packed React consumer verifies that changing either
host font leaves the other role in place, clearing an override restores the
recipe, and a recipe without a monospace stack uses the generic fallback.
The independent Go consumer exercises mode-specific stacks, host overrides
and malformed inputs. Both Windows and Ubuntu passed on the first attempt.
[Monospace verification](https://github.com/qiyuanhuakai/deziro-ui/actions/runs/47735608349)

## Implementation status

For the current library scope G0–G7 are covered by the entries below,
the [paint checks](#component-paint-in-the-current-source) and the
[support matrix](support.md). The distinct product controller and draft
recovery work belongs to DezirClip. A22 is cancelled. New source changes
are candidates until published and read back.

The original scoped source `51fd991` passed both profiles on Windows and
Ubuntu. Earlier release receipts below refer to their own immutable tags and
assets. See the [v0.7 migration guide](migration-0.7.md) for current APIs.
[Original scoped verification](https://github.com/qiyuanhuakai/deziro-ui/actions/runs/47405376813)

| Stage | Evidence and remaining scope |
| --- | --- |
| G0 | The inventory maps legacy owners. Matched performance baselines are outside this round. The legacy profile builds both renderers and checks 152 FlatWhite scenarios and 156 cross-theme cases, including 26 shared scenarios. |
| G1 | Independent React and standalone Native consumers and the GPL presets consumer pass. The published-package check requires exact Go versions without replacements. The Native starter pins v0.10.3. [Native migration](mygo-native-migration.md) |
| G2 | The independent consumers cover sibling and nested themes, popup scope, cleanup and logical scroll position. Actual Native, WebView2 and WebKitGTK windows retain field focus during live composition and theme changes. [Native Windows](native-live-verification.md) · [Native Linux](native-linux-acceptance.md) · [WebView2](webview2-live-acceptance.md) · [WebKitGTK](webkitgtk-input-acceptance.md) |
| G3 | Live Windows UI Automation and Linux AT-SPI cover focus, text and checked controls. The published Native v0.6.2 passed Orca synthesis on pure GNOME Wayland and IBus candidate display, composition and commit on Sway. Windows x64 Narrator read the Native title and edit label. In the same-session button comparison it read the stock Windows button and omitted both Native buttons despite their UIA focus notifications. A GTK4 probe verified direct AT-SPI edits for a single-line widget proxy. Safe deployment requires resolving the GTK asynchronous clipboard operation's widget lifetime. [Native Windows](native-live-verification.md) · [Native Linux](native-linux-acceptance.md) |
| G4 | The [author workflow](authoring.md) and [Harbor source](../examples/harbor.json) exercise the v1 compiler. Six packaged light/dark recipes and separate author examples work in both renderers. Two additional Native presets exercise the [skin API](native-skins.md). The legacy CSS review preserves the source and reports unsupported rules. The source candidate adds scoped window paint, component text and notification roles, capability fallbacks, and per-instance and desktop motion settings for Native library patterns. The product owns page layout and saved stylesheet effects. [Font verification run](https://github.com/qiyuanhuakai/deziro-ui/actions/runs/47729790732) · [Consumer evidence](g7-consumer-acceptance.md#authored-desktop-notification-paint) |
| G5 | The [portable desktop paths](components.md#native-desktop-paint-boundaries) and scoped ComboBox are tested through installed consumers. [DezirClip 4331dc44](g7-consumer-acceptance.md#transition-to-v070) migrated the remaining page styles and restricts SDK imports in CI. |
| G6 | Two runnable [starters](../examples) and compiled guide samples supplement the fixtures. Verify builds the candidate, checks the installed archive and three Go dependency graphs, then retains the exact React archive. The publication workflow verifies immutable tags, downloaded assets and externally resolved Go modules. [Release checks](#release-package-verification) |
| G7 | The v0.5 and v0.6 migration guides, [consumer migration](library-inventory.md#retirement-status) and [breaking changes](migration-0.7.md) document retirement in v0.7.0. The gallery and 57 historical Native tests remain in verification. Native Narrator button announcements and asynchronous GTK clipboard proxy edits are experimental. The performance measurements below belong to earlier versions. |

The v0.6.1 readback passed in the hosted Ubuntu 24.04 job on its first attempt
and locally on Windows with Edge. Both ran against the original source
checkout and recovered publication artifact `16048030332`. They verified
release `472060196`, both asset IDs and the anonymous downloads against the
frozen bytes. The public archive passed external installation, type checking,
production build and browser interactions. The hosted job uploaded its
receipt as Actions artifact `16061701718`. [Hosted readback](https://github.com/qiyuanhuakai/deziro-ui/actions/runs/47823760910) · [Readback receipt](https://github.com/qiyuanhuakai/deziro-ui/actions/runs/47823760910/artifacts/16061701718)

### Renderer capabilities exercised for v0.5.0

| Capability | React | MyGo Native |
| --- | --- | --- |
| Local palettes and overlays | The packaged Chromium consumer exercises nested and sibling scopes, anchored menus, dialogs and cleanup. | The standalone consumer exercises nested and sibling scopes and deferred overlays with MyGo's tester. |
| Blur within a component | The scoped material uses backdrop filtering when available. The host can choose opaque; reduced transparency and unsupported filters also use the opaque color. | Pixel tests exercise in-window blur and opaque paint. The host can choose `Kit.WithOpaqueOverlays()`. |
| Transparent windows and system backdrop | The host owns the native window material. The browser fixture exercises in-document overlays. | The host owns the native window material. The tester and software gallery exercise in-window painting. |
| Keyboard, input and assistive technology | Chromium covers keyboard interaction and synthetic composition. Windows WebView2 and X11 WebKitGTK product checks are listed by scenario below. | MyGo's tester covers interactions and composition. The backup form has system accessibility checks on Windows and X11. Screen-reader navigation and live IME are pending. |
| Forced colors and motion | Browser fixtures exercise forced colors and scope motion. | A scoped reduced-motion policy and system forced-color acceptance are pending. |

The two independent package jobs run on Ubuntu and Windows. Use the release's
`release-candidate.json` to identify the exact jobs and package bytes. The
separate live product reports identify their desktop sessions. Performance acceptance was cancelled for this round.

### v0.5.0 package and list measurements

The public React tgz contains 414 files and is 272,620 bytes. The v0.4.1
tarball was 202,156 bytes. Both include source and built assets. The
independent Go consumer resolves 200 dependency packages with MIT controls
and 217 with compatibility UI and GPL presets on Linux. The Windows
candidate resolves 203 and 219 respectively. These measurements cover
distribution inputs.

The independent Native list fixture built 28 rows and visited 36 keys
during its scroll check for both 2,000 and 100,000 files on Linux and Windows.
Building the caller's index for 100,000 files took 297 microseconds on
Linux and 1.05 milliseconds on Windows in the default-branch runs. The
fixture reports indexing separately from row rendering and has no
wall-clock performance threshold.

[Default-branch job evidence](https://github.com/qiyuanhuakai/deziro-ui/actions/runs/47746123402) · [Public package receipt](https://github.com/qiyuanhuakai/deziro-ui/releases/download/v0.5.0/release-candidate.json)

## Appearance choices

The packed blueprint application changes its paper size with the keyboard,
updates the pressed state, and keeps the unavailable size disabled.
DezirClip uses the same entry for built-in themes, imported themes,
color mode and language. The product checks include a real X11 theme
import with a native file dialog and a private Windows Service test.
Both retained platform archives contain the same files. The Linux archive
also passed a fresh install and browser run in the independent app.
[Packed consumer Verify](https://github.com/qiyuanhuakai/deziro-ui/actions/runs/47663712722)
· [Product appearance verification](https://github.com/qiyuanhuakai/dezirclip/blob/26ad8100617951bed1eda1228b0e4e6ce06ccac6/docs/architecture-remaining-work.md#g5-tauri-主题管理与背景选择)

## Status actions

The packed blueprint application moves from an idle message to a queued
message using the keyboard action in the leading slot. DezirClip uses
the same message layout for privacy status and foreground clipboard import.
Its main window and Quick Paste privacy actions update a real Host on
Windows WebView2 and X11 WebKitGTK. A private Weston session also saved
synthetic clipboard text through the foreground import button and confirmed
the stored row.
[Packed consumer Verify](https://github.com/qiyuanhuakai/deziro-ui/actions/runs/47661311685)
· [Product status and import verification](https://github.com/qiyuanhuakai/dezirclip/blob/301da833be9e3668efad967484795c90d2a94199/docs/architecture-remaining-work.md#g5-隐私状态与剪贴板导入)

The packed blueprint application exercises `ToastStack` and
`ProgressToastStack` with a live update, named progress value and keyboard
dismissal without moving focus when notices appear. The DezirClip main
window uses these entries across the six built-in light and dark themes.
Its event bridge was exercised in Windows WebView2, X11 WebKitGTK and
private Sway. The custom CSS route was checked in WebView2.
[Packed consumer Verify](https://github.com/qiyuanhuakai/deziro-ui/actions/runs/47659357184)
· [Product notification verification](https://github.com/qiyuanhuakai/dezirclip/blob/d61dae5b63e2762f2eb18ba35cecd00a30bb76b2/docs/architecture-remaining-work.md#g5-tauri-主窗口通知的局部主题)

React and Native expose `StatusActions` in their public patterns. The caller
supplies the status text, its positive state and any actions. The independent
file-index fixtures verify that the action updates the status and becomes
disabled when it completes. The React fixture also checks wrapping and
keyboard activation. Existing CLI settings exports remain available during
the migration period.

## Field semantics

The public React Field and the compatibility backup input share label, help
and error associations. The packed consumer exercises native label focus,
read-only selection, disabled input, clearing errors and retaining IME
composition across a theme update.

The Native labeled field and backup input use MyGo's description and error
relations. A real DezirClip MyGo window on X11 reported the password role,
invalid state and the exact error target over AT-SPI after an encrypted backup
was selected and submitted with an empty password. The product browser smoke
also exercises the read-only export path and masked password validation.
On Windows x64, UI Automation read the password edit's validation state and
the error through `FullDescription` and `ControllerFor`. The provider supplied
the edit's name and returned an empty `LabeledBy` relation. The same run
verified the read-only backup file fields in import and export. System
screen-reader navigation and live native IME are pending.
[DezirClip verification](https://github.com/qiyuanhuakai/dezirclip/blob/460a5349eaee4edc07064938ae426effc5ee7656/docs/architecture-remaining-work.md#g3-表单字段)

## Slider semantics

React exposes `Slider` from `@deziro/ui-react/controls`. It accepts a
controlled value and native range props. Give it a label and provide
`aria-valuetext` when a unit or description is needed. Native exposes
`controls.Kit.Slider` and accepts a bound value with a label, minimum,
maximum, optional step and disabled state. Its `Value` method supplies
formatted text to the platform accessibility tree.

Independent consumers check RTL arrow stepping, both range endpoints,
formatted values and disabled state. The Native settings fixture checks
the painted fill at each end in both directions. The compatibility
settings controls use the same input behavior and their existing theme styles.

In a horizontal RTL slider, Left increases the value and Right decreases it
in both WebView2 and WebKitGTK. The shared React control handles these keys
after the caller's `onKeyDown`. A prevented key leaves the value alone.
The browser still handles the other keys and pointer gestures.

## Shared modal lifecycle

The scoped React Dialog and the compatibility Confirm, Tag and Backup
components share the same modal lifecycle. The initial focus still belongs to
each layout. Escape and backdrop cancellation respect the busy state and
the surface's dismissal policy. Closing uses native focus restoration with a
fallback for an opener that is still mounted. The confirmation names its
title and message and starts with focus on Cancel.

The scoped and compatibility Native dialogs use the same MyGo modal entry.
The independent consumers exercise busy cancellation, dialog dismissal,
action delivery, and returning focus to the original trigger.

The Windows and Ubuntu verification used library source `1644fe3`.
DezirClip built the same Tauri source with v0.4.1 and the packed React
candidate. In Liquid Glass light on X11, the real Escape key dismissed all
three candidate dialogs and restored trigger focus. The sampled confirmation
was two pixels wider with the candidate, and its other recorded appearance
properties and both backup measurements matched. [Packed verification](https://github.com/qiyuanhuakai/deziro-ui/actions/runs/47314063593)

## Scoped menu and context menu

Each renderer uses the same themed menu implementation for button and
context-menu entry points. The independent consumers exercise three menu
levels, disabled items, action delivery, keyboard return to the parent
item, final focus restoration, and a menu inside a modal.

The packed React fixture also exercises a narrow RTL viewport with the
parent and child visible side by side, pointer selection and outside
dismissal. WebKitGTK 2.52.6 was checked in a private X11 window with
actual X11 input, covering a three-level RTL menu in a modal and a
right-click action in a submenu. The package used for that local check
had SHA-256 `8f569b70c862b8707d7d655acf44f6ca8f05963fb7807316bb0eb00e58e92e69`.
The Native consumer runs MyGo's input tester and also uses right-click and
Shift+F10. System assistive technology and deployment of the scoped
menus in DezirClip are separate remaining checks.

## Dialog views and actions

`DialogView` from `@deziro/ui-react/dialog` or `@deziro/ui-react/controls`
uses the same modal behavior as `Dialog`. Supply the returned heading ID on
the visible title. The caller chooses the layout, controls whether the view
is mounted, and can opt into backdrop dismissal. `DialogActions` provides
cancel and confirm buttons with shared busy handling and optional native form
submission. The application's callbacks retain validation and write ownership.

The packed file revision example verifies initial focus, Enter submission,
disabled actions and Escape while saving, and focus restoration when saving
finishes. The compatibility backup, tag editor, and confirmation exports
also use these primitives and retain their original theme classes.

Native exposes `controls.DialogView` and `controls.DialogActions`. Use
`RequestDialogFocus` when a caller-rendered form needs a specific initial
field. It queues focus after MyGo has recorded the element that opened the
overlay. The file confirmation fixture verifies that Cancel receives initial
focus, a disabled Confirm cannot run, a busy modal stays open, and closing
returns focus to the opener. The compatibility Kit uses the same controls to
render its editor, confirmation and scrollable dialog styles.

For an action that stays in its own row, use `InlineConfirmation` from
`@deziro/ui-react/patterns` or Native `controls`. The caller owns the open
state, request and eventual write. The control names the confirmation and
its consequence, moves focus to Cancel, and returns focus to the trigger
when the focused confirmation is canceled. Independent saved-filter
fixtures verify keyboard cancellation while neighboring controls stay active.

## Viewer toolbars

The React `patterns` entry exports `ViewerToolbar`, `ViewerAction`,
`ViewerPercentage` and `ViewerMagnification` with their public types.
Import `styles/core.css` for the toolbar's layout and controls. Supply the
viewer title and its actions. The product owns the current values, writes
and any native window operations. The optional magnification controls wrap
to their own row in narrow viewports. The packed Blueprint fixture uses
the toolbar outside a desktop shell and verifies keyboard actions, slider
value text, fit, actual size and the narrow layout.

The Native kit exposes `ViewerToolbar` with caller-owned actions, an optional
percentage and optional magnification. The magnification callback receives
zero for fit or a numeric scale for actual size and proportional zoom.
Testing covers arbitrary actions and zoom at two widths. The legacy preview
toolbar exports compose the same controls.

## Row selection and batch actions

React exports `SelectableRow` and `BatchToolbar` through `patterns`.
Supply a labeled, controlled selection and caller-owned actions. The
checkbox and row both request a selection change, and the preview content
is inert while selection is active. Disabled rows cannot submit a change.
The toolbar announces the selection count.

Native exposes `controls.SelectableRow` and `controls.BatchToolbar`.
Use the optional navigation callback to move the parent list while keeping
selection in the caller. In a selectable row, render the content preview
with non-interactive controls. The themed Kit uses these controls in its
existing tag surfaces. Independent proof-archive fixtures cover the
individual checkbox, row target, selection count and batch action.

## Native switch groups and resizable fields

Use `controls.SwitchGroup` to render independent switches with a shared
accessible group label. Give each option a stable ID and a visible label.
The caller owns the checked values and can disable a single option or the
whole group. The appearance hooks let a theme draw the same controls.
The independent project settings fixture verifies keyboard activation,
checked state and disabled options.

`controls.Kit.ResizableTextArea` combines the shared field with a vertical
pointer grip. Its height stays local while the field is mounted. The caller
owns the text, validation and persistence. The project notes fixture
verifies a multi-step drag, minimum height, height restoration after a
canceled gesture and editing after resizing.

## Tabs and disclosure

React exports `Tabs`, `Disclosure` and the unstyled `DisclosureView` from
`@deziro/ui-react/controls`. `DisclosureView` lets callers render their own
trigger using the supplied button props, and owns the panel relationship,
hidden state and focus restoration.
Native exposes the corresponding methods on `controls.Kit` and
`controls.DisclosureView` for a custom trigger with caller-owned state.
The file details fixture verifies a pending toggle request, disabled state,
panel association and focus restoration on collapse. Use unique,
nonempty tab IDs. Arrow keys, Home and End move tab focus, and Enter or Space
activates the focused tab. React can opt into automatic arrow activation
and a vertical tab list. Native callbacks run on the render thread once per
activation, so callers schedule any I/O outside the draw.

The React control keeps supplied panel contents mounted. A caller can supply
content only for its active panel when the content is expensive. The Native
control draws the active panel, so persist any editable application data in
the caller. Both consumers verify selected and expanded states, disabled tab
handling, controls-to-panel relationships, and focus restoration when the
caller hides focused content. The packed browser fixture also checks RTL,
vertical navigation, distinct IDs and a long Chinese label. The Native
fixture reads MyGo's accessibility tree. System screen readers remain a
separate check. [Tabs pattern](https://www.w3.org/WAI/ARIA/apg/patterns/tabs/) ·
[Disclosure pattern](https://www.w3.org/WAI/ARIA/apg/patterns/disclosure/)

## Virtual lists

Use `VirtualList` from `@deziro/ui-react/patterns` or
`patterns.VirtualList` on Native. The caller provides unique stable item
keys and owns the items, selection, and any imperative reveal. React reuses
Virtuoso and Native reuses MyGo's `ui.List` with its built-in overscan.
[Virtuoso API](https://virtuoso.dev/react-virtuoso/api-reference/virtuoso/)

Each ready page key can request once as the loaded range reaches its end.
Use a new key when the collection or cursor changes. The caller runs the
request, decides whether its result is current, and reports loading or
failure. Failure enables an explicit retry. The caller loads the initial page.
Native callers supply the status view and keep I/O outside the draw.
The compatibility list adapters keep the existing clipboard appearance.

The independent file-shelf fixtures use 2,000 and 100,000 items. A fixed
Web viewport retained 13 mounted rows and invoked 13 row renderers for a
280 CSS pixel scroll at both sizes. The Native scroll of 56 DIPs
built 28 rows and visited 36 keys at both sizes. Caller data initialization
is timed separately by each fixture. The tests verify that changing logical
selection does not move the viewport, a failed page can be retried, and an
advanced cursor can request again even if the visible row count stays the
same. The Native fixture also verifies its first visible item across uneven
height changes and removal. Removing the first visible item exposes the next
item in its place. For a geometry change within the same collection, advance
`VirtualListOptions.LayoutKey` to align the first visible item with the top of
the viewport. This handles cases where the previous offset would exceed the
new row height. Calling `Reset` still takes precedence.

React detects changes to a `ThemeRoot`'s layout and accepts `layoutKey` for
caller-owned row sizing. The viewport retains the first visible row and its
visible fraction while Virtuoso settles its measurements. A further layout
change during restoration uses the same anchor. Wheel, pointer and keyboard
input inside the list and explicit scroll commands through its handle end the
restoration. The packed file shelf verifies unchanged pixel offsets for color
changes, stable anchors across density and uneven row sizes, the next visible
item after removal, and the priority of an explicit scroll.
Pass `visible={false}` when an ancestor takes the mounted list out of layout.
The list records its reading position before hiding and restores it when shown,
including when sizing changes while hidden. When the list's contents move,
it resolves the recorded item by its key before falling back to its old slot.

## Radial actions

The React `RadialMenu` from `@deziro/ui-react/patterns` and the Native
`patterns.RadialMenu` render two bands of labeled sectors. The caller supplies fixed
slot counts where empty sectors should preserve positions. They support a
full ring and left, right and top half-rings. The clipped geometry defines
the interactive areas, including the inactive center. Empty slots have no
action or accessible button. A scope gives the Web pattern its palette,
and Native uses the enclosing palette and the supplied fill.

The independent file fixtures deliver their own labels and actions through
both renderers in all four placements. The packed Web fixture verifies
physical pointer hits, motion and keyboard activation. The Native tester
verifies the public button state, hit regions, motion and click modifiers.
The legacy Quick Paste exports call the same geometry implementation.

## Searchable picker

Use `SearchablePicker` from `@deziro/ui-react/patterns` with controlled query,
visible items and an active index. The picker manages keyboard routing
within its field and results, scrolls the active item into view, and emits
highlight and activation callbacks. Enter during IME composition stays
with the input. The caller supplies filtering, selection policy, empty
text and action delivery.

Native uses `patterns.PickerQuery` with `patterns.PickerResults`. The latter
uses a virtualized MyGo List and sends the activation after the visible
rows finish drawing. Caller-provided keys keep the viewport stable and the
caller owns query input events, the selection and rendering theme. The
legacy Quick Paste row and field forward to the same implementations.

The independent file fixtures verify filtering, keyboard navigation,
query focus, pointer activation and an empty result. The React fixture
also sends a composing Enter and verifies that scrolling keeps the
active file visible. Native verifies the accessible result description.

`VirtualPicker` handles searchable catalogs with thousands of choices.
Mount it while the caller's trigger is open. The browser keeps focus on
the combobox, scrolls the virtual list to the highlighted result, and
exposes an active descendant only while that row is mounted. Escape and
activation restore the trigger. The caller provides the filtered rows and
can render its own input and row content. For a button that opens a menu,
`AnchoredMenu` uses the nearest overlay host and provides initial focus,
disabled-item skipping and focus restoration.

`patterns.AnchoredPicker` provides the virtualized equivalent for a Native
trigger. An application supplies filtering and receives the selected ID;
custom query and row renderers let the existing style recipes supply
geometry. The independent Blueprint fixtures use 1,200 choices, assert
that mounted or drawn rows stay bounded, and select the far endpoint with
the keyboard. The packed browser fixture also checks composition, empty
results, Escape and a button-anchored menu with a disabled first action.

## 0.7.2 desktop boundaries

The optional [legacy Web desktop styles](../design/web-desktop/README.md) have their own maintenance scope. They remain CSS, outside the portable recipe and Native renderers. G4 covers the shared author model and renderer extensions, without claiming retirement of this opt-in export.

G3/A13 checks both badge states in every built-in light and dark mode. The text and opaque background use separate role pairs. The bright positive indicator is decorative. The React browser test reads computed foreground, background and dot colors. The Native test compares the compiled roles with typed form paint and checks each text pair at 4.5 or higher.

For G5 use `ui-native/desktop.FromRecipe` with a validated `controls.Kit`, host metrics and per-window options. The desktop renderer shares layout defaults with the saved-style adapter. It needs no selector catalog, CSS parsing, or GPL preset module.

Version 0.8.1 recognizes the original FlatWhite and Liquid Glass modes, including their v0.8.0 compiled JSON. Both `FromRecipe` and `FromSkin` apply the desktop component appearances to these modes. The window uses its original face and scoped controls retain the compiled font stack. A visual change to either mode is treated as a custom theme. Cove and Folio select their bundled Native skin through `FromRecipe`, while explicit `FromSkin` choices have priority. See the [binding guide](native-skins.md).

`TestStandaloneDesktopSettings` renders the same MyGo controls through the independent preset catalog, a standalone recipe, and an explicit skin at the same size. It compares four interaction frames for light and dark FlatWhite and six glass opacity levels in each mode. The 112 comparisons cover toolbar actions, labels, choices, sections, fields, slider, switch and card states. `TestOriginalOpaquePanelsKeepTheirDesign` checks seven overlay surfaces in both modes. These are offscreen component checks. They do not certify an operating system's compositor or font availability.

### Segmented controls in 0.9.1

`TestSegmentedChoicesReserveTheLongestLabelInBothStates` exercises a short label alongside a longer one. It checks both selections, single-line height with enough space, and focusable bounds at a constrained width. The compact row still wraps text when the parent cannot fit both labels.

### Native packages in 0.9.0

`TestRenamedPresetUsesIdenticalPaint` compares the complete public desktop
appearance and window fallback before and after renaming and packaging
all eight designs in both modes. `TestExplicitControlSetWithoutThemeIdentity`
mixes the five control sets with a separate palette, material and search shape.
The shared fixture list in `themecontract` exercises both accepted and
rejected input. The [Iris notebook](native-packages.md) checks real widget
pixels, asset references, hover and keyframes. Tests also cover hidden
views, reduced motion, bad paths and malformed packages. They measure
software rendering and do not assert OS compositor behavior.

### Cove in 0.8.4

`TestSkinPresetsReachDesktopControls` checks the shared radius and border
for both Cove card densities in every interaction state, in light and dark.
`TestBlurDiffusesArtworkOnlyInsideTheRoundedSurface` samples a high contrast
image across a color boundary and checks the solid and high-contrast
fallbacks. These offscreen checks cover the Native renderer. Hosts using
a compositor should also check the underlay clip on a real window when
resizing, switching themes and changing display scale.

### Sci-Fi in 0.8.3

`TestStandaloneDesktopSettings` compares light and dark Sci-Fi controls
rendered via `FromRecipe`, `FromSkin` and the preset desktop entry point.
It covers both list densities and interaction states. The skin checks also
verify the active text role, gradient endpoints, independent card frames
and 0/1 switch labels. The React recipe consumer checks the frame paint
and switches to Retro to catch leaked decoration.

### Native material and status updates in 0.8.2

`TestBackdropMaterialFuncComparesLiveCopies` returns a backdrop by value through MyGo, changes the artwork flag and tint opacity, checks the rendered pixels and restores the opaque fallback. The test also checks that the original snapshot stays unchanged.

The `TestStatusBadge` tests exercise both standalone helpers and form roles. They sample pixels in transparent and opaque scopes, switch light → dark → light, toggle high contrast and check that caller-owned actions stay mounted. These are offscreen tests.
