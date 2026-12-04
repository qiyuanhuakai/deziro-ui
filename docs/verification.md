# Verification

Run the legacy profile with Go 1.27.3, Node and the pinned pnpm version.

```sh
pnpm install --frozen-lockfile
pnpm exec playwright install chromium
pnpm run verify:legacy
```

The hosted Linux job includes Chromium's system dependencies. Set
`PLAYWRIGHT_CHROMIUM_CHANNEL` to use an installed Chrome or Edge for a local run.
Set `DEZIRO_GO` to select a Go executable outside PATH.

The legacy profile builds the React package, type-checks the showcase, checks
the generated tokens, tests both Go modules, and runs the following existing
component comparisons in FlatWhite light and dark.

| Fixture | States covered |
| --- | --- |
| Clipboard search | Default and selected |
| Settings toggle | Off and on |
| Scroll to top | Default and hover |

All twelve cases require the actual React browser and native gallery renderer.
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

Runtime baselines for first presentation, theme switching, scroll, overlays,
idle resources and packaged dependency size are pending. The gallery timings
measure verification commands. Native window latency and resource use require
a live desktop session.

## Independent consumers

Run `pnpm run verify:consumers` after the React build. It compiles and runs
separate Go modules for the MIT controls and the legacy Kit with presets. The
MIT dependency graph excludes both the legacy UI and the GPL preset module.
The React fixture installs a locally packed archive, checks the exported
TypeScript declarations and edits a project form in a browser. It also checks
the existing input export and confirms the core stylesheet leaves the host's
body margins alone.

Both Go fixtures and the packed React consumer passed on Windows. Scoped themes,
floating components and expanded primitive coverage remain under the
[architecture specification](specs/general-purpose-multitheme-library.md).
