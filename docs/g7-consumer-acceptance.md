# G7 consumer and performance evidence

These records refer to earlier releases and product checkouts. Consult
the [current support matrix](support.md) and [G0–G7 status](verification.md#implementation-status)
for the library today. The current scope cancels A22 and the matched
performance baseline. Timing samples below remain historical evidence.

## Transition to v0.7.0

[DezirClip 4331dc44](https://github.com/qiyuanhuakai/dezirclip/commit/4331dc44c34f3ba9ee0bd8beb03062571e7686f5)
migrated its last product styles while pinned to 0.6.5.
[Master CI](https://github.com/qiyuanhuakai/dezirclip/actions/runs/48982712708)
passed both Go and Rust platforms and the frontend checks. In the local
production comparison against 7b5deca1, 24 of 25 CSS assets were identical.
The history pagination error now uses the declared `--dc-surface-raised`
token. The browser suite passed 31 groups. No legacy loader, product export
or Native façade is required by this checkout.

The [breaking release guide](migration-0.7.md) replaces the outstanding
consumer lists below. Earlier measurements and outstanding work describe
the revisions named in each section.

## Published v0.6.4 and the beta.6 source

Deziro UI v0.6.4 uses commit `636fe95ec56c42e0546059c7fa3dbd699942aacd`
for the library, Native and Presets tags. The Linux and Windows jobs
passed all 152 FlatWhite gallery comparisons. The public React archive
matched SHA-256
`14bdfcc896fda31f27095e3036f9a98269b78ad1e7a2a1a538a3b95f721dcc82`.
[Verify](https://github.com/qiyuanhuakai/deziro-ui/actions/runs/48971285905) ·
[Public readback](https://github.com/qiyuanhuakai/deziro-ui/actions/runs/48971632276) ·
[Release](https://github.com/qiyuanhuakai/deziro-ui/releases/tag/v0.6.4)

DezirClip `33e25779` pins these three public packages. A frozen pnpm
install, the SHA-512 archive check, 661 frontend tests, both Web
production builds and 31 browser checks passed locally. The Go desktop
suite passed on Windows and WSL with workspace overrides disabled.
The [beta.6 source](https://github.com/qiyuanhuakai/dezirclip/tree/0ef25bdabae4595f174804baf643f00645606610)
adds a correction to the Windows installer test. The pinned alpha.9
WebView restores focus after paste. The current Native check requires
the external editor to retain focus throughout a pointer paste.
[Product CI](https://github.com/qiyuanhuakai/dezirclip/actions/runs/48972733799) ·
[Package and runtime checks](https://github.com/qiyuanhuakai/dezirclip/actions/runs/48973200192)

## Published v0.6.3 and DezirClip v0.3.0-beta.5

Deziro UI v0.6.3 froze the React archive from the successful Ubuntu
Verify job. The Windows job passed for the same source,
`c077d79d0f21b737cb32a7f7946104640bf4de71`. The public
archive matched SHA-256
`152b910f89e984ec8e586c5e206dfa4ef4b156c0dd7fcfa6f775d60501256928`.
The top-level, Native, and Presets tags resolve to the same source.
Independent consumers verified the public Go modules without replacements.
[Verify](https://github.com/qiyuanhuakai/deziro-ui/actions/runs/48036326863) ·
[Public readback](https://github.com/qiyuanhuakai/deziro-ui/actions/runs/48036952894/attempts/2) ·
[Release](https://github.com/qiyuanhuakai/deziro-ui/releases/tag/v0.6.3)

DezirClip v0.3.0-beta.5 pins all three public v0.6.3 artifacts. The
candidate `bd8b0090ed24e1fe70efdba75cb35bf37ff171b6` passed master CI
and the full tagged release. Local verification used the frozen React
lock, both Web production builds, the production browser suite, and all
Native Go tests on Windows and WSL. The first release attempt verified
the Preview channel 19 minutes and 18 seconds after the tag workflow was
created. Public readback verified the 45 release assets and eight update
entries, including exact signature bytes. Stable remained at 0.2.0.
[Product release](https://github.com/qiyuanhuakai/dezirclip/releases/tag/v0.3.0-beta.5) ·
[Tagged acceptance](https://github.com/qiyuanhuakai/dezirclip/actions/runs/48044783488)

Built-in renderer migration and public compatibility retirement are
still open. The preview contains the portable-theme and first-paint
changes, while the follow-on source work has its own candidate evidence.
The A22 performance comparison is outside this preview's scope.

## Follow-on built-in renderer verification

The follow-on product at `d827ccec` includes beta.5 and the candidate
component library at `59bd39e`. Native numeric fields, history context
menus, tag suggestions, and both history card action layouts use the
scoped API for built-in presets. Each family was compared with the
previous production path on Windows and WSL. The number field comparison
matched 144 image and accessibility pairs per platform. The other three
families each matched 168 pairs per platform, including saved CSS themes.

The known built-in Tauri main window loads its authored shell and
component styles without the old whole-theme stylesheet. The comparison
covered all six themes in both modes, including Linux borderless outer
corners and scrollbar colors. A WebKitGTK window verified the fallback
scrollbar styles and saved CSS behavior. Platform capability styles use
an explicit opt-in scope with a test for unmarked content.

A second pass compared the Emoji page with DezirClip v0.2.0. Checking
the window shell alone missed controls that fell back to Retro when
the full theme sheet was removed. The opt-in desktop widget sheet in
`145510f` restored the affected controls. With the locally packed library
and product `1dea3a37`, the measured styles matched across all 12
theme and mode pairs. The checks included the settings help button,
both tab states, search, glyph hover and favorite actions. The production
browser suite and the independent React consumer also passed. This is
local integration evidence. Published v0.6.3 lacks the new sheet.

The form migration in DezirClip `c563a451` and Deziro UI `ca784d8`
replaced the settings rail, section frames, field labels, help and switches
in the main settings view and both Native galleries. A local Go workspace
compared the product against `b1431315` and library `8d75736`. The rendered
RGBA frames and accessibility trees matched for 384 cases per platform
on Windows and Linux under WSL. Each matrix includes all six presets in
both modes, built-in and saved CSS, widths 360, 670, 760 and 1050, and
initial, opened, wheel-down and wheel-up states. The independent project
form also verifies the disabled checkbox, keyboard toggle, help and
navigation without importing the legacy Kit. These checks use the candidate
checkout and the MyGo tester, separate from live assistive technology.

The next pass in DezirClip `f3e23dc8` and `ea3b0061` removed the
React native-appearance dependency. The secondary MyGo Web build and
the Tauri main window use the same initial window paint. Both retain
desktop buttons for the built-in presets and the field recipe for
portable themes. A missing catalog entry uses the default Mica paint
while preserving the stored selection. CSS imports remain on the
compatibility path. The gallery stopped sampling its unused palette
at `c8faf07`.

With the local React archive, `pnpm run build:mygo:web` followed by
`node scripts/tests/verify-mygo-web.mjs` passed 24 Edge cases. They
cover the six presets, portable and CSS themes, missing IDs, and late
catalog delivery in both modes. The test loads the production bundle,
supplies a synthetic history row, and inspects the palette sent to a
simulated desktop receiver. The Tauri browser suite and all 661
product unit tests also passed. These checks do not exercise an OS
clipboard or the native window manager.

DezirClip `6f5ed14c` and Deziro UI `a8f75ad` share controlled choice
cards, segmented rows and grid cells through `patterns.Form`. The
original eight paint roles matched the generated data for all 12
preset and mode combinations. The 384 product form cases above matched
the earlier form migration on each of Windows and Linux under WSL.
The desktop and two library Go suites passed on both systems. The
independent Windows consumer ran in MIT, recipe and compatibility
configurations. The legacy gallery passed 38 cases, including narrow,
disabled and default channel selectors in both FlatWhite modes.

DezirClip `1d4230f0` and Deziro UI `be28ac1` share the scoped form
for file selection, option libraries, disclosures, actions and footers.
The 20 paint roles matched their earlier source in all 12 combinations.
The Windows and WSL runs compared 324 gallery frames and 384 product
settings frames per system before and after the change. Pixel and
accessibility tree hashes matched within each system. An independent
report editor checked action counts, disabling and cleanup on removal.
The compatibility gallery passed 82 cases.

DezirClip `85851ea6` and Deziro UI `33e76f5` use the same form for
shortcut rows, error feedback, recording and keycaps. The product keeps
its minimum binding count and Win+V protection. The independent report
editor removed its last binding and received the canonical chord once.
Windows and WSL each matched all 120 shortcut gallery frames and 384
product settings frames against their respective baselines, including
the accessibility trees. The desktop, Native and Presets Go suites
passed on both systems. The three independent Windows consumer profiles
and 102 compatibility gallery cases passed. These local checks use the
candidate sources. They do not register a live system shortcut.

DezirClip `9e6650c8` and Deziro UI `b16226c` share information cards,
inline confirmations, multiline fields, grouped switches and task
progress. All 276 generated style entries matched their previous values
across the 12 preset and mode combinations. On Windows and WSL, all 156
gallery cases and 384 product form cases per system retained their pixel
and accessibility tree hashes. Both systems passed the three Go suites.
The Windows compatibility gallery passed 128 cases. The independent
consumer exercised a print queue in all 12 combinations, including a
busy confirmation, cancellation, submission and field state retention.
Version formatting, update policy and privacy rules stay in DezirClip.

DezirClip `64d33f08` uses `controls.MetadataIcon` from Deziro UI
`2d3b629` for missing source images and preview metadata. Tests cover
ordinary and tagged cards, compact and concealed entries, timestamp
replacement, invalidation and an icon arriving after the initial paint.
The delayed image replaced the fallback without remounting the root.
Both systems passed the three Go suites and the eight-section wheel
test. A separate local MyGo tester sweep at widths 360, 670 and 1050
covered both modes of all six presets. It dispatched 9,072 wheel events
on Windows and 8,640 on WSL over scrollable views. Each moved in the
expected direction. Different views fit without scrolling on each
platform. This checks synthetic input and generated image data, not
physical wheel hardware or system icon availability.

DezirClip `2d0045fe` and Deziro UI `7482435` moved the main header,
window content, jump button, filters and five search placements onto
the scoped toolbar. The 33 migrated slots matched the old values across
all 12 variants. Windows and WSL each matched 144 gallery states and
384 settings states, including accessibility trees. The independent
consumer kept the field focused during composition while a header
action changed state. It also checked disabled commands, retained
filter state and focus after clearing. Windows passed all 144 legacy
checks, including the character search field name and committed value.

DezirClip `7499c9ba` and Deziro UI `0364790` share navigation, a
filterable picker, side rail, overflow menu and batch toolbar. The host
owns matching rules, selection, counts and commands. All 120 migrated
style values matched. On Windows and WSL the 228 gallery cases and 384
product settings cases per system matched their pre-migration pixel and
accessibility hashes. The desktop, Native and Presets Go suites passed
on each system. Windows passed 152 compatibility cases and three
independent consumer profiles. The sample office picker checked initial
query focus, filtering, keyboard selection and single command dispatch.

DezirClip `40462100` and Deziro UI `f2755cc` corrected the compact
toolbar visibility check. MyGo keeps the transparent row mounted while it
animates. Its hidden children now ignore input and leave the accessibility
tree. All 600 Windows pixel hashes stayed the same. The 132 accessibility
changes occurred in the 11 hidden compact cases per theme and mode. The
pointer regression test clicks a preceding row under the hidden toolbar,
then reveals the commands by hover and keyboard selection.

DezirClip `a6872b49` and Deziro UI `875d195` moved ordinary, compact
and selectable cards onto a shared renderer. The 43 style slots matched
all 516 pre-migration values. With the visibility fix in both baselines,
Windows and WSL each matched pixels and accessibility trees in 660 gallery
cases and 384 product settings cases. Both systems passed the desktop,
Native and Presets Go suites. On Windows the three consumer profiles,
152 compatibility cases and 106 additional light/dark FlatWhite card
comparisons passed. The independent report example toggled a disclosure
and invoked a compact command without activating its containing card.
These are local renderer checks. The cross-renderer comparisons check
fixture expectations and do not imply identical pixels across renderers.

DezirClip `0e8e3ea2` and Deziro UI `b1405f9` moved viewer controls,
attachments and video playback into the public packages. The 120 toolbar
and 36 file style values matched the previous catalogs. Windows and WSL
each matched all 324 gallery and 384 settings pixel and accessibility
hashes, and passed the desktop, Native and Presets Go suites. Pinned
previews cover six themes in both modes at widths 280, 320 and 480.
Windows also passed the three consumer profiles, 152 compatibility cases
and 50 additional light/dark FlatWhite comparisons. An in-memory decoder
exercised playback, pause, looping, mute and keyboard adjustment. This
does not test system codecs or window manager behavior.

DezirClip `297cd366` and Deziro UI `46a66f3` moved the linear picker,
status actions and radial gallery onto the public surface. All 108 cases
matched before and after on Windows and WSL. A passive panel test across
12 theme and mode combinations checked initial focus, hovering, clicking
the query and suspending selection during input composition. It tests
the rendered controls and does not establish operating system activation.

DezirClip `b846f3b1` and Deziro UI `a09074f` fixed both galleries to
check the actual checkbox and submit button before and after an overwrite
opt-in. Against those baselines DezirClip `2e66555d` and Deziro UI
`10053b3` matched 156 dialog pixel and accessibility hashes on each
system. All 600 authored styles matched. The independent report dialog
checked initial focus on Cancel, Escape during submission and return to
the opener. Both stages passed 384 settings comparisons and the desktop,
Native and Presets Go suites per system. Windows also passed three
consumer profiles, 152 compatibility checks and additional FlatWhite
comparisons for the picker (14) and dialogs (26).

DezirClip `590fa259` and Deziro UI `d3d4eeb` matched 252 character
styles and 120 rendered and accessibility comparisons per system. The
gallery now covers all three tabs, including Symbols. Windows verified
the three selected states in both modes of all six themes and passed 20
FlatWhite comparisons. A separate math picker kept the selected value
when displaying alternate glyph previews.

DezirClip `e40301ce` and Deziro UI `93c3f1c` corrected the gallery to
verify the displayed 73% after a right arrow from 72%. Against that
baseline DezirClip `5184a61a` and Deziro UI `b8d12ac` matched 312 input
comparisons per system and 192 selector and slider styles. Windows
passed 52 FlatWhite comparisons. An independent report form verified
selection between same-label options without changing adjacent fields.
Both migrations passed 384 settings comparisons and all three Go suites
on Windows and WSL, plus three consumer profiles and 152 compatibility
checks on Windows.

### Window, gallery and imported CSS

DezirClip `27a78563` and Deziro UI `b16bf3c` established the first
keyboard focus after a pointer right click. A pointer-opened menu can
start with no focused row. Two Down events from that position reached
Text processing instead of Privacy. The gallery now checks Copy first
and verifies keyboard focus on Ignore this source in the submenu.

DezirClip `c2fde528` and Deziro UI `470f0fe` removed the compatibility
kit from built-in window rendering and both gallery commands. The
search and notification catalogs preserved all 348 authored entries.
Windows passed 44 additional FlatWhite comparisons and all 152 legacy
gallery checks. The report fixture covers a host-formatted result
count, changing a search mode, clearing the query and dismissing an error.

DezirClip `05413fed` and Deziro UI `a938412` moved saved CSS to the
optional adapter. No Go source or test under `frontends/dzc-surface`
imports `ui-native/uikit` or calls `Preset.Kit`. The top-level Presets
package still exports that method for existing consumers. The separate
MIT and scoped presets fixtures check their dependency graphs for both
`uikit` and `csscompat`. The built-in palette and picker test fails on
any request for the name-indexed compatibility catalog. A separate test
mutates the returned corner, shadow and opacity-stop data and checks
that a sibling window retains its own paint and font.

Both stages matched all 264 gallery pixel and accessibility comparisons
and all 384 product settings comparisons on each of Windows and WSL.
The desktop, Native and Presets Go suites passed on each system. The
three independent Native profiles passed on Windows with local modules.
These are source checks. The release check resolves the public tags
separately. Explicit Web desktop styles and saved CSS remain opt-in
compatibility surfaces for the product.

## Compatibility window

The published `v0.5.0` and `v0.6.0` tags resolve to
`7eaf4efcd93c93f03d39f5262a91019367c81800` and
`1cdc5675437d90e025c32f0b7d806adaff011594`. Both carry the same component
ownership and scoped-entry migration guide in `docs/library-inventory.md`.
`v0.6.0` additionally documents retained MyGO views. These are two
consecutive minor releases under the published policy, and `v0.6.1` is a
patch in the second series. The earliest compatible sequence allows a
declared breaking `v0.7.0` after known supported consumers have migrated and
replacement examples pass. [v0.5.0 guide](https://github.com/qiyuanhuakai/deziro-ui/blob/v0.5.0/docs/library-inventory.md#public-entry-points-and-migration) ·
[v0.6.0 guide](https://github.com/qiyuanhuakai/deziro-ui/blob/v0.6.0/docs/library-inventory.md#public-entry-points-and-migration) ·
[Retirement policy](specs/general-purpose-multitheme-library.md#8-兼容与版本政策)

The current preview keeps the public compatibility entries and saved CSS
theme adapter. The library retirement requires its own migration proof
and release.

## Known consumers

The published DezirClip `v0.3.0-beta.1` at `f388d5da` pins the `v0.5.0`
React, Go Native and Go Presets packages. DezirClip `9235558e` pins all
three `v0.6.1` packages. Its non-test React sources import 26 distinct
`/components/*` paths in 56 statements. Its non-test Go sources contain 53
files importing `ui-native/uikit`. The published beta.3 source at
`328d7c1a` has 13 non-test React files with `/components/*` imports and 54
non-test Go files with `uikit` imports, including gallery fixtures. GitHub
code searches for the public React package and Native compatibility package
returned no additional repository hits. These searches supplement the
tracked consumer list.
[Published product](https://github.com/qiyuanhuakai/dezirclip/releases/tag/v0.3.0-beta.1) ·
[v0.6.1 consumer source](https://github.com/qiyuanhuakai/dezirclip/tree/9235558edc5c7e8bc05aa2c0e87bcd1ea4851bef) ·
[Beta.3 consumer source](https://github.com/qiyuanhuakai/dezirclip/tree/328d7c1afeb31fd94b1fc11a5382a26042226fa7)

| Compatibility path | Consumers in the v0.6.1 audit | Replacement |
| --- | --- | --- |
| React `/components/*` | Settings call Field, Toggle, SectionCard, Slider, Choices, Disclosure, Help, Rail, Footer, Update, Capture, Data, Backup, HotkeyBinding and RemoveButton. The history and preview paths still use MatchHighlight, PreviewImage, PreviewText, PreviewToolbar, ScrollToTopButton, VideoPlayer and WheelHotZone. Tag and character views use TagToolbar, TagSuggestions, EmojiPicker and EmojiFavoriteTiles. TextField is shared across settings forms. | Use scoped fields, toggles, sliders, choices, disclosure, dialog and viewer actions. Keep product operations, settings layout and media lifecycle in the host. |
| React `/styles/*`, `loadBuiltinTheme` and `/native-appearance` | Main, preview, settings, capture and quick-paste documents use component CSS and the explicit legacy theme loader. The WebView computes material input for the native surface through the old appearance entry. | Put product window geometry in product CSS and use scoped recipe paint. Keep their global stylesheet isolated for saved CSS themes. |
| Go `uikit`, `Preset.Kit` and gallery-only `Preset.ShowcasePadding` | `dzc-desktop` has 37 importing files, `surfaces/quickpaste` three, the experimental desktop three and the product gallery ten. The library's own Presets gallery also uses the compatibility Kit. | Use caller-owned scoped `controls.Kit` and `patterns`. Move gallery-only layout data to its fixtures, with release consumer examples built against the same public packages. |
| Stable CSS theme adapter | Imported CSS in the WebView and `presets.Imported` in `native_main_theme.go` and `native_appearance.go`. | Preserve the original document and keep optional legacy adapters outside scoped core rendering. |

### Independent Go preset entry

The follow-on source adds `ui-presets/recipes.Read` for scoped hosts.
Its package graph uses only the Go standard library plus the embedded
recipe data. The existing `presets.ReadRecipe` reads the same bytes via
that entry. Three independent Windows Go consumer fixtures passed on
Go 1.27.3. The MIT fixture and the scoped GPL recipe fixture each resolved
202 packages. The legacy fixture resolved 219. The scoped GPL fixture
rendered and activated a control in all six recipes and both modes, and
verified missing-theme error behavior. Its package graph excluded
`ui-native/uikit`, the top-level legacy catalog and its CSS parser.
[Go preset consumer guide](../packages/ui-presets/README.md#scoped-recipes)

### Follow-on product migration

The isolated DezirClip checkout at `b391dfdf` uses the React archive built
from SDK source `df0d7b3`. Its archive SHA-256 is
`d5f7b8786bb2de2d1dcf7303f93274802139b48adb66c797ab5dbb305891c569`.
The product build and the full production browser smoke pass when
installing those exact bytes. Runtime sources have zero imports from the
deprecated React `/components/*` entries. The migration includes tag
search and suggestions, the character grid and tabs, and media preview.
The optional imported CSS path keeps its existing classes and tab
behavior. Compatibility CSS imports are still present.

The same product branch uses the scoped Go recipe reader and shared
password, radio and checkbox controls for portable backup appearance.
Windows and Linux tests verify keyboard navigation, masking, the
read-only file field, and confirmation after a source is bound. The
legacy adapter preserves the backup paint in 56 before-and-after frame
comparisons across the preset light and dark modes and an imported theme.
There are still 54 non-test Go files that import `uikit`. The independent
verification uses local candidate modules and archives. The publicly
released SDK version remains v0.6.2.

The library and product galleries now own their fixture padding. Rendered
geometry, text inspection and PNG bytes matched in 112 cases, covering
the six built-ins and the unknown-theme fallback, both modes and four
gallery fixtures in the two repositories. The deprecated
`Preset.ShowcasePadding` method remains callable for older consumers.

### Native search and Quick Paste

DezirClip `a9cbb9cb` composes the clipboard query field and filter group
with the retained controls added in SDK `63dc28d`. The product owns the
bound query, tag grammar, focus transitions and history actions. The
software-rendered search and header fixtures matched the previous SDK in
60 cases covering six presets, two modes and five interaction states.
Tests use the production view to select a suggestion with the keyboard
and verify that a reviewed portable field uses its authored fill while
keeping the same filter selection and clearing behavior.

DezirClip `e146134a` also applies the scoped menu and menu-item recipe to
portable tag suggestions. The retained popup shares positioning,
selection and list virtualization with the compatibility view. In the
production test, End scrolls through twelve tags and Enter applies the
last tag while retaining input focus. The compatibility renderer matched
the preceding source in 84 built-in and fallback PNG and inspection
pairs plus six stored-CSS pairs. An isolated Linux x64 X11 check used
the same source change and the published beta.3 CLI and Service.
With an imported CSS theme and with a reviewed portable theme, real
typing showed both matching tags. Arrow Down, End and Enter selected
`tag:workshop`, dismissed the popup and restored the same editor focus.
The archive `native-tag-suggestions-x11-receipt.tar.gz` has SHA-256
`7b5be25416ffaac593c1fbe26c0afe89f9e5ba516d1bbeccc4e1982ed102d8a7`.

DezirClip `a1f3c094` also uses the retained field and picker controls in
list-style Quick Paste for a reviewed portable theme. A patched Linux
x64 build of this change passed an isolated X11 exercise with the signed
beta.3 Linux x64 package's CLI and Service. In both a saved CSS theme and
a reviewed FlatWhite-derived recipe, a physical hotkey opened Quick
Paste, real typing filtered the entries, Arrow Down kept focus in the
query and Enter or a pointer click pasted the expected item into the
original editor. The main window remained hidden. The acceptance archive
`native-quickpaste-x11-receipt.tar.gz` has SHA-256
`553599d8302e3834f33cd8a58dd24d68529df4a107c7d87626cc34fb91281973`.

### Authored desktop notification paint

SDK `e90d2a2` stores Tauri notification colors in all six theme author
descriptions. DezirClip `26a799bb` projects those values into the
notifications and reads authored overrides for reviewed portable themes.
The saved CSS route still uses the legacy styles. Chromium produced
identical paint, bounds and screenshot bytes in 36 comparisons across
six themes, both modes and three background-opacity settings. The
production browser smoke verifies notification paint for a saved CSS
theme and for an applied portable theme. A separate production
regression delays the custom theme catalog while showing a notice.
Notifications use the built-in fallback until the catalog resolves and
then apply the portable theme without requesting legacy notification
styles. A confirmed version 1 theme still loads them on demand.

### Authored Native search field appearance

SDK `e4f66d7` compiles the built-in clipboard, character, and three tag
search appearances from one [Native search source](../design/native-search-appearance.json).
The five layouts share the paint for each theme and mode. Each input
fills the width provided by its host. The former sampled widths are
absent from the author data. The CSS sampler no longer emits the 180
migrated entries. A comparison against `9c8ac3d` found that the 3,876
remaining sampled entries were identical.

The software renderer produced identical PNG bytes and accessible
input bounds, values and focus in 729 before-and-after comparisons.
The cases covered all twelve theme modes, a font override, two sets of
saved CSS overrides, typed and focused fields, and the authored opacity
stops. The PNG digest manifest SHA-256 is
`e25e50e0d960bc9e4110400d8b04b460addcd905bd44602218b78d4731e546a6`.
On the same Windows Chromium session, FlatWhite light sampling produced
the same 18 pre-existing mismatches against the other checked-in styles
before and after the migration. The only differences between the two
live sample maps were the fifteen migrated entries. The candidate also
passed the hosted Ubuntu and Windows consumer jobs and both DezirClip
Go suites.
[Hosted candidate Verify run](https://github.com/qiyuanhuakai/deziro-ui/actions/runs/48008415181)

### Portable Tauri search field paint

SDK `4d5b616` exports the shared field paint with an explicit opt-in
class. DezirClip `4e1d0f11` applies it to the main search field once a
reviewed portable theme resolves. A fresh production build using SDK
archive SHA-256 `2ed37d4742d4896298dbff60a48632a13f54ccc7ffc0569bfde65ee0a2a543f7`
passed the complete browser smoke. The smoke verifies the pending
catalog, authored paint, keyboard focus, Escape, and deferred overlay
styles. The MyGo Web build used the same archive. Forty-two built-in and
saved CSS cases matched their previous PNG bytes and computed paint and
dimensions. The Ubuntu archive from hosted SDK source `5310eb2` matched
all 433 file paths and contents from the product-tested archive. Its
archive SHA-256 is `dd8f575e53cc0c1e0fe5bc80cf7d3d4406c48bae932fd37d334893608b13cf9e`.
[Windows and Ubuntu consumer results](https://github.com/qiyuanhuakai/deziro-ui/actions/runs/48012585957)

### Authored Native backup appearance

SDK `d9d8c67` compiles the backup dialog's 31 dedicated roles from its
[appearance source](../design/native-backup-appearance.json). The dialog
shell, mode and path controls, password fields, preview and confirmation
share author states across all six light/dark themes. The migration
removed 372 entries from the sampler output. The other 3,504 entries in
that output retained their exact bytes.

The software renderer produced identical pixels in 432 before-and-after
cases, including CSS v1, opacity changes, and a font override. The fixture
also checked field bounds, entered values, focus and validation. The
render digest manifest SHA-256 is
`5edbc0e12f03a48e45ae8024176ee3e97e971dba2e493fccc9805f5c98ddd5e2`.

### Authored Native header appearance

SDK `8d808f3` compiles nine header roles across the six light/dark
themes. The toolbar, title and six action-button states share the
compiled geometry and per-mode paint. The source defines the Liquid
Glass opacity stops used by the header and its action buttons.

The Native renderer matched 1,150 before-and-after PNGs, action bounds
and focus states across narrow and wide windows, built-ins and two
imported CSS examples. The render digest manifest SHA-256 is
`7463d351c5ad293581a5dda8242b7358a671dbced4fd1d5fe611acdd83235e1d`.
The integration retained the exact compiled header output and removed
108 additional sampled entries. The other 3,396 sampled entries matched
the preceding source.

### Authored Native settings switches

SDK `81a719a` compiles the six themes' light and dark switch geometry,
thumb positions, captions, colors and disabled opacity from its author
source. Settings rows continue to supply the enclosing layout.
The integrated catalog has 120 fewer sampled switch records. The other
3,276 sampled records match the preceding source.

The renderer produced 432 identical before-and-after PNGs with matching
accessibility, including initial, keyboard-focus, transition and settled
states, plus stored CSS light and dark cases. The render digest manifest
SHA-256 is `e9b68162ea16643be593b9a1c73f488fa08dcb872bc179963f05783fee90588a`.

### Authored Native history card appearance

SDK `fd6f5cc` compiles seven standard and compact card states per theme
mode. The host supplies card width, and the saved CSS adapter applies its
supported overrides to the compiled card. The integration removed 84
sampled entries. The other 3,192 sampled records match the preceding
source.

The 3,020 before-and-after renders matched PNG bytes, accessible bounds
and focus, and action counts. The cases include narrow and wide layouts,
built-in and saved CSS themes, Liquid Glass opacity stops, hover and
press states, and rejection of ordered actions for a read-only card.
The render digest manifest SHA-256 is
`0f937cd66f945a6dfb063ae49be350b2dbe42f8a8bd4ec37869f729244c96d45`.

### Authored Native character picker appearance

SDK `4606ab5` compiles 21 tab, grid and favorite-card roles per theme
mode. The migration removed 252 sampled records. The other 2,940
sampled records retain their generated content. The character layout
calculates the columns from the available width.

The renderer matched PNGs and accessibility trees in 1,728
before-and-after cases, covering both modes of the six themes, two
widths, built-ins and two CSS v1 imports, opacity and interaction states.
The render manifest SHA-256 is
`047ad78d4bf4400031b6d9fbbabd41f869c03945091a9c108fbfff63585e9df9`.

### Portable Native QR dialog

DezirClip `142371fe` applies the scoped modal and action styles when a
reviewed portable theme is active. The product supplies the scrollable
QR body and fixed actions and binds copy permission to the current entry
and privacy epoch. The production-view test in a 300×206 window verifies
authored button paint, Tab focus, visibility of both actions, busy Escape
handling, stale-copy feedback and clearing the QR content on close.
Windows and Linux also passed the legacy QR, QR controller and portable
backup tests. The 144 built-in and stored CSS before-and-after renders
matched exactly. The render digest manifest SHA-256 is
`09e3f88e0199d10ad4ff3a075c335d58e8ccf8d584cc2001f53322768c698c25`.

### Authored Native fields and ordinary dialogs

SDK `d063966` compiles the text and numeric inputs and their focus
states. The checks compared every used paint, layout and typography
field with the former catalog and matched 192 rendered frames, including
typed text, focus and CSS v1. The frame manifest SHA-256 is
`3455f3c8ce8d1edda8d97653288b200c73f8b7417c808654db607d7263dd78c5`.

SDK `c100dff` compiles the editor shell, close glyph and ordinary
confirmation roles. The 3,240 before-and-after frames matched pixels
and accessibility trees, with both color modes, saved CSS and busy
dismissal included. The render manifest SHA-256 is
`dc6a31197db60bd0d0163c9a36a08dbf794334145a2a43b13abd29b51bfc2920`.
The two migrations remove 276 sampled records. The other 2,664
records match the preceding source.

### Authored Native tag navigation and selection

The tag appearance source defines 27 roles for toolbar and batch actions,
picker and shared rail choices, tagged history selection and suggestions.
The 324 migrated theme-mode records match the previous paint, geometry
and text values read by these components. The other 2,340 sampled records
match the preceding source.

All 2,700 rendered comparisons matched pixels, accessibility trees and
cursor shapes across the six built-in themes and saved CSS v1. The
scenarios exercised narrow picker filtering, wide rail selection,
disabled and focused toolbar actions, clearing a search, batch and
individual selection, suggestion highlights and retry. DezirClip
`3d7ff122` also passed its tag navigation, history selection and
wide-settings tests against the candidate SDK in Windows and WSL.
The render manifest SHA-256 is
`f40cfc39a40b86df9eda159cbcc6b462c4a48ef82e3614abc0bfb22d05b68de7`.

### Authored Native settings surfaces

The settings appearance source defines 35 roles for section cards,
field layout and labels, data actions, disclosures, choice cards, and
update-channel segments. It moves 420 theme-mode records out of the
sampler. The 1,920 other records in the settings migration baseline
retain their existing sampled values.

The 4,212 before-and-after frames matched pixels, accessibility trees
and cursor shapes. The test exercised keyboard expansion, in-flight
section animation, help and disclosure, selection, disabled controls,
data actions and footer links on wide and narrow layouts. It covered
all built-in modes, saved CSS v1, font overrides and three opacity
settings. DezirClip `3d7ff122` also passed its settings, appearance,
update and backup tests against this SDK candidate on Windows and WSL.
The render manifest SHA-256 is
`9b4846c1236165ed6855f188a8dc0f2f022d21e405afb570b4a544629eb8b089`.

### Authored Native select controls

The select source moves 12 roles for ordinary and searchable dropdowns,
including their triggers, query text, menus, and selected and inactive
options. Its 144 theme-mode records match the values read by the controls.
The other 1,776 records in the select migration baseline are identical.

The 4,536 rendered comparisons matched pixels, accessibility trees and
cursor shapes across built-in themes, saved CSS, both field widths, and
three opacity settings. They exercised disabled and focused options,
accent-insensitive search, selection by keyboard and pointer, empty
results, Escape, and the compatibility combo. The DezirClip `3d7ff122`
font, application and appearance tests passed on Windows and WSL.
The render manifest SHA-256 is
`e4b0a85e4433c2045051aedeec35899263f6fe78b4b6e01bb47ff79fdbc5478f`.

### Authored Native privacy settings

The privacy source moves 16 roles covering rule cards and inline
confirmations, detection switches, and the application exclusion and
pattern editors. Its 192 theme-mode records match the used values. The
other 1,584 records are identical in the privacy migration baseline.

The 2,808 rendered comparisons matched pixels, accessibility trees and
cursor shapes across all built-in modes and saved CSS v1 at two widths
and three opacity settings. The tests exercised cancelling an inline
confirmation, guarding it while busy, focus restoration, valid
confirmation, multiline input and drag resizing. The privacy and
responsive settings tests for DezirClip `3d7ff122` passed on Windows
and WSL. The render manifest SHA-256 is
`d52b9f452e735cbaf13acaae7dae19f120ad6be09a00aac0317b9905ea7a57e8`.

### Authored Native shortcut controls

The shortcut source moves eight roles for the recorder, list editor,
keycaps, conflict status and remove button. Its 96 theme-mode records
match the values read by these controls. The other 1,488 records in
the shortcut migration baseline retain their existing values.

The 3,024 rendered comparisons matched pixels, accessibility trees and
cursor shapes, including Windows Win and Linux Super labels, retained
recorder focus, conflict announcements, and disabled and enabled remove
actions. DezirClip `3d7ff122` shortcut and hotkey tests passed on Windows
and WSL. The render manifest SHA-256 is
`08d56677cffb775e0cf35a634f6e419c423077a319fb41be144665403bec19fc`.

### Authored Native shell and support controls

The support source moves ten roles covering window content tint, the
scroll-to-top button, sliders and help. Its 120 migrated theme-mode
records match all values read by these controls. Two unused records per
mode for rail hover and disclosure content were removed. The galleries
own their layout. The deprecated preset padding accessor returns its
existing values without consulting the theme catalog, including unknown
theme fallback and zero-value behavior. The other 1,332 records match
the support migration baseline.

The 3,456 before-and-after frames matched pixels, accessibility trees
and cursor shapes in both directions, at two widths and three opacity
settings. The tests exercised keyboard and pointer slider changes,
live window tint, help expansion and scroll-to-top activation. The
DezirClip `3d7ff122` background, opacity, help and scrolling tests passed
on Windows and WSL. The render manifest SHA-256 is
`72cf7c36f6c21b038b3892cbdd89ed59709b74b7776fb64b95a22324cf07c814`.

### Portable Native entry editor

DezirClip `3d7ff122` uses the scoped multiline field and dialog actions
for reviewed portable themes. It uses radio options for the two entry
types in that route and keeps the editor height fixed. The production
test covers Chinese preedit and multiline commit, privacy confirmation,
save validation, close protection while busy, and scrollable content
with reachable actions in a 300×206 window. The pre-integration Windows
and WSL runs passed. All 240 legacy renders and accessibility snapshots
matched before and after. The render manifest SHA-256 is
`31c0961c41f6fd525f3591b2ef71da2fa79ee7950dd7322662154966ec8aa9b1`.

### Portable Native numeric settings

DezirClip `01a89583` applies the portable field recipe to numeric settings.
The shared commit control selects the current value on focus, submits once
on Enter or blur, and keeps the field read-only during pending saves.
Application validation restores an invalid draft in place. The field paint,
accessible value, focus and validation regression checks passed, along with
the complete SDK and product Go suites on Windows and WSL.

### Authored Native menus

SDK `be18c03` compiles the six root, child and row roles for each theme
and mode. All 1,008 Native frames and accessibility trees matched the
sampled appearance. The tests opened a submenu beside the root in narrow
and wide windows, used pointer and keyboard selection, verified that a
lower root action stayed in place, and restored focus after Escape.
The render manifest SHA-256 is
`4b809d37ea1f7d56971e7f1b0b48ddb4015b161d61e87474753c719a451173b6`.

### Authored Web history context menu

SDK `9ad9039` and DezirClip `2e8a5b1a` use the preset menu stylesheet
for built-in history menus. The 84 paired renders matched pixels and
geometry, with submenu focus and semantics intact. They cover both modes
of six themes at three opacity settings, reduced transparency, saved CSS,
and reviewed portable themes. The comparison manifest SHA-256 is
`195a6e0aafec68ea83ee816568b7091dce1166003f1c8598f2aa6ffeb16d1205`.
The packed React consumer, fresh Tauri build and browser smoke, and MyGo
Web build passed with the archive produced from the original Web menu
commit. Its SHA-256 is
`293bfd9ca031a59d44bb7e334e3388773d6ddf3696e4c78b88dc20836e15622d`.

### Native preview toolbar

SDK `4a3adc8` shares the preview toolbar layout and behavior with the
portable card, button and primary-button recipes. DezirClip `fca14ff5`
uses it for hover and pinned previews. Pinned preview resolves the current
settings in the resident process and retains local opacity and zoom when
the portable recipe changes. SDK `a55d873` sources the ten remaining
preview toolbar and opacity-slider roles from authored preset data.
Windows and WSL each matched 960 paired renders and accessibility
snapshots against the pre-migration app. The respective manifest hashes
are `ed97fe71c8012ffe1374bce27d5f9b01fc8cf3dd4e59e162db1cbd63503604e8`
and `a3318b43c210ac6f137c899564c0df3d198e865d579363226b687c4c0772f3af`.
After integrating the Native menu, tag and preview author data, 2,148
still-sampled records match the preceding catalog.

### Fully authored Native preset data

The integrated catalog removed the last 156 browser-sampled records at
`f6e416d`. Ten support roles are compiled from author data, two unused
roles were removed, and the deprecated gallery accessor retains its
original layout values. The compatibility palette resolves all 12
theme/mode variants byte-for-byte to the previous shipped data. Verification
now uses the common compiler without launching the Web showcase to build
Native preset data.

### Native history menus on X11

DezirClip `030af68d` built against SDK `ba9a70d` opened a reviewed
portable history menu with physical X11 pointer input. Keyboard navigation
opened Privacy and Text transformations beside the root. The published
beta.3 Service supplied the transformation actions, including To
Uppercase. Escape restored the focus of each parent menu and then the
main window. The isolated acceptance used the production MyGO
`mygo-v1.0.0-beta.2-native-v4` toolkit stack. Its log SHA-256 is
`c89b315b5010c320e2822bc2e5c0989557a84a98f091f8ffb78987a804b07a9a`.

### Standalone browser windows

DezirClip `030af68d` uses a metadata-only SDK entry for built-in theme IDs.
Eight built-in and portable Quick Paste, region, hover-preview and
pinned-preview cases made no request for the old loader or full per-theme
CSS. Three saved CSS cases retained their compatibility requests and paint.
All 59 computed paint and geometry checks matched. Fifty-six screenshots
were pixel-identical. Repeated baseline renders also varied slightly in
three Quick Paste images with blended colors. The request and appearance
receipt SHA-256 is
`6ad42c6e8dae1cf3d6e747db43f2b1375adce715e0f41d58e74581059e1c8be1`.

### Main Web palette and settings appearance

The scoped opt-in palette supplies regular Tauri's semantic paint and
document font stacks. Across 48 History, Tags, Characters and Settings
cases, 288 sampled elements retained their computed paint and geometry
when the full theme stylesheet was blocked. Before the migration, the
block affected 86 sampled elements. Forty-three normal-render screenshot
pairs matched exactly. Five pairs with characters showed raster
variations while the recorded geometry, font and paint matched. The
matrix SHA-256 is
`944f15a8fb2f27990ed27a51e3aa154e857e91e4bbc78a92c20498d06a68ab43`.
The regular window still loads the compatibility theme styles used by
other components and window materials.

### Integrated follow-on verification

The SDK candidate at `9c8ac3d` passed the legacy suite and independent
packed React and Go consumers in hosted Ubuntu and Windows jobs. The
downloaded Ubuntu archive matched the verification receipt's SHA-256
`8e13985f24fb2d0384d2c4800b1ff5bb1080d5630ebf153797b97ed96ca4d3a7`.
The full production smoke passed after a fresh Tauri Web build of
DezirClip `5aa9b18b` using that archive. The MyGo Web build passed with
the same archive, and the integrated Go suite passed on Windows and
Linux with the candidate SDK source. These are candidate checks.
[Combined candidate Verify run](https://github.com/qiyuanhuakai/deziro-ui/actions/runs/47997723343) ·
[Tested Ubuntu artifact](https://github.com/qiyuanhuakai/deziro-ui/actions/runs/47997723343/artifacts/16140042965)

The later candidate at `0a13442` passed the same hosted profile in Ubuntu
and Windows after integrating the authored fields and dialogs.
[Hosted fields and dialog verification](https://github.com/qiyuanhuakai/deziro-ui/actions/runs/48016472680)

The fully authored Native catalog and standalone Web host change at
`ba9a70d` passed hosted Ubuntu and Windows verification. The downloaded
Ubuntu React archive's SHA-256 matched its receipt
`3103f76509c21eb632f802717be4d53d1f5dc7b4e3dc84b4eec1ae2f16042616`.
A fresh Tauri build, full production browser smoke, and MyGo Web build
passed with that exact archive.
[Hosted integrated verification](https://github.com/qiyuanhuakai/deziro-ui/actions/runs/48031529929) ·
[Verified Linux package](https://github.com/qiyuanhuakai/deziro-ui/actions/runs/48031529929/artifacts/16152964293)

### Published DezirClip preview

The beta.2 release attempt stopped in the GTK3 directory chooser probe
before publication. The beta.3 fixture uses the focused chooser's Home
shortcut to leave Recent, then enters and verifies the actual directory
before checking restart and data migration. The beta.3 first attempt passed
the complete source, package and desktop runtime gates at
`328d7c1afeb31fd94b1fc11a5382a26042226fa7`. The public Preview channel
contained eight signed edition and platform entries after 19 minutes
54 seconds. Stable still resolves to v0.2.0.
[First attempt](https://github.com/qiyuanhuakai/dezirclip/actions/runs/47989842859) ·
[Preview release](https://github.com/qiyuanhuakai/dezirclip/releases/tag/v0.3.0-beta.3)

## Six built-in recipes

The six descriptors in `design/theme-recipes` each compile light and dark
modes. `node scripts/compile-builtin-themes.mjs --check` passed at
`4132460` and compares expected outputs in both the React and Go Presets
packages. Scoped recipes cover window paint, buttons, tabs, fields, dialog,
menu, menu items and cards. FlatWhite retains the `macos` identifier for
existing settings. At `4132460`, the FlatWhite, Liquid Glass and Sci-Fi
descriptors used GPL-3.0-or-later. Their [current standalone recipes](../LICENSE.md)
are MIT. Upstream-derived Retro, Mica and Acrylic descriptors retain
GPL-3.0-only. The independent Native renderer remains MIT.

The compatibility CSS still supplies product-specific layout, effects and
Native widget samples. The scope of the recipe compiler check is the six
descriptors and their generated outputs. Full author-source migration also
requires moving the applicable production controls to those outputs and
verifying the states currently supplied by the compatibility styles.
On the Native legacy path `presets.Imported` applies CSS overrides to a
`Preset`, whose existing renderer calls `Preset.Kit` for its private widget
paint catalog. Retirement needs a scoped adapter or distinct optional
legacy rendering entry that preserves those saved theme effects.
[Theme inventory](library-inventory.md#theme-sources-and-compatibility) ·
[Source authority requirements](specs/general-purpose-multitheme-library.md#4-主题作者模型与生成链)

## Real desktop baseline

The public Linux x64 DEBs for DezirClip `v0.3.0-beta.1` were downloaded
from the release and matched the reported SHA-256 digests. Each desktop
was extracted and run by the product's existing isolated X11 harness at
`9235558e`, with its own release CLI and Service. The harness started a new
Xvfb display, Openbox, D-Bus session, temporary home and synthetic
database. The host was WSL2 Linux 6.18.58.1, x86-64, Intel Core Ultra 9
275HX with 31 GiB visible memory. The fixture used Xvfb 21.1.12, Openbox
3.6.1, GTK 4.14.5, WebKitGTK 2.52.6, AT-SPI 2.52.0, Noto CJK and Python
3.12.3. Both fixture commands exited zero.

| Edition | Observed condition | First baseline result |
| --- | --- | --- |
| MyGo Native, running Service | 112 seeded rows, 40-row initial page and 20 ms poll interval | 1,550.71 ms first editable history, 1,680.78 ms wheel pagination over 20 inputs, 12 searches between 8.24 and 19.69 ms, 95.37 ms to reopen the same window |
| Tauri, embedded Host | 160 seeded rows, startup-only check and 20 ms poll interval | 766.71 ms to first observe the WebKit content process, 771.60 ms to first observe a mapped window, 1,460.67 ms to observe the mapped window with accessible search and history |

The initial baseline is one independent launch per edition and retains
raw timing and process snapshots. Collection ran without a dedicated quiet
host. It establishes fixture viability on the published bytes. A
regression threshold requires repeated observations. The older
`c9834d80` R8 archives cover
matched product-history runs at different revisions. No matched
comparison is claimed for the current candidate.
[Product fixture and R8 results](https://github.com/qiyuanhuakai/dezirclip/blob/9235558edc5c7e8bc05aa2c0e87bcd1ea4851bef/docs/architecture-remaining-work.md) ·
[A22 scope decision](specs/general-purpose-multitheme-library.md#12-验收范围调整)

## Matched Tauri startup sample

The public `f388d5da` baseline and the sealed `9235558e` candidate both
used the candidate's exact Linux x64 CLI. The native candidate package
also supplied the shared Service for the Go comparisons. Package and
binary hashes matched the published release and the candidate receipt.
Every Tauri launch used a fresh profile, software rendering, the same
160-entry corpus and a private X11 session. Before and after the run, the
two harness inputs matched their original SHA-256 digests. Five serial
waves ran in baseline, candidate, candidate, baseline order, with ten
launches per arm. [Candidate package receipt](https://github.com/qiyuanhuakai/dezirclip/actions/runs/47890098303) ·
[Installed runtime verification](https://github.com/qiyuanhuakai/dezirclip/actions/runs/47892464518)

| Observation | Baseline p50 / p95, ms | Candidate p50 / p95, ms |
| --- | ---: | ---: |
| WebKit content process appears | 591.97 / 638.57 | 594.19 / 630.11 |
| X11 main window maps | 596.24 / 643.16 | 599.35 / 636.09 |
| Mapped window with accessible search and latest row | 1,256.23 / 1,350.19 | 1,269.10 / 1,423.23 |
| Window mapping to accessible readiness | 654.09 / 743.18 | 669.51 / 808.52 |
| Time spent in AT-SPI scans | 842.53 / 927.98 | 845.14 / 1,004.50 |

The current product showed a 73.04 ms increase in observed startup
readiness p95 in this sample. The absolute figures include D-Bus and
accessibility polling. The two product packages differ in code beyond the
library revision. Treat these as product startup observations on this
fixture. The archive `g7-x11-abba-receipts.tar.gz` preserves the 20
successes, their serial start and end times, and the original
MyGo comparison's stopped arm. Its SHA-256 is
`1edf4a87063f4f9d6cd51bc8ee224cf8099bfbbe29a74f5caafb544e57481174`.

## Linux native accessible text editing

The original Native history fixture requires the search field to expose
AT-SPI `EditableText` before reporting interactive startup. The
`9235558e` arm stopped on that requirement while the mapped window and
seeded history were visible. The failed arm is retained without a startup
timing result.

In a separate functional check, actual XTest click and keyboard input
selected the same exact synthetic row in the public baseline and candidate.
The published MyGO v0.11.1 input also accepted `SetTextContents` via
AT-SPI and selected a different exact row. On pinned MyGO v1.0.0-beta.2,
the GTK4 virtual input advertised focused and editable states, read back the
physically typed text and continued to export `Accessible`, `Component`
and `Text` after focus. A direct `SetTextContents` call returned a missing
interface error, leaving text and results in the previous state. The
functional archive `g7-x11-search-bridge.tar.gz` has SHA-256
`ef5f6cc15b39c8aaec44dcfe1aca2b2c27be526190a514ea91f0625b3c9597ca`.

The GTK bridge installs the `EditableText` interface for a `GtkEditable`
or `GtkTextView`. MyGO represents its virtual text as a non-widget
`GtkAccessibleText` GObject. A toolkit fix would require a rooted
editable widget proxy, or a toolkit-owned AT-SPI adapter, that forwards
authorized edits to the same Go input and preserves IME and disposal
behavior. Current keyboard search and text inspection work through the
existing bridge. Direct accessible text mutation remains open.
[GTK 4.14.5 bridge](https://github.com/GNOME/gtk/blob/4.14.5/gtk/a11y/gtkatspieditabletext.c) ·
[GtkEditable prerequisite](https://docs.gtk.org/gtk4/iface.Editable.html) ·
[MyGO beta.2 accessibility bridge](https://github.com/egoist/mygo/blob/5a4a5d184b8baa1fe4917e4c28d6000d839cf873/internal/linux/surface_access.go) ·
[MyGO beta.6 accessibility bridge](https://github.com/egoist/mygo/blob/v1.0.0-beta.6/internal/linux/surface_access.go)

## Native physical history sample

The separate physical-input variant retained the latest seed row check,
used XTest to exercise the editable field in both versions, and required
the exact filtered row after each of twelve searches. It normalized the
wheel point through the app's existing clipped control geometry helper and
checked the pointer's window ancestry. The candidate's raw GTK4 AT-SPI
screen point `[175, 12]` fell outside the measured window. The normalized
point `[640, 496]` hit that window. The original wheel fixture stopped
before pagination when it used the reported point. With the verified hit
point, both editions loaded the next page.

The serial run stopped at candidate arm 15 after 14 successful arms.
That arm paged and completed all twelve searches. It timed out waiting for
the latest seed row to become visible after clearing the query. The archive
retains all earlier arms, the stopped arm, the exact executable digests and
the measurement variant. Comparing the package versions includes different
MyGO builds and toolkit patches, which the older same-toolkit comparison
guard intentionally rejects. The partial physical archive
`g7-x11-native-wheel-abba.tar.gz` has SHA-256
`b987821dd79fd62f472756b8b17abf0729c61448bd2288962710ef5957908ebb`.

The original failure was reproduced on the ninth isolated diagnostic
launch. The input was empty and unfiltered rows 72–84 were visible at
the deadline. Scrolling up reached row 112. The old result, row 82,
had become an anchor inside the correctly reloaded history. A separate
production-view test reproduced the same race against formal
`v0.6.2` with one empty layout frame before the read completed. It
reported first visible index 30 where index 0 was expected.

DezirClip `4fd3e44b` reapplies the reset when the first current page
for a changed filter is accepted. The same test passes and verifies
that an ordinary retained history refresh preserves position. Both
Go package test suites passed with formal `v0.6.2`. The diagnostic
archive `g7-9235-query-clear-diagnostic.tar.gz` retains the ninth
launch and its scroll-up recovery. Its SHA-256 is
`e2b927c30b6d519cd1ab57e1ec667ae8fe017df4d0651bdfc2bee5e190c24d2b`.

The standard Linux x64 build of `4fd3e44b`, with published Native and
Presets `v0.6.2`, also passed three isolated X11 functional runs. Each
run used physical keyboard input to clear the search for row 82 and
recovered the newest row 112 in the original window. The build identity,
proof and logs are in `g7-4fd3-query-clear-live.tar.gz`, SHA-256
`57a6eb909906a3ac78f1e73c68f97f6d3f65891c17b0c97501ff70bfc8eaac66`.

## Scoped Web bundle

An independent project installed the official React `v0.6.1` tgz,
provided a project name field and a save button, and loaded the published
FlatWhite recipe and core CSS. The archive matched its published
SHA-256. Vite 7.3.3 on Node 22.23.5 emitted 201,597 bytes of JavaScript
and 22,785 bytes of CSS. Their gzip sizes are 63,853 and 4,206 bytes.
The retained Rollup modules include the scoped field, button and theme.
Fuse.js, Framer Motion, React Select, Virtuoso and the media and
virtualized history components are absent from the emitted JavaScript.
These measurements include React and the app's own code. Microsoft Edge
159.0.4402.48 accepted an edited project name and saved it without a
page exception.
[Public React archive receipt](https://github.com/qiyuanhuakai/deziro-ui/actions/runs/47823760910)
