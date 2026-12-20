# Deziro UI licensing

This checkout follows the file-level rules below. Published tags through
[v0.8.0](https://github.com/qiyuanhuakai/deziro-ui/blob/v0.8.0/LICENSE.md)
retain their original notices. In particular, the Native module and the
three original JSON recipes in v0.7.4 through v0.8.0 were released under MIT.

## Original code and designs

Copyright (c) 2026 qiyuanhuakai. The following work is available under
**`LicenseRef-MITNC-1.0 OR GPL-3.0-only`** at the recipient's option.
See [both license texts](packages/ui-native/LICENSE).

* **MITNC-1.0** is the [MIT + NO CLAUDE license](https://github.com/the-shop/mitnc).
  Its exclusion applies to Anthropic and the other parties defined in the
  license. Redistributors using this option must retain its notice and terms.
* **GPL-3.0-only** is an independent alternative. GPL projects including
  DezirClip may choose the GNU GPL version 3 without the MITNC exclusion.
  This option carries the complete rights and conditions of GPLv3.

This choice covers `packages/ui-native/` except third-party notices, the
original recipes and skin data below, `examples/native/`, the Harbor
descriptor and compiled copies, and the project's own Go, JavaScript and
test files marked with that SPDX expression. It also covers the original
schemas in `design/` and the examples in `scripts/fixtures/theme-author/`.
The choice only covers the files and contributions listed here.

## Themes

| Author data | IDs | Distributed data | License |
| --- | --- | --- | --- |
| [FlatWhite](design/theme-recipes/flatwhite.json), [Liquid Glass](design/theme-recipes/liquid-glass.json), [Sci-Fi](design/theme-recipes/scifi.json) | `macos`, `liquid-glass`, `scifi` | Native, Go Presets and React | MITNC-1.0 or GPL-3.0-only |
| [Cove](design/theme-recipes/cove.json), [Folio](design/theme-recipes/folio.json) and [their control and material definitions](design/native-skins/) | `cove`, `folio` | Native and Go Presets | MITNC-1.0 or GPL-3.0-only |
| [Retro](design/theme-recipes/retro.json), [Mica](design/theme-recipes/mica.json), [Acrylic](design/theme-recipes/acrylic.json) | `retro`, `mica`, `acrylic` | Go Presets and React | GPL-3.0-only |

The [Native themes](packages/ui-native/themes/) package embeds the five
original designs. [Go Presets](packages/ui-presets/recipes/) includes all
eight. [React](packages/ui-react/src/recipes/) and its archive include
the six shared recipes. The compiler produces these JSON files from the
author descriptors before reading any shared desktop appearance data.
Keep the relevant notices with redistributed files. Mixed recipe directories
carry both alternative texts for the original designs in `LICENSE-ORIGINALS`.

## GPL and third-party material

* The [React code and CSS](packages/ui-react/LICENSE), React examples
  excluding the Harbor data, [Go Presets catalogs](packages/ui-presets/LICENSE),
  gallery tooling and comparison material retain their existing GPL notices.
  Some Go loaders are separately marked. The full distribution includes
  GPL material and should use the GPL option for the original parts.
* Legacy CSS, `design/web-desktop/`, `design/native-palette.json`,
  `design/native-*-appearance.json`, `design/web-*-appearance.json` and
  their generated compatibility data retain their GPL notices. This
  includes records named after the original designs.
* The WebView components and Web-derived catalogs come from
  [DezirClip](https://github.com/qiyuanhuakai/dezirclip), which builds on
  [tiez-clipboard](https://github.com/jimuzhe/tiez-clipboard).
* [Lucide and Feather](packages/ui-native/internal/glyphs/icons/LICENSE)
  and all other third-party works retain their own terms. The alternative
  grant above does not replace their licenses.
