# Legacy Web desktop appearance

This is an independent GPL compatibility surface. The six source documents serve the historical showcase and the explicit `desktop-widgets.css` export. They do not define portable themes, Native paint or the default React theme. No new preset, widget or cross-renderer feature should be authored here.

| Owner | Scope |
| --- | --- |
| `design/theme-recipes/*.json` | Shared semantic colors (including status roles), metrics and component recipes |
| `design/web-*-appearance.json` and their compilers | Web renderer extensions. Generated semantic sections and Liquid Glass scrollbars in this directory are mirrors. Edit the JSON, never the mirrors. |
| Remaining rules in these six CSS documents | Original desktop-only selectors, geometry, shadows and interaction states for legacy consumers |
| `scripts/legacy-desktop.mjs` and `compile-desktop-widgets.mjs` | Update mirrors and emit the allowed widget subset, scoped by the desktop opt-in attribute. No reverse import into recipes. |

Run `node scripts/compile-builtin-themes.mjs --check` to check both outputs. The compatibility export remains supported independently of the 0.7 removal of the global loader.
