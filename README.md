# Deziro UI

用 Go 写桌面应用，在 MyGo Native 中组合表单、表格、树和浮层。Native 是主要开发方向，提供八套主题。独立维护的 React 包提供六套主题，和 Native 共享基础控件语义及可移植配方。

[组件能力表](docs/components.md) · [原生组件浏览器](docs/explorer.md) · [主题作者指南](docs/authoring.md) · [平台支持](docs/support.md) · [从 0.9 升级](docs/migration-0.10.md)

## 先试用组件

安装 Go 1.27.3 或更高版本，在有图形桌面的系统中运行以下命令。Linux 需要 GTK 4.14 或以上版本。

```sh
go run github.com/qiyuanhuakai/deziro-ui/packages/ui-presets/cmd/deziro-explorer@v0.10.4
```

在 Explorer 中搜索组件，点击示例并切换主题。可以检查键盘焦点、缩放和高对比度下的表现，打开本地 `.dezirotheme` 主题包，或复制当前示例的 Go 代码。

![Explorer 中的音量旋钮、可搜索的组件目录和右侧预览参数](docs/explorer/volume.png)

## 第一个 MyGo 窗口

在空目录中创建项目。只用原创主题时，安装 `ui-native` 即可。

```sh
go mod init example.org/project
go get github.com/qiyuanhuakai/deziro-ui/packages/ui-native/dui@v0.10.4
```

把下面的内容保存为 `main.go`，执行 `go run .`。窗口会跟随系统切换明暗。把输入值放在主题作用域之外可以在切换后保留用户的编辑。

```go
package main

import (
    "log"

    "github.com/egoist/mygo"
    s "github.com/egoist/mygo/style"
    "github.com/egoist/mygo/ui"
    "github.com/qiyuanhuakai/deziro-ui/packages/ui-native/dui"
)

func main() {
    kit, err := dui.New(dui.Options{Theme: "cove", Mode: dui.System})
    if err != nil { log.Fatal(err) }
    name := ui.NewSignal("Harbor")
    view := func() {
        kit.Scope(func() {
            k := dui.Current()
            ui.Column().Style(s.Width(s.Fill), s.Grow(1), s.Gap(12), s.Padding(24),
                s.Background(k.Controls().Theme(ui.Current()).Background)).Children(func() {
                ui.Text("项目名称")
                k.TextField(name, "项目名称").Style(s.Width(s.Fill))
                k.PrimaryButton("重置名称").OnClick(func() { name.Set("Harbor") })
            })
        }).Style(s.Width(s.Fill), s.Height(s.Fill))
    }
    mygo.App.WhenReady(func() {
        mygo.NewWindow(mygo.WindowOptions{
            Title: "Deziro UI", Width: 420, Height: 220, Content: ui.View(view),
        })
    })
    if err := mygo.App.Run(); err != nil { log.Fatal(err) }
}
```

`dui.Current()` 在构建子组件时读取最近的主题、控件配方和桌面外观。自定义组件可以像[音量旋钮](examples/native/cmd/knob)一样声明带命名空间的部件。需要全部八套主题时，在 `dui.Options` 中设置 `Resolve: native.Skin`，见[预设模块](packages/ui-presets)。

## 从示例开始

