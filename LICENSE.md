# Licenses

| Path | License |
| --- | --- |
| `examples/react/` excluding theme data | [GNU GPL version 3](packages/ui-react/LICENSE) |
| `examples/native/`, `examples/harbor.json` and both compiled Harbor copies | [MIT](packages/ui-native/LICENSE) |
| `packages/ui-react/` | [GNU GPL version 3](packages/ui-react/LICENSE) |
| `packages/ui-native/` | [MIT](packages/ui-native/LICENSE) |
| `packages/ui-presets/` | [GNU GPL version 3](packages/ui-presets/LICENSE) |
| `design/` | [MIT](packages/ui-native/LICENSE), with the theme data exceptions below |
| `design/theme-recipes/` | GPL as declared by each theme |
| `design/native-palette.json`, `design/native-*-appearance.json` and `design/web-*-appearance.json` | [GNU GPL version 3](packages/ui-presets/LICENSE) |
| `scripts/compile-theme.mjs`, `scripts/native-appearance.mjs`, `scripts/compile-native-palette.mjs`, `scripts/compile-native-*-appearance.mjs`, `scripts/review-legacy-theme.mjs` and `scripts/fixtures/theme-author/` | [MIT](packages/ui-native/LICENSE) |
| Gallery tooling in `scripts/` and comparison material in `docs/` | [GNU GPL version 3](packages/ui-react/LICENSE) |

The WebView components and Web-derived preset catalogs come from [DezirClip](https://github.com/qiyuanhuakai/dezirclip), which builds on [tiez-clipboard](https://github.com/jimuzhe/tiez-clipboard). FlatWhite, Liquid Glass, and Sci-Fi are original designs by qiyuanhuakai. Retro, Mica, and Acrylic build on upstream styles. The six native preset catalogs include the shared Web styles. The Native appearance sources preserve that provenance.

The native module includes [Lucide and Feather icon notices](packages/ui-native/internal/glyphs/icons/LICENSE). Other dependencies retain their own licenses.
