# Deziro UI 通用多主题组件库 Spec

**编号：DUI-ARCH-001 · 版本：1.0 · 日期：2026-12-02（北京时间）**

**状态：兼容阶段的实施和验收进行中。** 本规范定义 G0–G7 的目标和退出条件。当前源码、运行证据与待验范围见 [验收进度](../verification.md#implementation-status)。

**固定源码基线：** [deziro-ui 0660fbb111073f65126bd4a498bfaa189dcb6184](https://github.com/qiyuanhuakai/deziro-ui/tree/0660fbb111073f65126bd4a498bfaa189dcb6184)，对应 v0.4.1、packages/ui-native/v0.4.1、packages/ui-presets/v0.4.1 的同一个 peeled commit。

**已知产品消费者：** [DezirClip 7cd1d8fcac516b62fea3e9b07fe2c5c10fb0ac0a](https://github.com/qiyuanhuakai/dezirclip/tree/7cd1d8fcac516b62fea3e9b07fe2c5c10fb0ac0a)。产品控制器提取继续遵循 [DZC-UI-001 / R5d](https://github.com/qiyuanhuakai/dezirclip/blob/852812686270d1bb48955f110f0341d74e3ffd1a/docs/specs/frontend-controller-separation.md)；组件样式与窗口壳的清理与 R5c 协调。

## 0. 产品目标与完成定义

Deziro UI 成为可被不同应用按需使用的多主题桌面组件库：提供 React DOM 与 MyGo Native 两种实现，统一必要的视觉语义和交互合同，保留各自平台的合适实现。使用者可以选择现有主题、创建自己的主题、在同一页面或窗口并存多个主题，并组合完整可用的控件，而无需继承 DezirClip 的页面、查询语言、全局 CSS 或后端连接。

“通用”指公共接口不要求某个产品的数据、页面或存储格式；“多主题”指主题能改变颜色、字体、尺寸、密度、边框、阴影、材质和动效，而不改变控件的语义、授权、业务流程或可访问性结构。

最终必须同时满足：

1. **独立消费：**一个非剪贴板场景的应用仅依赖正式发行包即可实现搜索、文件卡片、列表、菜单、表单和弹窗。
2. **宿主独立：**基础组件导入不改变宿主的 html/body/#root、页面滚动或非库控件样式；窗口皮肤显式选择。
3. **主题独立：**兄弟和嵌套主题、菜单和弹窗有正确的作用域；切换主题保留编辑值、选择、焦点与逻辑滚动锚点，几何变化按 §5.3 调整。
4. **可创作：**新增主题通过版本化主题描述及必要的 renderer 扩展完成，不修改每个组件或增加按主题 ID 分支的逻辑。
5. **交互完整：**核心控件有一致的键盘、焦点、禁用、忙碌、错误和文案合同；低层 surface 与完整控件清楚区分。
6. **持续交付：**现有六主题、两种模式、关键行为和发行包消费有可重复的验证入口；失败、缺项与未验证平台不被写成通过。
7. **迁移闭合：**DezirClip 的已知消费者迁移、旧产品专用 API 退出和兼容政策执行均有证据。

首轮延续 React 19、MyGo v0.10.0、现有 Windows/Linux 路径，以 G0 记录的真实工具链为基线。React 新入口同时用于普通浏览器页面和桌面 WebView。macOS/Swift、第三套 renderer、移动触摸产品和完整 SSR 支持另立扩展范围；中立主题描述为未来实现保留入口，不把未实施平台写成已支持。

本轮交付可用的控件和主题系统。应用状态框架、Host SDK、业务控制器、窗口管理器、操作系统绘制后端及主题市场均由各自项目承担。

## 1. 已验证现状与需要纠正的边界

| 现状 | 证据与处理 |
|---|---|
| 独立发行和消费已经成立 | React tgz、两个 Go 子模块标签和 DezirClip 的版本依赖均存在；保留公开交付方式。见 S1–S3。 |
| 主体接口已有可复用性 | Native HistoryList 接收 Count、Loading、HasMore、Row、OnLoadMore；大量组件只接收状态和回调。保留这些边界。见 S4。 |
| 默认 React 样式接管宿主 | base.css 和部分主题改变 body/#root、禁用全局文字选择并决定窗口边框；迁为局部组件样式和显式 shell。见 S5。 |
| 少量组件拥有产品流程 | AppHeader 决定设置/标签/表情导航；ClipboardSearch 清编辑标签并构造 tag: 查询；这些规则迁到产品侧。见 S6。 |
| 同类交互合同不一致 | ConfirmDialog 是普通 div 遮罩，TagDialog/BackupDialog 已使用原生 modal；整合现有较完整实现。见 S7。 |
| 浮层作用域固定 | ThemedSelect 的 portal 固定到 document.body；补最近的主题/弹窗宿主。见 S8。 |
| 主题生成已有基础 | 6 × 2 模式，每组 338 个 widget 采样对象；这些是生成结果，不直接改成人工主题作者源。见 S9。 |
| Native 基础与 GPL 预设独立 | 保留 ui-native 的 MIT 默认主题和单向依赖；现有主题数据迁格式不改变来源归属。见 S10。 |
| 测试资产有实质内容 | 已有 Go 交互测试、Playwright 状态/几何/像素断言、生成 --check；整合这些资产。见 S11。 |
| 发布验收尚未联通 | 当前树无 workflow，查询时 Actions 运行数为 0；根 package.json 只有 build:react/dev。见 S12。 |

2026-12-02 本轮基线验证：仓库 React build 通过；从 v0.4.1 release 下载的 tgz 在独立 Vite 消费者中通过公开导出类型检查和生产构建。根 TypeScript 检查失败：showcase/form-menu-fixtures.tsx 第 75、76 行的 SettingsSectionCard 缺少必需 children。当前环境没有可用 Go 工具链和已安装的 Playwright Chromium，本轮未重新执行 Native 测试、浏览器交互或真实平台验收。以上结果只代表旧版本基线，不计入新设计完成度。

## 2. 架构决策

| 编号 | 决策 |
|---|---|
| D1 | 保留一个仓库、现有 React 包和两个 Go modules；先通过公开子入口和 Go packages 划分职责，不增加一组独立组件仓库。 |
| D2 | 基础控件负责通用交互；可选 patterns 负责可复用的组合；产品导航、查询语法、格式适配和权限流程属于消费者。 |
| D3 | 六套既有主题继续可用；增加不依赖 GPL 预设的 Native 标准主题作者入口；每个主题只有一个权威作者源。 |
| D4 | 共享的是语义 token、组件状态和必要 recipe；React 与 Native 不强求同一实现或字体逐像素一致。 |
| D5 | 局部主题是默认模型。CSS 资源允许一次加载共享，主题选择、覆盖、浮层和状态归各作用域拥有。 |
| D6 | JSON 描述和样式在加载/编译或主题切换时解析；绘制热路径使用已解析数据。 |
| D7 | 迁移保留有退出条件的兼容入口；新公共实现不得反向依赖旧产品组合或 DezirClip。 |
| D8 | 公开稳定组件必须在声明的主题和 renderer 范围中有行为与外观证据；实验能力单列。 |
| D9 | 测试和发布使用同一套可本地执行的验证命令，发布冻结并复用实际验证过的资产。 |
| D10 | 新 UI 复用业务行为由 DezirClip R5d 解决；本库不接收 Host 会话、授权 grant、数据库或粘贴重试状态。 |

## 3. 组件分类与公开入口

### 3.1 必须形成的三类 API

| 类别 | 首批范围 | 稳定合同 |
|---|---|---|
| 基础控件 | Button/IconButton、TextField/NumberField/TextArea、Field、Checkbox/Switch/Slider、Select、Dialog/Confirm、Menu、Disclosure、Tooltip/Help、Badge/Progress、Tabs | 原生语义、状态、事件、焦点、文案、扩展与主题部件；复用现有实现，不要求为每个 HTML 标签新增包装。 |
| 可选组合 patterns | Header/Toolbar、SearchField/Suggestions、VirtualList、ItemCard、AttachmentGrid、Image/VideoPreview、SettingsLayout、StatusActions、Toast、RadialMenu | 输入为展示数据、稳定标识、受控状态及语义动作；不规定产品页面或后端。 |
| 产品组合 / 兼容内容 | DezirClip AppHeader、ClipboardSearch、CLI 发现/PATH 区块、截图 renderer 设置、备份流程、隐私规则页面等 | 产品选择与业务编排迁回 DezirClip；仍可复用的纯展示拆成小组合。旧 API 在兼容清单中有限保留。 |

G0 建立完整组件清单，逐项列出当前入口、分类、目标入口、状态 owner、React/Native 对应关系、主题覆盖、文案要求、测试与消费者。上述名单不是增加组件数量的目标；已有功能必须先归类，缺少的基础能力由真实组合用例证明。

日期选择器、复杂表格、树、图表等在出现实际消费者后按同一合同扩展。本轮完成条件是所承诺范围完整，而不是覆盖所有 UI 品类。

### 3.2 React 目标入口

建议新增以下入口；具体导出名称在 G0/G1 编译验证后冻结：

- `@deziro/ui-react/controls`：基础组件及类型。
- `@deziro/ui-react/patterns`：可选通用组合；支持每组件子路径。
- `@deziro/ui-react/theme`：ThemeRoot、已解析主题类型、局部覆盖与新的 scoped 主题加载器。
- `@deziro/ui-react/themes`：兼容期保留现有目录和 loadBuiltinTheme 的 legacy 全局加载合同；新 scoped 入口不调用它。
- `@deziro/ui-react/styles/core.css`：局部 token 默认值、公共组件基础规则；无宿主壳副作用。
- `@deziro/ui-react/styles/controls/*`、`styles/patterns/*`：可按需使用的样式。
- `@deziro/ui-react/styles/themes-scoped/*`：由同一作者源生成的局部主题输出，与旧主题 CSS 使用不同资源路径和加载缓存身份。
- 显式的 `styles/reset.css`、`styles/desktop-shell.css` 和兼容入口：使用者选择时才作用于其声明的宿主范围。

新入口不能自动导入 legacy shell，也不能在 scoped 资源失败时回退到旧全局加载器。旧全局与新局部输出可以共用作者源，但不能共用未经区分的 CSS 文件或缓存键。保留 CSS-first 使用方式：原生 HTML + 文档化 class/变量可以作为 API。Button 等薄包装主要用于统一可访问名称、默认 type、disabled/busy、ref 和事件，不另建自己的 DOM 元素系统。

根导出及现有 `components/*` 在过渡期按兼容表保留。稳定新入口不以旧 AppHeader、ClipboardSearch 或旧全局 stylesheet 为依赖。发布包维持 `.d.ts`、CSS sideEffects 和 peerDependencies；是否提供源码重建作为明确的打包合同记录。

### 3.3 Go 目标包与无循环依赖

所有包继续位于现有 ui-native module：

| 包 | 允许的依赖与职责 |
|---|---|
| `theme` | 公共主题值、语义类型和 Native 映射；不导入 GPL presets 或产品。 |
| `controls`（新增） | theme、MyGo、内部绘制 helper；基础控件与新的 Kit。 |
| `patterns`（新增） | controls/theme；可选通用组合，使用普通函数或自己定义的组合类型。 |
| `uikit`（过渡） | controls、patterns；兼容现有 Kit 方法、状态及 options。新包不能依赖 uikit。 |
| 内部共享 helper | 仅作为上述包的下层依赖；不得借 helper 引回 patterns/uikit。 |

独立 GPL ui-presets 向新 theme/controls 提供配置；旧 Preset.Kit() 暂继续适配旧 uikit.Kit。ui-native 不反向导入 ui-presets。

不能在 patterns 为另一个包的 Kit 增加方法，也不能形成 uikit → patterns → uikit。旧 `uikit.Kit{Mode: "dark"}` 复合字面量必须在兼容阶段可编译。仓库声明 Go 1.27.3，当前 Go 规范已允许满足约束的 promoted field key，不能以旧语言规则断言任何嵌入方案都不可行；字段桥接、底层类型转换或嵌入均须按所支持的实际工具链验证。推荐显式转发需要兼容的方法，并覆盖 With 返回类型、指针 state、option 类型与字段写入，不能只凭一个字面量可编译就宣称兼容。见 S2/E5。

产品区块移回 DezirClip 后，旧库兼容代码不得 import DezirClip；只保留薄转发和必要的冻结展示组合，按 G7 退役。

## 4. 主题作者模型与生成链

### 4.1 主题的公共合同

主题描述采用有独立 format/schemaVersion 的 JSON schema，包含：

| 部分 | 内容 |
|---|---|
| 标识与来源 | 稳定 id、展示名称、schema 版本、主题 revision、作者/来源与许可声明、支持模式。 |
| 语义 token | surface/background、text/muted、accent/onAccent、border/focus、selected、success/warning/danger 等颜色角色；字体角色、字号、字重、行高、间距、圆角、边框、尺寸与 density。 |
| 组件 recipe | 部件/slot、变体、size 和状态如何映射到 token；按能力区分按钮、输入、列表、浮层等。 |
| 材质与动效 | 阴影、渐变、边框/角、透明度、blur/tint、透明度曲线、duration/easing 和减少动画策略。 |
| renderer 扩展 | 确实不能共享的 Web/Native 绘制属性及明确 fallback；扩展有命名空间和版本，不改变交互语义。 |

主题不能定义 Host 动作、菜单业务内容、产品页面、数据库格式、授权条件、可执行回调或任意代码。主题作者可以引用已支持的部件样式和能力；需要新绘制能力时，先扩展 renderer 合同及测试。

F2 冻结首版字段类型、单位和引用规则：长度使用有类型的逻辑单位并由 renderer 转换，不能把任意 CSS 字符串当作跨端尺寸；颜色、透明度、时间和枚举有明确范围，引用有类型且不得循环。缺省值、必需值和可忽略扩展分别声明；schemaVersion 表示格式兼容性，revision 表示主题内容身份。外部字体和图片通过声明资源交给宿主加载，不允许解析器隐式联网或执行脚本。

作者源区分基础默认值、组件 recipe、主题覆盖和 renderer 扩展。解析顺序为：库的标准语义默认值 → 所选主题与 mode → 合法的局部 override → 运行时环境覆盖（字体/scale、density、motion、材质能力）。状态覆盖的优先级与可并存组合必须在 schema 中定义：disabled/busy 不得被 hover/pressed 覆盖而恢复激活；focus-visible 是可辨认的独立指示，selected+focus、invalid+focus 等有测试。

首轮不将现有 4,056 个采样对象改成人工维护源。对每个字段确认其属于作者意图、组件几何算法还是 gallery 测量结果；maxLines/compact 等公开能力保留，gallery padding 等夹具字段迁出生产主题 API。

### 4.2 一个权威作者源，两个渲染输出

推荐存放边界：

- 中立 schema、token 名称与既有 MIT 标准主题源继续位于明确的 MIT 设计边界。
- 从现有 GPL Web 样式迁移的六主题 recipe/renderer 覆盖位于 GPL 主题资源边界（例如 ui-presets 下的 authors 目录），生成 React CSS 和 Native 数据。
- React 与 Go 发布包携带已生成输出；使用 Native 默认主题不要求安装 Node、浏览器或 GPL 预设。
- 脚本记录输入文件和生成关系；一个 theme/mode 必须有明确 owner，不能同时手写 CSS 值和 Go 值。

迁移期间每个主题只能处于一种作者模式：

1. **legacy-css：**现有 CSS 为权威源，Native 由浏览器采样生成；通过 scope 适配与兼容映射推进。
2. **recipe：**新描述为权威源，CSS/Native 均由它生成；浏览器采样保留为核验工具。

迁移记录包含主题 ID、作者模式、源路径、许可归属、输出路径、已支持部件与验收状态。仅完成颜色迁移但其他字段仍双写时，不能标为 recipe 完成。六个既有主题全部进入新作者模型是 G7 退出条件；公共 schema 的表达缺口应在试点时暴露。

单一作者源不意味着所有素材搬进 MIT 目录。把 GPL CSS 转为 JSON 或 Go 数据不会改变其现有来源边界；现有原生图标声明继续保留。来源不清楚的素材先维持当前归属并记录，不能用生成器目录位置推导许可。

### 4.3 保留的主题与自定义主题要求

保留 `retro`、`mica`、`acrylic`、`liquid-glass`、`macos`、`scifi` 六个稳定 ID 及 light/dark。`macos` 是现有 ID，与运行平台支持无关；展示名称可独立演进。

G4 必须由一个未参与组件实现的消费者步骤新增第七个示例主题：仅新增作者描述和允许的 renderer 扩展/注册信息，在 React/Native 展示同一组控件，且没有修改控件中的主题名分支。此示例验证可创作性，不要求作为第七套永久内建主题发行。

至少提供三类实际差异的证明：扁平低装饰主题、强边框/几何主题、透明或玻璃材质主题。主题仍需覆盖错误、焦点、禁用和选中，不能只展示默认态。

### 4.4 验证、fallback 与切换

必需 token 缺失、未知 schema major、引用循环、非法数值/单位、未知必需部件必须报错。可选覆盖通过文档化规则继承默认值。新解析 API 对未知 ID/mode 返回可处理错误；当前宽松 presets.Select 的回退行为在兼容入口保持并说明。

配置错误与 renderer 不支持某种效果分别处理。合法主题的能力缺口使用预先定义的可读 fallback；损坏主题不得半应用。解析成功后以一个提交边界切换整份主题，失败时保留上一份有效主题，首次加载失败使用明确的标准 fallback 并返回错误状态给宿主。

全局优先只缓存不可变的原始资源和应用局部 override 之前的基础主题；实例选择、继承与最终覆盖由 scope 拥有。若共享已解析的最终样式，缓存键必须反映全部影响输出的规范化输入：主题 revision、renderer、字体/scale、density、mode、材质能力、局部 override fingerprint、继承输入，以及实际影响输出的 motion/direction。两个相同 theme/mode 但 accent 不同的 scope 不得共用错误的最终样式。

有限的内建 CSS/ES module 加载缓存可保持进程生命周期，不要求卸载浏览器模块。动态 CSS、派生配置、字体/位图和 Native 图形资源分别声明 owner、限额与释放条件；切换和销毁不产生无界的派生缓存或悬挂资源。

### 4.5 已导入 CSS 主题的迁移

现有 `presets.Imported(base, mode, source)` 和 DezirClip 保存的 `format: "dezirclip-theme"` CSS 主题包是实际兼容对象；它们与六套内建主题分别迁移。现有用户 CSS 可包含全局布局、媒体/容器查询，不保证能无损转换为可移植 recipe。产品继续拥有存储、导入格式与校验；原始内容、主题标识和上一份有效配置不得被自动覆盖或删除。见 S13。

提供显式可选的 legacy CSS 适配路径，公布支持的 token/组件属性子集、继承规则、不支持项诊断和 fallback。转换生成新的描述并保留原件；对不支持的布局或选择器明确报告，不能静默丢弃后宣称完整迁移。兼容期保留 Imported 及其既有行为，新 portable theme/controls/patterns 不依赖该适配器；GPL 来源仍留在相应兼容边界。

旧任意全局 CSS 不能直接注入 ThemeRoot 并宣称隔离。需要继续使用旧产品主题时，宿主显式选择 legacy 文档/窗口边界；该范围不享有新 scoped 入口的宿主隔离保证。G4/G5 验证可转换主题、不可转换布局、light/dark、透明度、基础主题继承与失败恢复。兼容核心退役后，如受支持的用户主题仍有需要，可保留单独的可选适配入口及公开维护/退出政策；不能把它作为新核心依赖，也不再维护另一套通用控件实现。

## 5. 局部主题、CSS 与浮层

### 5.1 React 作用域

拟议最小入口：

```tsx
<ThemeRoot theme="macos" mode="light">
  <FileShelf />
  <ThemeRoot theme="scifi" mode="dark">
    <Inspector />
  </ThemeRoot>
</ThemeRoot>
```

ThemeRoot 接收已解析的 light/dark，可选合法 token override、density、motion 和 direction，只设置自身 DOM 范围与所拥有的浮层容器。应用负责保存用户偏好、决定是否跟随系统；可提供独立的浏览器偏好读取 helper，但核心组件不读产品 storage、不轮询系统主题。

ThemeRoot 只使用 §3.2 的 scoped 加载链。隔离验收覆盖静态导入、传递导入与运行时加载的完整 CSS 集合；一个仍加载旧 base.css、旧 loadBuiltinTheme 全局输出或任意 legacy 用户 CSS 的 document，不得报告 A01 的新入口隔离通过。DezirClip 可逐组件开发迁移，但启用 scoped 保证的边界是已移除旧全局导入的整个窗口/document。

多主题验收必须覆盖兄弟、嵌套、独立 React root 和浮层。仅把 `body.theme-x .button` 改成 `[data-theme=x] .button` 不足以隔离嵌套主题，外层规则仍会命中内层。优先让主题在 scope 上提供完整的语义/部件变量，组件 CSS 只消费变量；内层 scope 重建其主题变量，局部 override 只在明示继承时继承。确需结构性选择器时，要证明“最近 scope”边界。使用 @scope 等新语法前必须通过目标浏览器/WebView 与构建工具的兼容实验。

基础样式只作用于命名空间组件及其受控后代，不使用无范围的 `*`、body、html、#root 或通用 button/input 规则。可选 reset 与 shell 的范围和副作用写进文档。已有 CSS 变量名可先通过兼容映射保留，避免一次迁移同时改变量名、组件名与生成链。

组件支持普通文档流和宿主滚动；尺寸尽量依据容器，避免隐含全窗口高度。使用逻辑方向与可配置 dir，基础字段/菜单至少有 RTL smoke；完整产品 RTL 与复杂排版覆盖按实际支持表报告。

### 5.2 Portal 与 modal

React portal 保留 React 树的 context，但改变物理 DOM；这不能自动保留 CSS 继承或原生 modal 的交互范围。见 E1/E2。

统一最近的 overlay host 合同：

- 普通浮层属于触发控件的主题 scope；宿主可显式提供 portal container。
- 原生 modal 内的 Select/Menu 属于该 dialog 内的 overlay host，不统一挂 document.body，也不靠增大 z-index 绕过 modal。
- portal 内容获得同一份主题、mode、density、motion、direction；主题切换时同步更新。
- 同时打开多个弹层时明确 Escape 关闭层级、outside interaction、焦点归还和监听器 owner。
- 关闭、卸载和切换宿主后无孤立 DOM、遗留监听器或失去定位的浮层。
- 支持 overflow、transform、滚动容器和窗口边缘下的定位、碰撞与点击区域；优先复用现有可靠布局能力，新增依赖必须由阻塞实验说明需要。

### 5.3 Native 作用域

Native 以不可变的已解析主题和控件局部 state 工作。同窗口的兄弟/嵌套子树可使用不同 Kit/主题；进入子树时应用主题，离开后恢复外层 context。不能只保留最后一次 Kit.Apply 的全局效果。

菜单、弹窗和延迟到后续帧绘制的 overlay 持有或解析发起作用域；在独立窗口绘制时显式传入主题快照/修订与资源 owner。主题切换保留稳定组件 key、焦点、IME composing、选择和编辑值；不得为换色重建整个应用状态。

两种 renderer 均按逻辑锚点保存阅读位置：纯换色等不改变几何的切换保持既有偏移；字体、密度或行高改变时保留稳定条目/文本锚点及合理的相对偏移，锚点被删除时使用文档化 fallback。不同时承诺几何变化后绝对像素偏移和可见条目位置都完全不变。

## 6. 控件行为、状态和资源合同

### 6.1 状态归属

应用控制业务 value、selection、query、数据加载和操作结果。组件可以拥有 hover、按压、输入组合、几何测量、局部展开、动画与控件焦点。每项公开状态必须标明 owner，不要求所有控件同时实现 controlled/uncontrolled 两套模式。

事件表达用户意图，不调用 Host 方法或执行产品流程。回调的时机、顺序与可重入限制写入文档。Native 对绘制过程中发生的回调必须说明：同一输入边沿仅触发一次，调用者进行 I/O 时自行异步调度并在正确线程更新状态，不在重绘期间阻塞服务请求。

### 6.2 首批完整交互合同

| 组件 | 必需行为 |
|---|---|
| Button/IconButton | 默认非提交按钮；显式 submit；可访问名称；disabled/busy 的视觉、键盘和事件一致；原生事件/ref/class 扩展。 |
| Field/Input | label/help/error 与 ID 关联；disabled/readOnly/invalid；长内容；IME 组合期间不误提交；不全局禁止复制选择。 |
| Select/Search suggestions | 可访问名称、当前值、打开/关闭、方向键与确认；禁用项处理；滚动到选中项；本地主题与 portal；搜索算法可替换或使用既有实现。 |
| Dialog/Confirm | 标题、初始焦点、Tab 范围、取消请求、关闭后焦点归还；调用者销毁后有合理 fallback；busy 有结束/取消策略；dialog 内浮层可操作。 |
| Menu | 完整菜单与 Surface API 区分；方向键/Home/End/Enter/Escape、子菜单、禁用项、焦点恢复及外部点击约定。 |
| Tabs/Disclosure | 正确的角色、选中/展开关系、键盘方式；隐藏内容不留在错误的焦点路径中。 |
| VirtualList | stable key、视口与 overscan、有界实例数、逻辑选择与滚动意图区分；加载更多请求去重、失败后的显式重试，不拥有业务请求代次。 |
| Card/Attachment/Media | 子操作仍可独立访问；文字和附件有截断/替代信息；图片加载、错误、缩放与资源 owner 明确。 |
| Toast/Progress | 状态播报、关闭、持续时间和忙碌反馈；不强制抢焦点；文案由宿主覆盖。 |
| RadialMenu | 类别/项/布局由调用者传入；精确命中、选择、键盘或等价线性操作入口；不内置剪贴板类型或粘贴行为。 |

React 优先整合现有 TagDialog/BackupDialog，避免增加第三套独立弹窗状态机。Native 复用现有菜单/焦点/禁用测试。低层 Surface 保留为专家入口，但文档不得把它当成完整 Menu/Dialog。

### 6.3 文案与可访问性

所有产品无关的可见文案、placeholder、可访问名称和结果计数均可通过 labels/格式化回调覆盖；提供统一默认值。库不要求 DezirClip 的 t(key) 字典，也不把“搜索剪贴板”等词写进新公共基础 API。提供中文、英文和长文本样例，组件 ID 多实例不冲突。

Web 核心控件以相应 WAI-ARIA APG 行为和 WCAG 2.2 的适用要求作为验收依据。普通文本至少 4.5:1、大文本至少 3:1，识别控件/状态所必需的非文本指示与相邻颜色至少 3:1；按规范处理禁用、装饰等例外，不把所有边框强制等同于必要指示。透明主题测合成后的实际背景，并在无法保证可读时提供不透明/高对比 fallback。见 E2–E4。

可辨认焦点、纯键盘、输入法、200% 文本/界面缩放、长标签、不单靠颜色表达状态、减少动画、强制颜色环境分别有用例。自动 ARIA/contrast 检查不等于完整合规认证。Native 的 UIA/AT-SPI 或其他系统桥接、真实读屏与 IME 需按底层实际能力单独验证；缺口必须在支持矩阵中标明，不以 MyGo tester 的成功替代系统证据。

### 6.4 动效、材质与媒体资源

统一 motion policy 覆盖 hover/press、位置、弹层入口和展开；减少动画时停止非必要空间移动、缩放和连续装饰，保留可理解的状态反馈。禁止普通静态控件维持无条件动画循环。底层系统偏好是否自动生效必须实测，不能仅有 TransitionMs 就宣称覆盖所有动画。

分清组件内部 blur、透明窗口和系统 backdrop 三种能力；窗口透明、系统材质设置属于宿主平台适配。主题记录每种 renderer 的 supported/fallback/unverified 及实际效果。能力缺失时采用定义好的可读材料，不把任意透明色当成等价玻璃。

调用者拥有业务媒体获取；组件只消费展示资源或受控 loader。图像、字体、位图、视频 player 的创建、引用与关闭写入 API，遵守实际 renderer 线程要求。缩略图解码、格式适配和缓存的限额继续保留。隐私遮罩表示外观，调用者应先传入允许展示的内容；通用组件不通过一个布尔值替代产品授权和脱敏。

## 7. 当前组件的具体迁移表

| 当前内容 | 新目标 | 消费者迁移与退出条件 |
|---|---|---|
| React AppHeader | 通用 Header/Toolbar + DezirClip 自有 Header 组合 | 三页互斥、返回优先级、clearHistory 与状态重置移回产品；新 Header 用另一产品标题/动作验证。 |
| ClipboardSearch / SearchBar | SearchField、Suggestions、FilterGroup | 发出 onQueryChange/onSuggestionSelect 等意图；tag: 语法和 editingTagsId 归产品；文案可覆盖。 |
| ConfirmDialog / TagDialog / BackupDialog | 统一 Dialog 基础及 Confirm pattern | 保留内容差异，统一焦点、取消、busy、overlay；旧入口转发，旧状态机退出。 |
| ContextMenuSurface / Item | 明确低层 Surface + 完整 Menu | 菜单行为从各产品重复实现中迁入通用层；产品只提供菜单内容与动作。 |
| HistoryList / VirtualClipboardList | 通用 VirtualList + ItemCard 等组合 | 条目身份、滚动、局部加载更多触发保留；历史查询、请求接纳/失效仍在 DezirClip R5d。 |
| HistoryCard/OCR/Tag 展示 | ItemCard、Meta、Actions、Badge、Tags；必要内容作为插槽 | OCR 运行与隐私判断不进入组件；保留卡片布局、富文本显示和独立子动作。 |
| ParsePreviewAttachments | DezirClip 内容适配 | 库消费 PreviewAttachment 展示结构；兼容解析冻结到迁移完成，限制与行为测试随 owner 移动。 |
| CLISettings / FixedCaptureRenderer | 通用 StatusActions/Field + 产品组合 | PATH 冲突、随包指南、固定 renderer 等产品字段回到产品；不能让库反向依赖产品。 |
| Privacy/Backup/Capture 设置区块 | 可复用字段/表单组合与产品页面分离 | 纯 props 展示可保留为小 pattern；规则判断、文件操作、授权、备份流程归产品。 |
| QuickPasteRings / QuickPastePanel | RadialMenu / SearchablePicker | 类别/数据/文案与动作由消费者提供；剪贴板类型与粘贴目标属于应用。 |
| 现有基础 CSS 与主题 shell | scoped core + 可选 desktop shell + 产品 app-shell | 新默认入口无宿主污染；旧调用方显式迁移后再移除兼容入口。 |
| presets.Imported / 已保存的 CSS 主题包 | 可选 legacy 适配器 + 显式 recipe 转换 | 保留原件和现有效果路径；不支持项有诊断；不把任意全局 CSS 注入新 scoped 核心。 |
| Preset.ShowcasePadding / gallery 数据 | 示例和对照配置 | 生产主题/公共 API 不再携带 fixture 布局。 |

迁移表的目标名称是草案，G0 以调用图收敛；不得只改名而保留产品语义，也不得把所有 product props 变成通用配置对象来掩盖职责混合。小而合理的组合可以继续留在库内。

## 8. 兼容与版本政策

建议按条件推进 0.5.x 兼容引入、后续预览版消费者迁移和首次稳定版本收口；具体版本号以实际发布序列确定，不承诺未经实施验证的日期。

1. **添加期：**新增 controls/patterns、scoped CSS 和 theme API。旧根导出、组件子路径、base.css、loadBuiltinTheme、Imported 与 uikit 方法保持原有合同，并给出迁移映射。新旧入口共用下层实现/作者源，但全局和 scoped 输出路径、加载身份明确分开。
2. **迁移期：**DezirClip 显式使用旧壳或产品 app-shell，逐组件切到新 API；以窗口/document 为单位移除旧全局 CSS 后再验收 scoped 保证。非 DezirClip 消费者通过。旧模式仅接受兼容修正，不继续加入产品能力；用户主题按 §4.5 保留原件和显式适配。
3. **退出期：**至少经过两个有迁移说明的连续 minor 发布、已知受支持消费者迁完、替代示例可运行，再在明确声明的破坏性发行中删除旧入口。0.x 也不得静默改变行为。

根入口变更、默认 CSS 副作用变化、theme ID/公共 token 删除、状态/事件语义变化均作为破坏性变更记录。兼容期不把旧路径的全局效果悄悄改为局部；需要新行为时使用新入口。已发行 tag/tgz 不覆盖。

所有 API 标为 stable、experimental 或 deprecated。新 stable 控件具备 API、主题、行为与文档证据；experimental 明确未覆盖范围。每个 deprecated 项有替代入口、消费者清单和删除版本条件，不能永久挂在通用核心里。

旧产品组合退出与用户主题支持分别记录。允许按 §4.5 保留独立可选的用户主题适配入口，但不得借此延长旧产品导航/控制器或整套重复控件的寿命。A19 根据该版本公开的兼容合同执行；合法退出后验证旧入口的删除说明与替代路径，不再永久要求已删除 API 可编译。

## 9. 阻塞实验与可行性关卡

以下实验先于全量迁移。它们是实现任务，不是本次文档已完成的证明。

| 实验 | 最小范围 | 通过标准 / 失败处理 |
|---|---|---|
| F1 scope 与 portal | 两个兄弟主题、嵌套主题、modal 内 Select/Menu；浅/深色及玻璃/实色 | 样式不串扰、菜单可点击/键盘操作、Escape 层级正确；失败先修作用域设计，不批量替换 CSS。 |
| F2 主题表达能力 | Button、Input、Dialog、Menu、Card；扁平、强边框、玻璃三类中的代表主题 | 能表达现有必要状态与材质；缺口进入 schema/renderer 扩展，不能退回双写整份主题。 |
| F3 Go 包迁移 | 新 controls/patterns、旧 Kit 字面量与方法、新旧 presets 入口 | 无循环依赖；旧消费者编译；MIT 默认消费者依赖闭包不含 GPL presets/DezirClip。 |
| F4 双消费者 | 独立文件架/检查器 + DezirClip 一个真实页面 | 前者无需产品 CSS/词汇/数据；后者保持行为；示例不得靠复制旧产品主控制器过关。 |
| F5 性能与作用域生命周期 | 长列表、连续主题切换、多个浮层、销毁重建 | 虚拟化、状态保持、资源回收和空闲行为达标；按 §12 修复或缩小明确的效果承诺。 |

实验允许形成小规模生产实现与可保留 fixture，不创建第二套完整应用或独立发行产品。F1/F2/F3 不通过时仍能保留 v0.4.1 与已完成的兼容步骤；不把失败实验删除后宣告完成。

## 10. 测试与验收矩阵

### 10.1 分层验证

| 层次 | 验证方式 | 覆盖原则 |
|---|---|---|
| 行为/API | 复用 Go ui.NewTester、Playwright 与必要的纯逻辑测试 | 固定参考主题验证完整状态转换；主题敏感的定位、命中、滚动、焦点另扩展。 |
| 主题/外观 | schema 检查、生成 --check、各 renderer 自身断言和跨端对照 | 六主题 × 两模式全覆盖；稳定控件默认态及各类别关键状态有证据，不能只测 macos/liquid-glass。 |
| 环境/辅助技术 | 浏览器、WebView、真实 MyGo 窗口与手动可重复步骤 | 工具链/系统/缩放/IME/读屏分别记录；模拟器/软件 PNG 不替代真实平台。 |
| 发行包 | 仓库外 React/Go 消费 fixture | 公开入口、文件清单、依赖和默认/预设路径；与仓库内 gallery 证据分开。 |

不要对每一行为、每一主题、每一平台做无选择的笛卡尔积。公共事件逻辑在参考主题覆盖，主题敏感行为在全部相关变体覆盖；完整发布验证使用命名场景清单，PR 根据实际影响扩大，不能以路径过滤漏掉公共 CSS/主题的下游。

### 10.2 必需验收场景

| ID | 验收内容 |
|---|---|
| A01 | 新 core/单组件及主题加载的完整静态、传递、动态 CSS 链导入前后，宿主正文、滚动、外部 button/input 和 root 布局无非声明变化；不借用旧全局输出。 |
| A02 | 同页两个 scope 的 theme/mode/density 与局部 override 独立；同 theme/mode、不同 accent 也不串缓存，切换一个不改另一个。 |
| A03 | 嵌套 scope 使用最近主题；继承输入、motion/direction 与缓存一致，外层结构/变量覆盖不污染内层。 |
| A04 | modal 内 Select/Menu 可见、点击、键盘选择；Escape 先关闭正确层，焦点可恢复。 |
| A05 | overflow/transform/滚动容器/窗口边缘下浮层位置与命中正确。 |
| A06 | 主题切换和浮层卸载不遗留 DOM/监听器；保留输入值、IME、选择、焦点；几何不变时保持偏移，几何变化时按 §5.3 保留逻辑锚点。 |
| A07 | 六主题 × light/dark 的必需 token、状态和基础控件可渲染，生成无漂移。 |
| A08 | 第七个主题只新增作者描述/允许扩展即可在两端使用；不改控件分支。 |
| A09 | 未知主题/坏文件/引用循环可处理；上一有效主题保留；能力降级与配置错误可区分。 |
| A10 | 键盘完成表单、菜单、Select、Dialog；禁用/忙碌不产生意外动作；IME 不误确认。 |
| A11 | label/help/error/状态播报与独立子动作完整；ID 多实例不冲突。 |
| A12 | 长中文/英文、200% 缩放、窄容器不隐藏必要操作；媒体替代信息可用；Web 基础字段/菜单有 RTL smoke，Native 方向和辅助技术按真实支持矩阵验收。 |
| A13 | 文本/必要状态对比度、透明背景 fallback、减少动画与强制颜色情景有记录。 |
| A14 | VirtualList 稳态每帧实例/布局量与视口/overscan 同阶；一次性索引成本单列；分页提示去重且失败可重试。 |
| A15 | MIT 默认 Native 独立消费者可用，无 ui-presets/DezirClip 依赖。 |
| A16 | 显式 GPL presets 消费者使用全部六主题，许可/来源与生成方向清晰。 |
| A17 | React 外部消费者只用 tgz 和公开 exports，类型/CSS/构建通过，无源码 alias 或工作区依赖。 |
| A18 | Native 候选源码外部消费和正式 tag 后无 replace 消费分别通过。 |
| A19 | 旧 Kit 字面量、With 返回类型、旧 CSS/导出按当前版本的兼容政策可用；合法退出项有删除说明与替代证明；无循环依赖。 |
| A20 | DezirClip 迁移页维持操作与隐私展示语义；产品导航/搜索语法没有搬进新 controls。 |
| A21 | 非剪贴板文件架/检查器用自己的文案、数据、布局和动作完成一条流程。 |
| A22 | 空闲、长列表、材质与连续主题切换的性能/资源记录符合 §12。 |
| A23 | 必需任务缺项、零执行、异常 skip 时验证失败；非验证环境明确列出。 |
| A24 | 发行版本、三个 tag 的 peeled commit、实际 tgz 与验证身份一致；重跑不隐式取最新 main。 |
| A25 | 用户 CSS 主题的受支持转换、不可转换布局诊断、light/dark/透明度/继承、原件保留与失败恢复通过；新 scoped 入口不依赖或加载 legacy 全局输出。 |

## 11. CI 与发布流程

### 11.1 轻量统一入口

在本仓库建立一个验证 workflow 和一个薄发布 workflow；二者调用同一套可本地执行的脚本。它们只负责库的构建、测试、生成和发行，不复制 DezirClip 的安装器/签名矩阵。命令名称在实现时确定并与 README 保持一致。

验证清单记录每项场景的引入阶段与 pending implementation/required 状态。G0 使用 legacy 基线 profile：现有 build、showcase typecheck、Go 测试、生成一致性与明确列出的既有 gallery 场景。尚未实施的新 scope/schema/交互场景不记为通过，也不伪装成必需任务的 skip；对应阶段完成后提升为 required，稳定 API 发布前其相关必需场景必须全部通过。下表是能力实施后的目标矩阵，G7 使用最终清单。现有 12 组合生成一致性不能冒充新控件的完整交互 smoke。

| 触发 | 必跑内容 |
|---|---|
| PR / main push | React 库 build + 根 showcase 类型检查、Go 行为测试、生成一致性、12 组合小型主题 smoke、React 打包消费 smoke。 |
| 公共 CSS/token/recipe/绘制基元变更 | 全主题受影响控件/关键状态、scope/portal 与命中相关行为；生成 --check 不可跳过。 |
| 控件行为变更 | 对应完整行为；共用焦点/菜单/列表基础改变时扩展所有受影响组合。 |
| 发布候选 | 完整命名行为清单、全主题既定外观集合、独立消费者、版本/资产/依赖与支持矩阵。 |
| 正式 tag 后 | 无替换的远程 Go 模块解析、已上传 tgz 内容与摘要读回、实际下载地址消费。 |

首次接入修复当前 showcase 的两处 children 类型错误，以及文档中存在但 package.json 缺失的 surface:tokens 命令映射。不要用忽略类型错误或跳过展示页制造绿色基线。

每项必需场景有可数的执行结果；汇总至少记录名称、状态、环境与原因。缺少浏览器、Go、原生库或平台不能作为默认成功，所需环境应由 CI 安装/固定；可选平台单列。现有 gallery、测试、生成脚本继续作为主体，无需自建通用测试平台。

PR/普通验证 job 使用只读权限；受信任发布 job 才使用明确的 contents: write，按版本串行。候选须来自已合入默认分支的受信任发布路径；创建 Release 前检查候选的 workflow 文件与当前默认分支差异是否符合所用凭据权限。遇到权限条件不满足时明确失败并保留候选身份，由既定的有权限发布方式处理，不自动扩大凭据权限、替换候选或移动 tag。见 E7/E8。

### 11.2 发行包的独立消费

React：打包后把本次 tgz 安装到仓库外的干净目录，禁止源码 alias、导入 src、借用父级 node_modules。使用公开导出执行类型检查、Vite build 与核心交互 smoke。必须保留实际被测试的包。

Go tag 前：使用仓库外独立 module、GOWORK=off，同时把 ui-native 和 ui-presets 显式 replace 到同一固定候选 SHA 的 checkout。MIT 默认消费者不引入 presets；另一个消费者明确测试 presets。依赖模块内的 replace 不会代替消费者 main module 的替换声明，必须核验实际解析位置。验证 import、依赖闭包、构建和必要行为。这个阶段证明源码结构和 API，不宣称正式版本可下载。见 E6。

Go tag 后：另建干净 module，无 replace、无 go.work，使用正式两个子模块版本，检查 go list -m 显示无替换，再执行下载/构建/必要 smoke。发布准备时 presets 可能 require 尚未存在的 native vNext，所以不能把 tag 前仅获取一个伪版本当作完整发行验证。

### 11.3 发布身份与可恢复顺序

1. 固定版本、候选 SHA、React package version、presets 的 native 要求和三个计划 tag；运行候选验证。
2. 冻结通过验证的 tgz、SHA256、文件清单和简明验证记录（source、工具链、必需任务、版本）。发布时复用这份资产，不临时重新打包替换。
3. 建立 vX、packages/ui-native/vX、packages/ui-presets/vX，优先原子推送；逐一比较 peeled commit。非原子方式时 Release 保持 draft。
4. 同一发布运行显式继续 tag 后远程 Go 消费；可显式调用 reusable workflow，但不依赖 GITHUB_TOKEN 创建的 tag 自动触发另一个 workflow。代理传播采用有上限的重试或直接来源核验。见 E7。
5. 上传冻结 tgz 到 draft Release，经有权限的 asset API 读回实际字节，核验 SHA256、asset ID 与名称。draft 阶段不以前置的匿名公开 URL 下载作为成功条件。见 E8。
6. 发布 Release 后，从公开下载地址重新获取资产并核验摘要、执行公开消费 smoke。最终公开验证失败时发布验收为失败；保留同一候选和已发布身份，允许有上限的传播重试或修复发布元数据，不能覆盖旧资产、移动 tag 或报告完整通过。

恢复规则：部分 tag 已存在且同 SHA 时只补缺失项；已有同名 tag 指向其他 SHA 时中止，不能强推覆盖。上传失败可重传同一已验证资产；源码或依赖在 tag 后发现错误则使用新版本修复，保留失败记录。重跑绑定同一个候选，不自动抓最新 main。重新打包的 gzip 元数据未必字节一致，身份比较以冻结的已测包为准；额外可重建性检查使用规范化文件内容。

## 12. 性能与维护量约束

G0 记录同一硬件、工具链、字体和候选的基线：最小消费者依赖与包体、启动/首次显示、主题切换、长列表滚动、打开菜单/弹窗、复杂材质、空闲 CPU 与内存/图形资源。预设生成数据、手写控件和测试分别计量，不以总物理行数作删除指标。

硬性要求：

- 每帧不解析 JSON/CSS、不递归解析主题引用，不为普通控件建立新的全局状态服务。
- 虚拟列表稳态每帧的实例/布局工作量维持 O(可见行 + overscan)；首次建立索引、数据集合变化和排序更新成本单列测量，不以一次性 metadata 工作冒充逐帧完整渲染。
- 静止窗口没有无条件 RAF/高频 timer；有明确媒体/进度需求的动画单列。
- 主题切换只改变目标作用域配置与必要资源，不向无关产品树广播状态重置、不重新挂载或重建其昂贵资源。允许 renderer 正常帧遍历、合成及浏览器样式计算；按基线限制额外解析、布局和分配成本，不为此新建绘制调度器。
- 反复切换和销毁重建后资源达到可解释的平台稳态；不随切换次数持续增长。
- 新基础入口可单独消费；重型媒体、搜索和虚拟化依赖的实际 bundle 去除效果用构建报告核验，不凭 exports 声明推断。

性能退出阈值在 G0 通过重复测量与噪声范围确定并记录，之后不得为通过候选临时放宽。明显回归必须定位、修复或明确缩小效果承诺；不能用软件 PNG 的耗时证明真实窗口帧率。共享 theme descriptor 的收益是减少手写重复，不预先承诺运行速度提高。

## 13. 分阶段实施与验收

| 阶段 | 交付 | 退出条件 |
|---|---|---|
| G0 盘点与基线 | 完整组件/消费者/许可/主题字段及用户 CSS 格式清单；修复现有验证入口；环境与性能基线 | legacy profile 可重复；未来能力明确 pending；每个迁移项有 owner 和证据。 |
| G1 API 与基础包 | React 新入口、Go controls/patterns 依赖、兼容 façade、原语合同 | F3 通过；旧消费可编译；新基础无产品/GPL 反向依赖；至少 Button/Field 可独立消费。 |
| G2 scope 与浮层 | scoped core、ThemeRoot/Native 局部 scope、overlay host、显式 shell | F1 通过；代表组件的 A01–A06 通过；两个主题和 modal 组合先稳定，再迁剩余 CSS。 |
| G3 基础交互整合 | Dialog/Menu/Select/Field/Button 等统一行为、文案、资源规则 | 核心键盘/IME/焦点/禁用/错误合同通过；替换旧重复实现。 |
| G4 主题作者系统 | 先做 F2 schema/recipe/compiler 试点，再迁六主题；作者文档及用户 CSS 适配 | F2、A07–A09/A13 通过；第七主题证明；A25 的转换/诊断证明；许可与 fallback 清楚。 |
| G5 组合与产品迁移 | §7 对应调用点切换，通用 patterns、DezirClip 自有组合与主题迁移 | F4、A20/A21/A25；实际消费者使用新包；旧产品流程从新入口退出。 |
| G6 文档与持续交付 | 最小 React/Native 示例、API/主题/支持文档、统一 CI、正式包验证 | A15–A19/A23/A24；验证结果与发行身份可追溯，未验证范围可见。 |
| G7 收口 | 兼容政策执行、已知消费者迁完、全主题/性能/平台记录 | §14 完成清单满足，发布通用多主题库版本；仍实验的能力单列。 |

推荐执行关系：G0 → G1（F3）→ G2（F1）。G4 先启动小范围 F2，证明表达能力后冻结首版 schema/renderer 合同，再批量迁移六主题；F2 不是启动 G4 的前置条件。G3 依赖其实际需要的 F1/F3 和基础控件合同，可与 G4 按不重叠文件并行，共享 primitive/recipe 由同一 owner 串行收口。G2 的 A01–A06 是试点证明，G3/G5 扩展组件覆盖，G7 重验全部承诺范围。

G5 逐切片接回产品，不等全部主题完成；G6 的最小 CI 从 G0 开始，随能力扩展；G7 仅在兼容期和实际证据满足后关闭。每片保留可用发行版本，避免一次性替换所有组件。

DezirClip R5c 依赖本库的 scoped 样式与新版本；R5d 与本规范通过展示状态/语义动作相接。产品控制器的迁移可独立进行，不能要求先把整个组件库、Swift UI 或所有旧兼容路径重写完。

## 14. 最终完成清单与交付物

- [ ] 组件分类清单覆盖全部现有公开入口，stable/experimental/deprecated 标识可查询。
- [ ] 通用 controls/patterns 无 DezirClip 导航、查询语法、存储格式和 Host 依赖。
- [ ] 基础样式、可选 reset、窗口 shell 和产品 app-shell 分开；兄弟/嵌套/portal 作用域通过。
- [ ] 六主题两模式全部具备权威作者源、生成关系、关键状态与 capability fallback。
- [ ] 第七个自定义主题无需改控件即可工作；未知/坏主题的失败行为可处理。
- [ ] 用户已保存 CSS 主题保留原件，受支持转换与不可转换项有清晰路径；legacy 适配与 scoped 核心隔离。
- [ ] 核心交互、文案、焦点、IME、资源和 motion 合同实现；真实平台证据与限制分开报告。
- [ ] MIT 默认 Native 与 GPL 预设消费路径均有独立例子和依赖验证。
- [ ] React tgz、Go 候选源码、正式 Go 版本三种消费证明不混写。
- [ ] DezirClip 已知消费者迁移并回归；非剪贴板场景可运行；旧重复实现退出。
- [ ] CI 必需场景可数，缺项/异常 skip 会失败；发布版本、tag、包和候选身份一致。
- [ ] 性能与维护量基线、测量结果、支持矩阵和迁移指南随版本发布。
- [ ] 兼容退出满足已公开政策；新稳定入口不再依赖冻结 legacy 组合。

最终交付应包括：实现代码、公开 API 索引、逐项迁移指南、主题作者手册、组件状态 gallery、两个 renderer 的独立消费者、支持/降级矩阵、运行证据、轻量验证与发布入口。gallery 可以继续沿用现有实现；截图、测试文件数或新目录数均不单独作为完成依据。

## 15. 固定证据与规范参考

### 源码与发布基线

- **S1** [v0.4.1 发布](https://github.com/qiyuanhuakai/deziro-ui/releases/tag/v0.4.1)、[React package.json](https://github.com/qiyuanhuakai/deziro-ui/blob/0660fbb111073f65126bd4a498bfaa189dcb6184/packages/ui-react/package.json)。
- **S2** [ui-native go.mod](https://github.com/qiyuanhuakai/deziro-ui/blob/0660fbb111073f65126bd4a498bfaa189dcb6184/packages/ui-native/go.mod)、[ui-presets go.mod](https://github.com/qiyuanhuakai/deziro-ui/blob/0660fbb111073f65126bd4a498bfaa189dcb6184/packages/ui-presets/go.mod)。
- **S3** [DezirClip React 依赖](https://github.com/qiyuanhuakai/dezirclip/blob/7cd1d8fcac516b62fea3e9b07fe2c5c10fb0ac0a/package.json)、[Go 依赖](https://github.com/qiyuanhuakai/dezirclip/blob/7cd1d8fcac516b62fea3e9b07fe2c5c10fb0ac0a/frontends/dzc-surface/go.mod)。
- **S4** [HistoryList](https://github.com/qiyuanhuakai/deziro-ui/blob/0660fbb111073f65126bd4a498bfaa189dcb6184/packages/ui-native/uikit/history_list.go)。
- **S5** [基础样式入口](https://github.com/qiyuanhuakai/deziro-ui/blob/0660fbb111073f65126bd4a498bfaa189dcb6184/packages/ui-react/src/base.css)、[全局与窗口规则](https://github.com/qiyuanhuakai/deziro-ui/blob/0660fbb111073f65126bd4a498bfaa189dcb6184/packages/ui-react/src/styles/base.css)。
- **S6** [AppHeader](https://github.com/qiyuanhuakai/deziro-ui/blob/0660fbb111073f65126bd4a498bfaa189dcb6184/packages/ui-react/src/components/AppHeader.tsx)、[ClipboardSearch](https://github.com/qiyuanhuakai/deziro-ui/blob/0660fbb111073f65126bd4a498bfaa189dcb6184/packages/ui-react/src/components/ClipboardSearch.tsx)。
- **S7** [ConfirmDialog](https://github.com/qiyuanhuakai/deziro-ui/blob/0660fbb111073f65126bd4a498bfaa189dcb6184/packages/ui-react/src/components/ConfirmDialog.tsx)、[TagDialog](https://github.com/qiyuanhuakai/deziro-ui/blob/0660fbb111073f65126bd4a498bfaa189dcb6184/packages/ui-react/src/components/TagDialog.tsx)。
- **S8** [ThemedSelect](https://github.com/qiyuanhuakai/deziro-ui/blob/0660fbb111073f65126bd4a498bfaa189dcb6184/packages/ui-react/src/components/ThemedSelect.tsx)。
- **S9** [主题生成器](https://github.com/qiyuanhuakai/deziro-ui/blob/0660fbb111073f65126bd4a498bfaa189dcb6184/scripts/generate-native-ui-themes.mjs)、[Native style 类型](https://github.com/qiyuanhuakai/deziro-ui/blob/0660fbb111073f65126bd4a498bfaa189dcb6184/packages/ui-native/theme/widgets.go)、[Kit](https://github.com/qiyuanhuakai/deziro-ui/blob/0660fbb111073f65126bd4a498bfaa189dcb6184/packages/ui-native/uikit/styles.go)。
- **S10** [许可证边界](https://github.com/qiyuanhuakai/deziro-ui/blob/0660fbb111073f65126bd4a498bfaa189dcb6184/LICENSE.md)、[预设选择](https://github.com/qiyuanhuakai/deziro-ui/blob/0660fbb111073f65126bd4a498bfaa189dcb6184/packages/ui-presets/presets.go)。
- **S11** [交互/外观对照](https://github.com/qiyuanhuakai/deziro-ui/blob/0660fbb111073f65126bd4a498bfaa189dcb6184/scripts/compare-ui-components.mjs)、[列表行为测试](https://github.com/qiyuanhuakai/deziro-ui/blob/0660fbb111073f65126bd4a498bfaa189dcb6184/packages/ui-native/uikit/history_list_test.go)。
- **S12** [根 package.json](https://github.com/qiyuanhuakai/deziro-ui/blob/0660fbb111073f65126bd4a498bfaa189dcb6184/package.json)、[根 tsconfig](https://github.com/qiyuanhuakai/deziro-ui/blob/0660fbb111073f65126bd4a498bfaa189dcb6184/tsconfig.json)、[showcase 类型错误位置](https://github.com/qiyuanhuakai/deziro-ui/blob/0660fbb111073f65126bd4a498bfaa189dcb6184/packages/ui-react/showcase/form-menu-fixtures.tsx)。
- **S13** [presets.Imported](https://github.com/qiyuanhuakai/deziro-ui/blob/0660fbb111073f65126bd4a498bfaa189dcb6184/packages/ui-presets/imported.go)、[DezirClip Native 导入调用](https://github.com/qiyuanhuakai/dezirclip/blob/7cd1d8fcac516b62fea3e9b07fe2c5c10fb0ac0a/frontends/dzc-surface/cmd/dzc-desktop/native_appearance.go)、[产品 CSS 主题包](https://github.com/qiyuanhuakai/dezirclip/blob/7cd1d8fcac516b62fea3e9b07fe2c5c10fb0ac0a/src/shared/lib/themePackage.ts)、[主题包用例](https://github.com/qiyuanhuakai/dezirclip/blob/7cd1d8fcac516b62fea3e9b07fe2c5c10fb0ac0a/src/shared/lib/themePackage.test.ts)。

### 官方行为依据

- **E1** [React createPortal](https://react.dev/reference/react-dom/createPortal)：物理 DOM、React context 与事件的关系。
- **E2** [WAI-ARIA Modal Dialog Pattern](https://www.w3.org/WAI/ARIA/apg/patterns/dialog-modal/)：modal、初始焦点、Tab 范围与焦点归还。
- **E3** [WCAG 2.2 文本对比度说明](https://www.w3.org/WAI/WCAG22/Understanding/contrast-minimum.html)。
- **E4** [WCAG 2.2 非文本对比度说明](https://www.w3.org/WAI/WCAG22/Understanding/non-text-contrast.html)。
- **E5** [Go 方法声明](https://go.dev/ref/spec#Method_declarations)与[复合字面量](https://go.dev/ref/spec#Composite_literals)：包内 receiver 与 Go 1.27 的字段选择器约束。
- **E6** [Go Modules replace](https://go.dev/ref/mod#go-mod-file-replace)：替换规则在 main module 的生效范围。
- **E7** [GitHub GITHUB_TOKEN](https://docs.github.com/en/actions/concepts/security/github_token)：工作流触发与权限边界。
- **E8** [GitHub Releases API](https://docs.github.com/en/rest/releases/releases)：draft 可见性及候选 workflow 差异对发布权限的影响。

这些依据用于制定本库的可验证合同。本文没有把有限的自动化场景等同于完整无障碍认证，也没有把本次静态审查等同于实现或平台验收通过。