选择一个目录复制到空文件夹，按其中的 README 运行。两个示例使用公开的 v0.10.4 和同一份 [Harbor 主题](examples/harbor.json)。试试输入书名、切换明暗、添加条目、用菜单反转顺序，再打开清空确认框。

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
| 表单、按钮、菜单和弹窗 | [controls](packages/ui-react/README.md) 与 `styles/core.css` | [dui](packages/ui-native/README.md) 或 `controls.Kit` |
| 列表、卡片、搜索与选择 | `/patterns` | `patterns` |
| 自定义主题 | `ThemeRoot` 与编译后的 JSON | `ReadCompiledTheme`、`Kit(mode)`、`Scope` |
| 桌面组合 | 按需启用桌面外观 | [desktop.FromRecipe](packages/ui-native/README.md#bind-a-portable-desktop-theme) |
| 维护旧用户主题 | [兼容与迁移](docs/legacy-theme-migration.md) | `presets.Imported` 与 `CSSStyles` |

**MyGo Native 提供八套主题**，React 提供六套。澄湾和折页为 Native 专属。使用预设包的应用请同步更新两个 Go 模块。版本差异和实验能力见[支持矩阵](docs/support.md)。

| 导出 | 用途 | 许可证 |
| --- | --- | --- |
| [`@deziro/ui-react`](packages/ui-react) | React 组件和 CSS | [GPL‑3.0](packages/ui-react/LICENSE) |
| [`packages/ui-native/dui`](packages/ui-native/dui) | Native 主题作用域与通用控件入口 | [MITNC-1.0 或 GPLv3](packages/ui-native/LICENSE) |
| [`packages/ui-native/controls`](packages/ui-native/controls) 和 [`patterns`](packages/ui-native/patterns) | Go 原生基础控件与组合，带标准浅色与深色样式 | [MITNC-1.0 或 GPLv3](packages/ui-native/LICENSE) |
| [`packages/ui-native/theme`](packages/ui-native/theme) | Go 主题类型、调色板和样式接口 | [MITNC-1.0 或 GPLv3](packages/ui-native/LICENSE) |
| [`packages/ui-native/themes`](packages/ui-native/themes) | 五套原创主题，包含澄湾和折页的原生控件与材质定义 | [MITNC-1.0 或 GPLv3](packages/ui-native/LICENSE) |
| [`packages/ui-presets`](packages/ui-presets) | 八套预设、共享桌面外观与兼容数据。独立配方按文件声明授权 | [GPL‑3.0](packages/ui-presets/LICENSE)，[例外说明](LICENSE.md) |

## 使用

### React WebView

```sh
pnpm add https://github.com/qiyuanhuakai/deziro-ui/releases/download/v0.10.4/deziro-ui-react-0.10.4.tgz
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

### 已有 MyGo 项目

v0.10.4 使用 MyGo v1.0.0-beta.17。选择 `dui.System` 后，系统明暗切换会保留正在输入的拼音、光标位置与焦点。[查看升级说明](docs/migration-0.10.md)。

已有 `controls`、`patterns` 和 `desktop` 调用可继续使用。普通下拉框支持键盘导航和自动滚动，长列表按视口创建选项。按钮忙碌、校验失败等状态会同步到辅助功能树。

使用自己的主题时，向 `controls.NewKit` 传入语义颜色，也可以通过 `controls.ReadCompiledTheme` 读取配方。

[原创主题入口](packages/ui-native/README.md#use-an-original-theme)无需安装预设合集。用 `themes.Read("macos")` 读取平白配方，再交给 `controls.ReadCompiledTheme` 和 `Kit("light")`。整个过程只需 `ui-native`。

使用完整的主题合集时，额外安装预设模块。

```sh
go get github.com/qiyuanhuakai/deziro-ui/packages/ui-presets@v0.10.4
```

## 主题

八套 MyGo 主题都有可导出的配方和皮肤。`native.CompileSkin` 可以独立组合控件、材质和明暗配色。作者能为卡片和分组添加自定义轮廓、渐变、纹理、内外阴影、关键帧和受限表达式。通过 [鸢尾笔记示例](docs/native-packages.md) 可以离线创建、打开和截图验证 `.dezirotheme`，无需启动 DezirClip。React 继续提供六套主题。

v0.8.4 更新了澄湾。普通卡片、紧凑卡片和窗口共用 16 DIP 圆角，置顶标记向内收。`blur` 材质为自定义背景图加入柔光扩散。宿主提供窗后合成时，请沿窗口圆角裁切，并关闭额外的系统描边和底色。详见[窗口合成指南](docs/native-skins.md#window-composition)。

v0.8.3 重新设计了科幻主题。浅色使用冰蓝底和深青色控件，深色使用藏蓝底和亮青色控件。网格顶栏、切角卡片和选中刻度由组件绘制。已有项目继续使用 `scifi`，重新加载新版配方即可。

八套 MyGo 预设均有浅色和深色。通过 `recipes.IDs()` 读取完整目录，`native.Desktop(id, mode, options, focus)` 创建桌面控件。新主题可用 `native.Skin(id)` 取得窗口材质。详见[预设指南](packages/ui-presets/README.md)。

| 附带 Native 皮肤的预设 | 材质 | 控件 |
| --- | --- | --- |
| [科幻 · Sci-Fi](design/native-skins/scifi.json) | 实色，无模糊 | 网格顶栏、切角卡片、0/1 开关。另有 [React 配方](design/theme-recipes/scifi.json) |
| [澄湾 · Cove](design/native-skins/cove.json) | 背景模糊，支持不透明回退 | 胶囊搜索框、圆形工具键、双位开关、浮起卡片 |
| [折页 · Folio](design/native-skins/folio.json) | 实色纸面，无模糊 | 下划线搜索框、无框工具键、方形勾选框、分隔线列表 |

| 主题 | ID | 独立配方许可 |
| --- | --- | --- |
| 平白（FlatWhite）、Liquid Glass、Sci‑Fi、澄湾、折页 | `macos`、`liquid-glass`、`scifi`、`cove`、`folio` | MITNC-1.0 或 GPL-3.0-only，作者为 qiyuanhuakai |
| Retro、Mica、Acrylic | `retro`、`mica`、`acrylic` | GPL-3.0-only，沿用上游样式 |

原创代码和配方可选择 [MITNC-1.0 或 GPL-3.0-only](packages/ui-native/LICENSE)。GPL 项目选择 GPLv3 时，无须附加 MITNC 的排除条款。React 组件、共用 CSS 和原有桌面外观数据保留 GPL。v0.8.0 及更早版本保留各自的授权。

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

运行 `pnpm run verify:legacy` 检查历史用例和跨主题状态，运行 `pnpm run verify:legacy --all-themes` 检查六套跨端主题明暗模式下的 1,080 项对照。运行 `pnpm run verify:consumers` 检查独立项目对安装包的使用。范围与限制见[验证说明](docs/verification.md)。

将 `results` 改为对照脚本输出的目录。Windows 下为原生图集程序使用 `dzc-ui-gallery.exe`。

查看 [许可证范围与第三方声明](LICENSE.md)。
