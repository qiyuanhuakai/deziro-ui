# Deziro UI

Deziro UI 为 React 和 MyGo Native 提供桌面控件与组合组件。使用同一份主题配方，在两个渲染器中切换颜色、字体、控件尺寸和材质。应用负责数据、授权和保存。

[组件能力表](docs/components.md) · [主题作者指南](docs/authoring.md) · [平台与降级](docs/support.md) · [0.7 迁移指南](docs/migration-0.7.md)

## 从示例开始

选择一个目录复制到空文件夹，按其中的 README 运行。两个示例使用公开的 v0.7.2 和同一份 [Harbor 主题](examples/harbor.json)。试试输入书名、切换明暗、添加条目、用菜单反转顺序，再打开清空确认框。

| [React 阅读清单](examples/react) | [MyGo Native 阅读清单](examples/native) |
| --- | --- |
| ![React 浅色阅读清单](docs/starters/react-light.png) | ![MyGo Native 浅色阅读清单](docs/starters/native-light.png) |

<details>
<summary>查看深色模式</summary>

| React | MyGo Native |
| --- | --- |
| ![React 深色阅读清单](docs/starters/react-dark.png) | ![MyGo Native 深色阅读清单](docs/starters/native-dark.png) |

</details>

## 选择入口

| 需求 | React | MyGo Native |
| --- | --- | --- |
| 表单、按钮、菜单和弹窗 | [controls](packages/ui-react/README.md) 与 `styles/core.css` | [controls.Kit](packages/ui-native/README.md) |
| 列表、卡片、搜索与选择 | `/patterns` | `patterns` |
| 自定义主题 | `ThemeRoot` 与编译后的 JSON | `ReadCompiledTheme`、`Kit(mode)`、`Scope` |
| 桌面组合 | 按需启用桌面外观 | [desktop.FromRecipe](packages/ui-native/README.md#bind-a-portable-desktop-theme) |
| 维护旧用户主题 | [兼容与迁移](docs/legacy-theme-migration.md) | `presets.Imported` 与 `CSSStyles` |

0.8.0 的 [Native 外观扩展](docs/native-skins.md) 支持开关、工具栏、搜索、选项卡和卡片变体。应用可以单独选择窗口材质，或按需要继承预设尺寸。原有 `desktop.FromRecipe` 接口继续可用。

0.7.4 将平白、Liquid Glass 和 Sci-Fi 的独立主题配方按 MIT 授权，Native 应用可直接使用这三套主题。版本差异和实验能力见[支持矩阵](docs/support.md)。

| 导出 | 用途 | 许可证 |
| --- | --- | --- |
| [`@deziro/ui-react`](packages/ui-react) | React 组件和 CSS | [GPL‑3.0](packages/ui-react/LICENSE) |
| [`packages/ui-native/controls`](packages/ui-native/controls) 和 [`patterns`](packages/ui-native/patterns) | Go 原生基础控件与组合，带标准浅色与深色样式 | [MIT](packages/ui-native/LICENSE) |
| [`packages/ui-native/theme`](packages/ui-native/theme) | Go 主题类型、调色板和样式接口 | [MIT](packages/ui-native/LICENSE) |
| [`packages/ui-native/themes`](packages/ui-native/themes) | 平白、Liquid Glass、Sci‑Fi 的独立 JSON 配方，含 React 与预设包中的相同副本 | [MIT](packages/ui-native/LICENSE) |
| [`packages/ui-presets`](packages/ui-presets) | 六套合集、共享桌面外观与兼容数据。独立配方按文件声明授权 | [GPL‑3.0](packages/ui-presets/LICENSE)，[例外说明](LICENSE.md) |

## 使用

### React WebView

```sh
pnpm add https://github.com/qiyuanhuakai/deziro-ui/releases/download/v0.8.0/deziro-ui-react-0.8.0.tgz
```

```tsx
import "@deziro/ui-react/styles/core.css";
import { Button } from "@deziro/ui-react/controls";
import { ThemeRoot } from "@deziro/ui-react/theme";
import flatWhite from "@deziro/ui-react/recipes/macos.json";

export function ProjectActions({ onSave }: { onSave: () => void }) {
  return <ThemeRoot theme={{ ...flatWhite.modes.light, mode: "light" }}>
    <Button tone="primary" onClick={onSave}>保存</Button>
  </ThemeRoot>;
}
```

组件接受应用传入的状态和回调。适合 React 19 和能处理 CSS 导入的 Web 构建环境。

### MyGo Native

```sh
go get github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls@v0.8.0
```

```go
package main

import (
    "github.com/egoist/mygo/ui"
    "github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls"
)

var name = ui.NewSignal("Project")

func projectField() {
    c := ui.Current()
    kit := controls.Kit{}
    kit.Field(c, name, controls.FieldOptions{Label: "Project name"})
}
```

原生组件使用 MyGO v1.0.0-beta.2，布局由 `ui.View(projectField)` 挂载，交互状态通过 `ui.Signal` 更新。Linux 运行环境需要 GTK 4.14 或以上。

使用自己的主题时，向 `controls.NewKit` 传入语义颜色，也可以通过 `controls.ReadCompiledTheme` 读取配方。

v0.7.4 新增了 [MIT 主题入口与示例](packages/ui-native/README.md#use-an-original-mit-theme)。用 `themes.Read("macos")` 读取平白配方，再交给 `controls.ReadCompiledTheme` 和 `Kit("light")`。整个过程只需 `ui-native`。

需要六套主题合集或旧版桌面外观时，可额外安装 GPL 预设模块。

```sh
go get github.com/qiyuanhuakai/deziro-ui/packages/ui-presets@v0.8.0
```

## 主题

六套主题均提供浅色与深色模式。下表适用于 v0.7.4 起的独立配方。已发布的 v0.7.3 及更早版本保留原有许可声明。

| 主题 | ID | 独立配方许可 |
| --- | --- | --- |
| 平白（FlatWhite）、Liquid Glass、Sci‑Fi | `macos`、`liquid-glass`、`scifi` | MIT，作者为 qiyuanhuakai |
| Retro、Mica、Acrylic | `retro`、`mica`、`acrylic` | GPL-3.0-only，沿用上游样式 |

分发原创配方时请附上 [MIT 许可全文](packages/ui-native/LICENSE)。React 组件、共用 CSS 和 Native 桌面外观数据继续使用 GPL。

## 组件对照

[查看 DezirClip 迁移对照图](docs/comparisons/README.md)。这里保留平白和 Liquid Glass 的明暗两种模式，以及旧页面、快捷键、卡片和工具栏的历史对照。当前接入以[组件能力表](docs/components.md)为准。

## 构建与验证

安装依赖后执行 `pnpm dev` 打开组件目录。使用 `?fixture=gallery` 或页面上的 **Migration gallery** 查看历史布局。设计决策与交付状态见 [DUI-ARCH-001](docs/specs/general-purpose-multitheme-library.md) 和 [G0–G7 记录](docs/verification.md#implementation-status)。

```sh
pnpm install --frozen-lockfile
pnpm exec playwright install chromium --only-shell
pnpm run build:react
go -C packages/ui-native test ./...
go -C packages/ui-presets test ./...
go -C packages/ui-presets build -o ../../dzc-ui-gallery ./cmd/dzc-ui-gallery
node scripts/compare-ui-components.mjs native=./dzc-ui-gallery examples=all
node scripts/write-ui-comparison-images.mjs 'results=/path/to/result-directory'
node scripts/write-ui-comparison-images.mjs 'results=/path/to/result-directory' theme=macos mode=dark output=docs/comparisons/macos-dark
node scripts/write-ui-comparison-images.mjs 'results=/path/to/result-directory' theme=liquid-glass mode=light output=docs/comparisons/liquid-glass-light
node scripts/write-ui-comparison-images.mjs 'results=/path/to/result-directory' theme=liquid-glass mode=dark output=docs/comparisons/liquid-glass-dark
```

运行 `pnpm run verify:legacy` 检查历史用例和跨主题状态，运行 `pnpm run verify:legacy --all-themes` 检查六种主题明暗模式下的 1,080 项对照。运行 `pnpm run verify:consumers` 检查独立项目对安装包的使用。范围与限制见[验证说明](docs/verification.md)。

将 `results` 改为对照脚本输出的目录。Windows 下为原生图集程序使用 `dzc-ui-gallery.exe`。

查看 [许可证范围与第三方声明](LICENSE.md)。
