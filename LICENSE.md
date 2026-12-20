# Licenses

## Portable theme recipes

The following file-specific licenses apply to the author JSON and its
compiled copies in this checkout. They take precedence over the package
defaults below. Releases through v0.7.3 keep their original notices.

| Theme | Source under `design/theme-recipes/` | Compiled file | License |
| --- | --- | --- | --- |
| FlatWhite | `flatwhite.json` | `macos.json` | [MIT](packages/ui-native/LICENSE) |
| Liquid Glass | `liquid-glass.json` | `liquid-glass.json` | [MIT](packages/ui-native/LICENSE) |
| Sci-Fi | `scifi.json` | `scifi.json` | [MIT](packages/ui-native/LICENSE) |
| Retro, Mica, Acrylic | `retro.json`, `mica.json`, `acrylic.json` | Same filenames | [GPL-3.0-only](packages/ui-presets/LICENSE) |

Copyright (c) 2026 qiyuanhuakai for the three original MIT recipes.
[Native themes](packages/ui-native/themes/) contains only these three.
The [Go preset recipes](packages/ui-presets/recipes/), [React source recipes](packages/ui-react/src/recipes/)
and React archive's `dist/recipes/` contain all six. Include the MIT copyright
and permission notice with copies of the MIT recipes. Each mixed recipe
directory provides it as `LICENSE-MIT`.

The [compiler](scripts/compile-builtin-themes.mjs) renders each portable JSON
directly from one author file before reading shared appearance data. The MIT
grant for these recipes excludes legacy CSS, shared Web control styles,
Native compatibility palettes and detailed desktop appearance catalogs,
including entries named after the three original themes.

## Package defaults and exceptions

| Path | License |
| --- | --- |
| `examples/react/` excluding theme data | [GNU GPL version 3](packages/ui-react/LICENSE) |
| `examples/native/`, `examples/harbor.json` and both compiled Harbor copies | [MIT](packages/ui-native/LICENSE) |
| `packages/ui-react/` | [GNU GPL version 3](packages/ui-react/LICENSE) |
| `packages/ui-native/` | [MIT](packages/ui-native/LICENSE) |
| `packages/ui-presets/` | [GNU GPL version 3](packages/ui-presets/LICENSE) |
| `design/` | [MIT](packages/ui-native/LICENSE), with the theme data exceptions below |
| `packages/ui-presets/recipes.go` and `packages/ui-presets/recipes/read.go` | [MIT](packages/ui-native/LICENSE) for the loader source. The latter embeds all six recipes. |
| `design/theme-recipes/` | Per file as listed above |
| `design/native-palette.json`, `design/native-*-appearance.json`, `design/web-*-appearance.json` and `design/web-desktop/` | [GNU GPL version 3](packages/ui-presets/LICENSE) |
| `scripts/compile-theme.mjs`, `scripts/compile-builtin-themes.mjs`, `scripts/native-appearance.mjs`, `scripts/compile-native-palette.mjs`, `scripts/compile-native-*-appearance.mjs`, `scripts/review-legacy-theme.mjs` and `scripts/fixtures/theme-author/` | [MIT](packages/ui-native/LICENSE) |
| Gallery tooling in `scripts/` and comparison material in `docs/` | [GNU GPL version 3](packages/ui-react/LICENSE) |

The WebView components and Web-derived preset catalogs come from [DezirClip](https://github.com/qiyuanhuakai/dezirclip), which builds on [tiez-clipboard](https://github.com/jimuzhe/tiez-clipboard). FlatWhite, Liquid Glass, and Sci-Fi are original designs by qiyuanhuakai. Retro, Mica, and Acrylic build on upstream styles. The Native desktop appearance sources and generated catalogs preserve that provenance.

The native module includes [Lucide and Feather icon notices](packages/ui-native/internal/glyphs/icons/LICENSE). Other dependencies retain their own licenses.
