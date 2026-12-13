# DezirClip 迁移对照

[返回组件库](../../README.md) · [当前组件能力](../components.md) · [0.7 迁移指南](../migration-0.7.md)

这些截图保留旧产品页面的迁移基线。部分页面组合已从公开包退役。新项目的用法见[独立示例](../../examples)。运行 `pnpm dev`，点击展示页的 **Migration gallery** 可以查看旧组合。


每张图左侧是 React WebView，右侧是 MyGo Native。对照覆盖平白（FlatWhite）与 Liquid Glass 的浅色和深色。输入框使用带内容的示例，简洁卡片操作栏和右键菜单展示悬浮后的状态。

剪贴板搜索与类型筛选图沿用 DezirClip 的页面布局，示例组合只用于展示。一个完整的输入框，下方是七种内容类型。新应用可以用通用搜索框与筛选组组合自己的页面。高级搜索栏和搜索历史也提供独立示例。双环快贴的内环是内容类型，外环是待粘贴的条目。双环直接显示在桌面上。适配左、右和顶部贴靠，展开的半环朝向屏幕内侧。

<details open>
<summary>平白（FlatWhite）深色</summary>

| 组件 | 两套库的实测画面 |
| --- | --- |
| 应用顶栏 | ![应用顶栏 WebView 与 Native](macos-dark/app-header.png) |
| 剪贴板搜索与类型筛选 | ![剪贴板搜索与类型筛选 WebView 与 Native](macos-dark/clipboard-search.png) |
| 虚拟历史列表 | ![虚拟历史列表 WebView 与 Native](macos-dark/history-list.png) |
| 文本卡片与字号 | ![小字号、长文本和隐私遮挡卡片](macos-dark/history-typography.png) |
| 紧凑卡片与大字号 | ![十八像素字号下的紧凑卡片](macos-dark/history-typography-compact.png) |
| 紧凑卡片与长字符串 | ![不可断开的长字符串在一行内截断](macos-dark/history-typography-compact-token.png) |
| 文字预览状态 | ![加载中、无预览和预览失败的卡片](macos-dark/history-preview-status.png) |
| 紧凑卡片的预览状态与置顶 | ![紧凑预览状态和贴边置顶标记](macos-dark/history-preview-status-compact.png) |
| 卡片自定义字体 | ![界面字体与等宽字体设置的实际效果](macos-dark/history-typography-custom.png) |
| 普通卡片中的富文本 | ![带粗体、斜体和链接的普通卡片](macos-dark/history-rich-text.png) |
| 紧凑卡片中的富文本 | ![紧凑模式下的富文本截断](macos-dark/history-rich-text-compact.png) |
| 富文本代码块的等宽字体 | ![使用自定义等宽字体的代码块](macos-dark/history-rich-code.png) |
| 紧凑卡片中的代码空行 | ![保留代码块空行并截断在卡片内](macos-dark/history-rich-code-compact.png) |
| 历史卡片 | ![历史卡片 WebView 与 Native](macos-dark/history-card.png) |
| 图片卡片的 OCR 状态和识别结果 | ![普通卡片展开 OCR 结果](macos-dark/history-ocr.png) |
| 简洁卡片的 OCR 结果 | ![简洁卡片展开 OCR 结果](macos-dark/history-ocr-compact.png) |
| 历史卡片信息栏 | ![历史卡片信息栏 WebView 与 Native](macos-dark/history-card-meta.png) |
| 简洁卡片悬浮操作栏 | ![简洁卡片悬浮操作栏 WebView 与 Native](macos-dark/history-card-compact-actions.png) |
| 简洁卡片已选中按钮悬浮 | ![简洁卡片已选中按钮悬浮 WebView 与 Native](macos-dark/history-card-compact-active-actions.png) |
| 普通卡片操作栏 | ![普通卡片已选中按钮悬浮 WebView 与 Native](macos-dark/history-card-inline-actions.png) |
| 剪贴板卡片标签 | ![标签的颜色、文字与圆角](macos-dark/history-tags.png) |
| 简洁卡片标签 | ![覆盖在卡片右下角的标签](macos-dark/history-tags-compact.png) |
| 文字处理侧边子菜单 | ![文字处理侧边子菜单 WebView 与 Native](macos-dark/context-menu.png) |
| 隐私侧边子菜单 | ![隐私侧边子菜单 WebView 与 Native](macos-dark/context-menu-privacy.png) |
| 文本、数字和多行输入框 | ![文本、数字和多行输入框 WebView 与 Native](macos-dark/text-fields.png) |
| 设置分组卡片 | ![设置分组卡片 WebView 与 Native](macos-dark/settings-section-card.png) |
| 设置项、说明和数字输入 | ![字体说明和数字输入框](macos-dark/settings-field.png) |
| 横屏设置分栏与通栏输入框 | ![横屏设置分栏 WebView 与 Native](macos-dark/settings-section-grid.png) |
| 设置选项卡片和更新通道 | ![设置选项卡片和更新通道 WebView 与 Native](macos-dark/settings-choices.png) |
| 窄栏选项卡片 | ![长标签换行与更新通道分段按钮](macos-dark/settings-choices-narrow.png) |
| 字体与默认应用选择器 | ![字体选中值和应用搜索结果](macos-dark/search-select.png) |
| 默认应用搜索无匹配项 | ![应用选择器的无匹配项提示](macos-dark/search-select-empty.png) |
| 默认应用搜索容错 | ![程序名称拼写错误时仍返回正确选项](macos-dark/search-select-typo.png) |
| 默认应用名称重音匹配 | ![用不带重音的名称查找应用](macos-dark/search-select-accented-app.png) |
| 多快捷键与移除按钮 | ![多快捷键与移除按钮 WebView 与 Native](macos-dark/hotkey-list.png) |
| Windows 接管 Win+V 时的快捷键列表 | ![Win+V 键帽和独立的快捷键移除按钮](macos-dark/hotkey-list-win-v.png) |
| 数字小键盘与标点快捷键 | ![主键区 1、小键盘 1 与分号的独立键帽](macos-dark/hotkey-list-extended.png) |
| 设置内删除按钮 | ![设置内删除按钮 WebView 与 Native](macos-dark/settings-remove.png) |
| 隐私规则卡片与应用排除输入框 | ![隐私规则行内确认和多行应用排除输入框](macos-dark/privacy-rules.png) |
| 应用排除输入框 | ![输入框获得焦点时的主题效果](macos-dark/privacy-source-exclusion-focus.png) |
| 隐私检测开关与自定义规则 | ![窄窗下的检测开关换行与拖动调高后的规则输入框](macos-dark/privacy-detection.png) |
| 表情收藏与添加 | ![表情收藏与添加 WebView 与 Native](macos-dark/emoji-favorites.png) |
| 空表情收藏 | ![空收藏提示和居中的添加按钮](macos-dark/emoji-favorites-empty.png) |
| 添加表情悬停 | ![添加按钮悬停后的轮廓和位移](macos-dark/emoji-favorites-hover.png) |
| 拖入表情图片 | ![拖入图片时的收藏区域提示](macos-dark/emoji-favorites-drop.png) |
| 数据路径和导入导出 | ![数据路径和导入导出 WebView 与 Native](macos-dark/settings-data.png) |
| 数据目录悬浮 | ![数据路径的主题悬浮样式](macos-dark/settings-data-hover.png) |
| 备份入口悬浮 | ![导出按钮的主题悬浮样式](macos-dark/settings-data-action-hover.png) |
| 备份导出 | ![导出格式、文件路径和操作按钮](macos-dark/backup-dialog.png) |
| 加密备份导出 | ![加密备份的密码和确认输入框](macos-dark/backup-dialog-encrypted.png) |
| 备份导入 | ![导入方式、文件路径和内容预览](macos-dark/backup-dialog-import.png) |
| 加密备份导入 | ![识别加密备份后显示密码输入框](macos-dark/backup-dialog-import-encrypted.png) |
| 确认覆盖导入 | ![勾选后启用覆盖导入](macos-dark/backup-dialog-replace.png) |
| 更新下载进度 | ![当前版本、通道版本和下载百分比](macos-dark/settings-update.png) |
| 更新签名与安装状态 | ![验证通过后的安装和重启状态](macos-dark/settings-update-installing.png) |
| 更新操作 | ![检查、安装和发布页](macos-dark/settings-update-actions.png) |
| 下载中的更新操作 | ![下载时的按钮状态](macos-dark/settings-update-actions-busy.png) |
| 标签管理操作栏 | ![标签管理操作栏 WebView 与 Native](macos-dark/tag-toolbar.png) |
| 标签批量选择栏 | ![清除选择、已选数量和删除](macos-dark/tag-batch-toolbar.png) |
| 标签卡片批量选择 | ![独立复选框与选中项](macos-dark/tag-history-selection.png) |
| 简洁标签卡片批量选择 | ![简洁卡片的选中状态](macos-dark/tag-history-selection-compact.png) |
| 快速粘贴面板 | ![65% 透明度设置下的面板、搜索框与选中结果](macos-dark/quick-paste-panel.png) |
| 快速粘贴双环 | ![完整双环 WebView 与 Native](macos-dark/quick-paste-rings.png) |
| 快速粘贴贴边半环 | ![贴左侧的半环 WebView 与 Native](macos-dark/quick-paste-rings-docked.png) |
| 快速粘贴顶部半环 | ![贴顶部的半环 WebView 与 Native](macos-dark/quick-paste-rings-top.png) |
| 主题管理 | ![内置主题、已导入主题及导出和移除操作](macos-dark/theme-manager.png) |
| 窄栏主题管理 | ![单列主题卡片与较长的导入主题名称](macos-dark/theme-manager-narrow.png) |
| 自定义背景 | ![更换和清除背景、文件名与透明度](macos-dark/background-settings.png) |
| 截图操作 | ![区域截图和全屏截图](macos-dark/capture-actions.png) |
| OCR 引擎状态 | ![OCR 可用状态与重试按钮](macos-dark/capture-engine.png) |
| 快速粘贴界面设置 | ![固定的 MyGo Native 界面](macos-dark/fixed-capture-renderer.png) |
| CLI 设置 | ![已安装 CLI、PATH 副本冲突与随包指南](macos-dark/cli-settings.png) |
| 标签选择器与搜索框 | ![窄屏标签选择、侧栏搜索与条目搜索](macos-dark/tag-search.png) |
| 搜索框标签建议 | ![标签建议、键盘选中态和主题色](macos-dark/tag-suggestions.png) |
| 标签建议空状态 | ![标签建议为空时的提示与重试](macos-dark/tag-suggestions-empty.png) |
| 设置栏长标题 | ![设置侧栏的长标题换行](macos-dark/settings-rail-long-label.png) |
| 字体选择 | ![下拉选项使用各自的字体](macos-dark/font-select.png) |
| 键盘打开字体长列表 | ![从键盘打开下拉列表后显示当前字体](macos-dark/font-select-keyboard.png) |
| 文本预览字号 | ![十八像素字号下的双行文本预览](macos-dark/preview-text.png) |
| 默认应用长名称 | ![默认应用菜单内的长名称换行](macos-dark/search-select-long-options.png) |
| 代码沿用文本程序 | ![代码选择器显示沿用的文本程序](macos-dark/search-select-app-inherited.png) |
| 同名程序 | ![默认应用菜单用路径区分同名程序](macos-dark/search-select-app-same-name.png) |
| 独立搜索历史 | ![独立搜索历史 WebView 与 Native](macos-dark/search-history.png) |
| 筛选项 | ![筛选项 WebView 与 Native](macos-dark/filters.png) |
| 匹配高亮 | ![匹配高亮 WebView 与 Native](macos-dark/highlight.png) |
| 下拉选择 | ![下拉选择 WebView 与 Native](macos-dark/select.png) |
| 设置导航 | ![设置导航 WebView 与 Native](macos-dark/settings-rail.png) |
| 设置页脚 | ![设置页脚 WebView 与 Native](macos-dark/settings-footer.png) |
| 设置折叠区 | ![设置折叠区 WebView 与 Native](macos-dark/disclosure.png) |
| 设置帮助 | ![设置帮助 WebView 与 Native](macos-dark/help.png) |
| 确认对话框 | ![确认对话框 WebView 与 Native](macos-dark/confirm.png) |
| 标签对话框 | ![标签对话框 WebView 与 Native](macos-dark/tag-dialog.png) |
| 删除标签内条目的确认框 | ![删除条目确认框 WebView 与 Native](macos-dark/tag-entry-delete.png) |
| 短提示 | ![短提示 WebView 与 Native](macos-dark/toast.png) |
| 进度提示 | ![进度提示 WebView 与 Native](macos-dark/progress.png) |
| 附件预览 | ![附件预览 WebView 与 Native](macos-dark/attachment-preview.png) |
| 紧凑附件卡片 | ![紧凑模式的附件缩略图和文件名](macos-dark/attachment-preview-compact.png) |
| 窄窗附件卡片 | ![窄窗下的附件列数和省略提示](macos-dark/attachment-preview-narrow.png) |
| 图片卡片 | ![不同原始尺寸的图片卡片](macos-dark/history-image.png) |
| 紧凑图片卡片 | ![紧凑模式的缩略图尺寸](macos-dark/history-image-compact.png) |
| 图片预览不可用 | ![图片不可用时的卡片状态](macos-dark/history-image-unavailable.png) |
| 固定预览工具栏 | ![固定预览工具栏 WebView 与 Native](macos-dark/preview-toolbar.png) |
| 悬浮预览工具栏 | ![悬浮预览工具栏 WebView 与 Native](macos-dark/preview-toolbar-hover.png) |
| 图片预览 | ![图片预览 WebView 与 Native](macos-dark/preview-image.png) |
| 预览窗口缩放手柄 | ![缩放手柄 WebView 与 Native](macos-dark/preview-resize-handles.png) |
| 滚轮感应区域 | ![滚轮感应区域 WebView 与 Native](macos-dark/wheel-hot-zone.png) |
| 设置开关 | ![设置开关 WebView 与 Native](macos-dark/settings-toggle.png) |
| 带说明的设置开关 | ![粘贴后置顶与 Win+V 开关](macos-dark/settings-toggle-help.png) |
| 窄栏设置开关与说明 | ![窄栏的文字与开关分行](macos-dark/settings-toggle-help-narrow.png) |
| 方向键预览从属设置 | ![方向键选择和预览开关](macos-dark/settings-keyboard-preview.png) |
| 设置滑块 | ![设置滑块 WebView 与 Native](macos-dark/settings-slider.png) |
| 快捷键绑定 | ![快捷键绑定 WebView 与 Native](macos-dark/hotkey-binding.png) |
| 快捷键冲突提示 | ![原位显示快捷键冲突](macos-dark/hotkey-binding-conflict.png) |
| 窄窗口长快捷键 | ![长快捷键的标签和键帽在窄窗口中换行](macos-dark/hotkey-binding-narrow.png) |
| 在说明中清除可选快捷键 | ![单快捷键的清除操作](macos-dark/hotkey-optional.png) |
| 回到顶部 | ![回到顶部 WebView 与 Native](macos-dark/scroll-to-top.png) |
| 表情与符号搜索框 | ![表情与符号搜索框 WebView 与 Native](macos-dark/character-search.png) |
| 表情标签页 | ![表情标签页 WebView 与 Native](macos-dark/emoji-tabs.png) |
| 表情网格与连续滚动 | ![表情网格 WebView 与 Native](macos-dark/emoji-grid.png) |
| 滚动时自动显示后续符号 | ![滚动到底部后的符号面板](macos-dark/character-panel-scroll.png) |
| 独立高级搜索栏 | ![独立高级搜索栏 WebView 与 Native](macos-dark/search-bar.png) |

</details>

<details>
<summary>平白（FlatWhite）浅色</summary>

| 组件 | 两套库的实测画面 |
| --- | --- |
| 应用顶栏 | ![应用顶栏 WebView 与 Native](app-header.png) |
| 剪贴板搜索与类型筛选 | ![剪贴板搜索与类型筛选 WebView 与 Native](clipboard-search.png) |
| 虚拟历史列表 | ![虚拟历史列表 WebView 与 Native](history-list.png) |
| 文本卡片与字号 | ![小字号、长文本和隐私遮挡卡片](history-typography.png) |
| 紧凑卡片与大字号 | ![十八像素字号下的紧凑卡片](history-typography-compact.png) |
| 紧凑卡片与长字符串 | ![不可断开的长字符串在一行内截断](history-typography-compact-token.png) |
| 文字预览状态 | ![加载中、无预览和预览失败的卡片](history-preview-status.png) |
| 紧凑卡片的预览状态与置顶 | ![紧凑预览状态和贴边置顶标记](history-preview-status-compact.png) |
| 卡片自定义字体 | ![界面字体与等宽字体设置的实际效果](history-typography-custom.png) |
| 普通卡片中的富文本 | ![带粗体、斜体和链接的普通卡片](history-rich-text.png) |
| 紧凑卡片中的富文本 | ![紧凑模式下的富文本截断](history-rich-text-compact.png) |
| 富文本代码块的等宽字体 | ![使用自定义等宽字体的代码块](history-rich-code.png) |
| 紧凑卡片中的代码空行 | ![保留代码块空行并截断在卡片内](history-rich-code-compact.png) |
| 历史卡片 | ![历史卡片 WebView 与 Native](history-card.png) |
| 图片卡片的 OCR 状态和识别结果 | ![普通卡片展开 OCR 结果](history-ocr.png) |
| 简洁卡片的 OCR 结果 | ![简洁卡片展开 OCR 结果](history-ocr-compact.png) |
| 历史卡片信息栏 | ![历史卡片信息栏 WebView 与 Native](history-card-meta.png) |
| 简洁卡片悬浮操作栏 | ![简洁卡片悬浮操作栏 WebView 与 Native](history-card-compact-actions.png) |
| 简洁卡片已选中按钮悬浮 | ![简洁卡片已选中按钮悬浮 WebView 与 Native](history-card-compact-active-actions.png) |
| 普通卡片操作栏 | ![普通卡片已选中按钮悬浮 WebView 与 Native](history-card-inline-actions.png) |
| 剪贴板卡片标签 | ![标签的颜色、文字与圆角](history-tags.png) |
| 简洁卡片标签 | ![覆盖在卡片右下角的标签](history-tags-compact.png) |
| 文字处理侧边子菜单 | ![文字处理侧边子菜单 WebView 与 Native](context-menu.png) |
| 隐私侧边子菜单 | ![隐私侧边子菜单 WebView 与 Native](context-menu-privacy.png) |
| 文本、数字和多行输入框 | ![文本、数字和多行输入框 WebView 与 Native](text-fields.png) |
| 设置分组卡片 | ![设置分组卡片 WebView 与 Native](settings-section-card.png) |
| 设置项、说明和数字输入 | ![字体说明和数字输入框](settings-field.png) |
| 横屏设置分栏与通栏输入框 | ![横屏设置分栏 WebView 与 Native](settings-section-grid.png) |
| 设置选项卡片和更新通道 | ![设置选项卡片和更新通道 WebView 与 Native](settings-choices.png) |
| 窄栏选项卡片 | ![长标签换行与更新通道分段按钮](settings-choices-narrow.png) |
| 字体与默认应用选择器 | ![字体选中值和应用搜索结果](search-select.png) |
| 默认应用搜索无匹配项 | ![应用选择器的无匹配项提示](search-select-empty.png) |
| 默认应用搜索容错 | ![程序名称拼写错误时仍返回正确选项](search-select-typo.png) |
| 默认应用名称重音匹配 | ![用不带重音的名称查找应用](search-select-accented-app.png) |
| 多快捷键与移除按钮 | ![多快捷键与移除按钮 WebView 与 Native](hotkey-list.png) |
| Windows 接管 Win+V 时的快捷键列表 | ![Win+V 键帽和独立的快捷键移除按钮](hotkey-list-win-v.png) |
| 数字小键盘与标点快捷键 | ![主键区 1、小键盘 1 与分号的独立键帽](hotkey-list-extended.png) |
| 设置内删除按钮 | ![设置内删除按钮 WebView 与 Native](settings-remove.png) |
| 隐私规则卡片与应用排除输入框 | ![隐私规则行内确认和多行应用排除输入框](privacy-rules.png) |
| 应用排除输入框 | ![输入框获得焦点时的主题效果](privacy-source-exclusion-focus.png) |
| 隐私检测开关与自定义规则 | ![窄窗下的检测开关换行与拖动调高后的规则输入框](privacy-detection.png) |
| 表情收藏与添加 | ![表情收藏与添加 WebView 与 Native](emoji-favorites.png) |
| 空表情收藏 | ![空收藏提示和居中的添加按钮](emoji-favorites-empty.png) |
| 添加表情悬停 | ![添加按钮悬停后的轮廓和位移](emoji-favorites-hover.png) |
| 拖入表情图片 | ![拖入图片时的收藏区域提示](emoji-favorites-drop.png) |
| 数据路径和导入导出 | ![数据路径和导入导出 WebView 与 Native](settings-data.png) |
| 数据目录悬浮 | ![数据路径的主题悬浮样式](settings-data-hover.png) |
| 备份入口悬浮 | ![导出按钮的主题悬浮样式](settings-data-action-hover.png) |
| 备份导出 | ![导出格式、文件路径和操作按钮](backup-dialog.png) |
| 加密备份导出 | ![加密备份的密码和确认输入框](backup-dialog-encrypted.png) |
| 备份导入 | ![导入方式、文件路径和内容预览](backup-dialog-import.png) |
| 加密备份导入 | ![识别加密备份后显示密码输入框](backup-dialog-import-encrypted.png) |
| 确认覆盖导入 | ![勾选后启用覆盖导入](backup-dialog-replace.png) |
| 更新下载进度 | ![当前版本、通道版本和下载百分比](settings-update.png) |
| 更新签名与安装状态 | ![验证通过后的安装和重启状态](settings-update-installing.png) |
| 更新操作 | ![检查、安装和发布页](settings-update-actions.png) |
| 下载中的更新操作 | ![下载时的按钮状态](settings-update-actions-busy.png) |
| 标签管理操作栏 | ![标签管理操作栏 WebView 与 Native](tag-toolbar.png) |
| 标签批量选择栏 | ![清除选择、已选数量和删除](tag-batch-toolbar.png) |
| 标签卡片批量选择 | ![独立复选框与选中项](tag-history-selection.png) |
| 简洁标签卡片批量选择 | ![简洁卡片的选中状态](tag-history-selection-compact.png) |
| 快速粘贴面板 | ![65% 透明度设置下的面板、搜索框与选中结果](quick-paste-panel.png) |
| 快速粘贴双环 | ![完整双环 WebView 与 Native](quick-paste-rings.png) |
| 快速粘贴贴边半环 | ![贴左侧的半环 WebView 与 Native](quick-paste-rings-docked.png) |
| 快速粘贴顶部半环 | ![贴顶部的半环 WebView 与 Native](quick-paste-rings-top.png) |
| 主题管理 | ![内置主题、已导入主题及导出和移除操作](theme-manager.png) |
| 窄栏主题管理 | ![单列主题卡片与较长的导入主题名称](theme-manager-narrow.png) |
| 自定义背景 | ![更换和清除背景、文件名与透明度](background-settings.png) |
| 截图操作 | ![区域截图和全屏截图](capture-actions.png) |
| OCR 引擎状态 | ![OCR 可用状态与重试按钮](capture-engine.png) |
| 快速粘贴界面设置 | ![固定的 MyGo Native 界面](fixed-capture-renderer.png) |
| CLI 设置 | ![已安装 CLI、PATH 副本冲突与随包指南](cli-settings.png) |
| 标签选择器与搜索框 | ![窄屏标签选择、侧栏搜索与条目搜索](tag-search.png) |
| 搜索框标签建议 | ![标签建议、键盘选中态和主题色](tag-suggestions.png) |
| 标签建议空状态 | ![标签建议为空时的提示与重试](tag-suggestions-empty.png) |
| 设置栏长标题 | ![设置侧栏的长标题换行](settings-rail-long-label.png) |
| 字体选择 | ![下拉选项使用各自的字体](font-select.png) |
| 键盘打开字体长列表 | ![从键盘打开下拉列表后显示当前字体](font-select-keyboard.png) |
| 文本预览字号 | ![十八像素字号下的双行文本预览](preview-text.png) |
| 默认应用长名称 | ![默认应用菜单内的长名称换行](search-select-long-options.png) |
| 代码沿用文本程序 | ![代码选择器显示沿用的文本程序](search-select-app-inherited.png) |
| 同名程序 | ![默认应用菜单用路径区分同名程序](search-select-app-same-name.png) |
| 独立搜索历史 | ![独立搜索历史 WebView 与 Native](search-history.png) |
| 筛选项 | ![筛选项 WebView 与 Native](filters.png) |
| 匹配高亮 | ![匹配高亮 WebView 与 Native](highlight.png) |
| 下拉选择 | ![下拉选择 WebView 与 Native](select.png) |
| 设置导航 | ![设置导航 WebView 与 Native](settings-rail.png) |
| 设置页脚 | ![设置页脚 WebView 与 Native](settings-footer.png) |
| 设置折叠区 | ![设置折叠区 WebView 与 Native](disclosure.png) |
| 设置帮助 | ![设置帮助 WebView 与 Native](help.png) |
| 确认对话框 | ![确认对话框 WebView 与 Native](confirm.png) |
| 标签对话框 | ![标签对话框 WebView 与 Native](tag-dialog.png) |
| 删除标签内条目的确认框 | ![删除条目确认框 WebView 与 Native](tag-entry-delete.png) |
| 短提示 | ![短提示 WebView 与 Native](toast.png) |
| 进度提示 | ![进度提示 WebView 与 Native](progress.png) |
| 附件预览 | ![附件预览 WebView 与 Native](attachment-preview.png) |
| 紧凑附件卡片 | ![紧凑模式的附件缩略图和文件名](attachment-preview-compact.png) |
| 窄窗附件卡片 | ![窄窗下的附件列数和省略提示](attachment-preview-narrow.png) |
| 图片卡片 | ![不同原始尺寸的图片卡片](history-image.png) |
| 紧凑图片卡片 | ![紧凑模式的缩略图尺寸](history-image-compact.png) |
| 图片预览不可用 | ![图片不可用时的卡片状态](history-image-unavailable.png) |
| 固定预览工具栏 | ![固定预览工具栏 WebView 与 Native](preview-toolbar.png) |
| 悬浮预览工具栏 | ![悬浮预览工具栏 WebView 与 Native](preview-toolbar-hover.png) |
| 图片预览 | ![图片预览 WebView 与 Native](preview-image.png) |
| 预览窗口缩放手柄 | ![缩放手柄 WebView 与 Native](preview-resize-handles.png) |
| 滚轮感应区域 | ![滚轮感应区域 WebView 与 Native](wheel-hot-zone.png) |
| 设置开关 | ![设置开关 WebView 与 Native](settings-toggle.png) |
| 带说明的设置开关 | ![粘贴后置顶与 Win+V 开关](settings-toggle-help.png) |
| 窄栏设置开关与说明 | ![窄栏的文字与开关分行](settings-toggle-help-narrow.png) |
| 方向键预览从属设置 | ![方向键选择和预览开关](settings-keyboard-preview.png) |
| 设置滑块 | ![设置滑块 WebView 与 Native](settings-slider.png) |
| 快捷键绑定 | ![快捷键绑定 WebView 与 Native](hotkey-binding.png) |
| 快捷键冲突提示 | ![原位显示快捷键冲突](hotkey-binding-conflict.png) |
| 窄窗口长快捷键 | ![长快捷键的标签和键帽在窄窗口中换行](hotkey-binding-narrow.png) |
| 在说明中清除可选快捷键 | ![单快捷键的清除操作](hotkey-optional.png) |
| 回到顶部 | ![回到顶部 WebView 与 Native](scroll-to-top.png) |
| 表情与符号搜索框 | ![表情与符号搜索框 WebView 与 Native](character-search.png) |
| 表情标签页 | ![表情标签页 WebView 与 Native](emoji-tabs.png) |
| 表情网格与连续滚动 | ![表情网格 WebView 与 Native](emoji-grid.png) |
| 滚动时自动显示后续符号 | ![滚动到底部后的符号面板](character-panel-scroll.png) |
| 独立高级搜索栏 | ![独立高级搜索栏 WebView 与 Native](search-bar.png) |

</details>

<details>
<summary>Liquid Glass 浅色</summary>

| 组件 | 两套库的实测画面 |
| --- | --- |
| 应用顶栏 | ![应用顶栏 WebView 与 Native](liquid-glass-light/app-header.png) |
| 剪贴板搜索与类型筛选 | ![剪贴板搜索与类型筛选 WebView 与 Native](liquid-glass-light/clipboard-search.png) |
| 虚拟历史列表 | ![虚拟历史列表 WebView 与 Native](liquid-glass-light/history-list.png) |
| 文本卡片与字号 | ![小字号、长文本和隐私遮挡卡片](liquid-glass-light/history-typography.png) |
| 紧凑卡片与大字号 | ![十八像素字号下的紧凑卡片](liquid-glass-light/history-typography-compact.png) |
| 紧凑卡片与长字符串 | ![不可断开的长字符串在一行内截断](liquid-glass-light/history-typography-compact-token.png) |
| 文字预览状态 | ![加载中、无预览和预览失败的卡片](liquid-glass-light/history-preview-status.png) |
| 紧凑卡片的预览状态与置顶 | ![紧凑预览状态和贴边置顶标记](liquid-glass-light/history-preview-status-compact.png) |
| 卡片自定义字体 | ![界面字体与等宽字体设置的实际效果](liquid-glass-light/history-typography-custom.png) |
| 普通卡片中的富文本 | ![带粗体、斜体和链接的普通卡片](liquid-glass-light/history-rich-text.png) |
| 紧凑卡片中的富文本 | ![紧凑模式下的富文本截断](liquid-glass-light/history-rich-text-compact.png) |
| 富文本代码块的等宽字体 | ![使用自定义等宽字体的代码块](liquid-glass-light/history-rich-code.png) |
| 紧凑卡片中的代码空行 | ![保留代码块空行并截断在卡片内](liquid-glass-light/history-rich-code-compact.png) |
| 历史卡片 | ![历史卡片 WebView 与 Native](liquid-glass-light/history-card.png) |
| 图片卡片的 OCR 状态和识别结果 | ![普通卡片展开 OCR 结果](liquid-glass-light/history-ocr.png) |
| 简洁卡片的 OCR 结果 | ![简洁卡片展开 OCR 结果](liquid-glass-light/history-ocr-compact.png) |
| 历史卡片信息栏 | ![历史卡片信息栏 WebView 与 Native](liquid-glass-light/history-card-meta.png) |
| 简洁卡片悬浮操作栏 | ![简洁卡片悬浮操作栏 WebView 与 Native](liquid-glass-light/history-card-compact-actions.png) |
| 简洁卡片已选中按钮悬浮 | ![简洁卡片已选中按钮悬浮 WebView 与 Native](liquid-glass-light/history-card-compact-active-actions.png) |
| 普通卡片操作栏 | ![普通卡片已选中按钮悬浮 WebView 与 Native](liquid-glass-light/history-card-inline-actions.png) |
| 剪贴板卡片标签 | ![标签的颜色、文字与圆角](liquid-glass-light/history-tags.png) |
| 简洁卡片标签 | ![覆盖在卡片右下角的标签](liquid-glass-light/history-tags-compact.png) |
| 文字处理侧边子菜单 | ![文字处理侧边子菜单 WebView 与 Native](liquid-glass-light/context-menu.png) |
| 隐私侧边子菜单 | ![隐私侧边子菜单 WebView 与 Native](liquid-glass-light/context-menu-privacy.png) |
| 文本、数字和多行输入框 | ![文本、数字和多行输入框 WebView 与 Native](liquid-glass-light/text-fields.png) |
| 设置分组卡片 | ![设置分组卡片 WebView 与 Native](liquid-glass-light/settings-section-card.png) |
| 设置项、说明和数字输入 | ![字体说明和数字输入框](liquid-glass-light/settings-field.png) |
| 横屏设置分栏与通栏输入框 | ![横屏设置分栏 WebView 与 Native](liquid-glass-light/settings-section-grid.png) |
| 设置选项卡片和更新通道 | ![设置选项卡片和更新通道 WebView 与 Native](liquid-glass-light/settings-choices.png) |
| 窄栏选项卡片 | ![长标签换行与更新通道分段按钮](liquid-glass-light/settings-choices-narrow.png) |
| 字体与默认应用选择器 | ![字体选中值和应用搜索结果](liquid-glass-light/search-select.png) |
| 默认应用搜索无匹配项 | ![应用选择器的无匹配项提示](liquid-glass-light/search-select-empty.png) |
| 默认应用搜索容错 | ![程序名称拼写错误时仍返回正确选项](liquid-glass-light/search-select-typo.png) |
| 默认应用名称重音匹配 | ![用不带重音的名称查找应用](liquid-glass-light/search-select-accented-app.png) |
| 多快捷键与移除按钮 | ![多快捷键与移除按钮 WebView 与 Native](liquid-glass-light/hotkey-list.png) |
| Windows 接管 Win+V 时的快捷键列表 | ![Win+V 键帽和独立的快捷键移除按钮](liquid-glass-light/hotkey-list-win-v.png) |
| 数字小键盘与标点快捷键 | ![主键区 1、小键盘 1 与分号的独立键帽](liquid-glass-light/hotkey-list-extended.png) |
| 设置内删除按钮 | ![设置内删除按钮 WebView 与 Native](liquid-glass-light/settings-remove.png) |
| 隐私规则卡片与应用排除输入框 | ![隐私规则行内确认和多行应用排除输入框](liquid-glass-light/privacy-rules.png) |
| 应用排除输入框 | ![输入框获得焦点时的主题效果](liquid-glass-light/privacy-source-exclusion-focus.png) |
| 隐私检测开关与自定义规则 | ![窄窗下的检测开关换行与拖动调高后的规则输入框](liquid-glass-light/privacy-detection.png) |
| 表情收藏与添加 | ![表情收藏与添加 WebView 与 Native](liquid-glass-light/emoji-favorites.png) |
| 空表情收藏 | ![空收藏提示和居中的添加按钮](liquid-glass-light/emoji-favorites-empty.png) |
| 添加表情悬停 | ![添加按钮悬停后的轮廓和位移](liquid-glass-light/emoji-favorites-hover.png) |
| 拖入表情图片 | ![拖入图片时的收藏区域提示](liquid-glass-light/emoji-favorites-drop.png) |
| 数据路径和导入导出 | ![数据路径和导入导出 WebView 与 Native](liquid-glass-light/settings-data.png) |
| 数据目录悬浮 | ![数据路径的主题悬浮样式](liquid-glass-light/settings-data-hover.png) |
| 备份入口悬浮 | ![导出按钮的主题悬浮样式](liquid-glass-light/settings-data-action-hover.png) |
| 备份导出 | ![导出格式、文件路径和操作按钮](liquid-glass-light/backup-dialog.png) |
| 加密备份导出 | ![加密备份的密码和确认输入框](liquid-glass-light/backup-dialog-encrypted.png) |
| 备份导入 | ![导入方式、文件路径和内容预览](liquid-glass-light/backup-dialog-import.png) |
| 加密备份导入 | ![识别加密备份后显示密码输入框](liquid-glass-light/backup-dialog-import-encrypted.png) |
| 确认覆盖导入 | ![勾选后启用覆盖导入](liquid-glass-light/backup-dialog-replace.png) |
| 玻璃弹窗背景 | ![浅色玻璃下仍可辨认的设置页内容](liquid-glass-light/backup-dialog-glass.png) |
| 更新下载进度 | ![当前版本、通道版本和下载百分比](liquid-glass-light/settings-update.png) |
| 更新签名与安装状态 | ![验证通过后的安装和重启状态](liquid-glass-light/settings-update-installing.png) |
| 更新操作 | ![检查、安装和发布页](liquid-glass-light/settings-update-actions.png) |
| 下载中的更新操作 | ![下载时的按钮状态](liquid-glass-light/settings-update-actions-busy.png) |
| 透明度 20% | ![透明度 20% 下的设置卡片、下拉菜单和历史卡片](liquid-glass-light/surface-opacity-20.png) |
| 透明度 85% | ![透明度 85% 下的设置卡片、下拉菜单和历史卡片](liquid-glass-light/surface-opacity-85.png) |
| 标签管理操作栏 | ![标签管理操作栏 WebView 与 Native](liquid-glass-light/tag-toolbar.png) |
| 标签批量选择栏 | ![清除选择、已选数量和删除](liquid-glass-light/tag-batch-toolbar.png) |
| 标签卡片批量选择 | ![独立复选框与选中项](liquid-glass-light/tag-history-selection.png) |
| 简洁标签卡片批量选择 | ![简洁卡片的选中状态](liquid-glass-light/tag-history-selection-compact.png) |
| 快速粘贴面板 | ![65% 透明度设置下的面板、搜索框与选中结果](liquid-glass-light/quick-paste-panel.png) |
| 快速粘贴双环 | ![完整双环 WebView 与 Native](liquid-glass-light/quick-paste-rings.png) |
| 快速粘贴贴边半环 | ![贴左侧的半环 WebView 与 Native](liquid-glass-light/quick-paste-rings-docked.png) |
| 快速粘贴顶部半环 | ![贴顶部的半环 WebView 与 Native](liquid-glass-light/quick-paste-rings-top.png) |
| 主题管理 | ![内置主题、已导入主题及导出和移除操作](liquid-glass-light/theme-manager.png) |
| 窄栏主题管理 | ![单列主题卡片与较长的导入主题名称](liquid-glass-light/theme-manager-narrow.png) |
| 自定义背景 | ![更换和清除背景、文件名与透明度](liquid-glass-light/background-settings.png) |
| 截图操作 | ![区域截图和全屏截图](liquid-glass-light/capture-actions.png) |
| OCR 引擎状态 | ![OCR 可用状态与重试按钮](liquid-glass-light/capture-engine.png) |
| 快速粘贴界面设置 | ![固定的 MyGo Native 界面](liquid-glass-light/fixed-capture-renderer.png) |
| CLI 设置 | ![已安装 CLI、PATH 副本冲突与随包指南](liquid-glass-light/cli-settings.png) |
| 标签选择器与搜索框 | ![窄屏标签选择、侧栏搜索与条目搜索](liquid-glass-light/tag-search.png) |
| 搜索框标签建议 | ![标签建议、键盘选中态和主题色](liquid-glass-light/tag-suggestions.png) |
| 标签建议空状态 | ![标签建议为空时的提示与重试](liquid-glass-light/tag-suggestions-empty.png) |
| 设置栏长标题 | ![设置侧栏的长标题换行](liquid-glass-light/settings-rail-long-label.png) |
| 字体选择 | ![下拉选项使用各自的字体](liquid-glass-light/font-select.png) |
| 键盘打开字体长列表 | ![从键盘打开下拉列表后显示当前字体](liquid-glass-light/font-select-keyboard.png) |
| 文本预览字号 | ![十八像素字号下的双行文本预览](liquid-glass-light/preview-text.png) |
| 默认应用长名称 | ![默认应用菜单内的长名称换行](liquid-glass-light/search-select-long-options.png) |
| 代码沿用文本程序 | ![代码选择器显示沿用的文本程序](liquid-glass-light/search-select-app-inherited.png) |
| 同名程序 | ![默认应用菜单用路径区分同名程序](liquid-glass-light/search-select-app-same-name.png) |
| 独立搜索历史 | ![独立搜索历史 WebView 与 Native](liquid-glass-light/search-history.png) |
| 筛选项 | ![筛选项 WebView 与 Native](liquid-glass-light/filters.png) |
| 匹配高亮 | ![匹配高亮 WebView 与 Native](liquid-glass-light/highlight.png) |
| 下拉选择 | ![下拉选择 WebView 与 Native](liquid-glass-light/select.png) |
| 设置导航 | ![设置导航 WebView 与 Native](liquid-glass-light/settings-rail.png) |
| 设置页脚 | ![设置页脚 WebView 与 Native](liquid-glass-light/settings-footer.png) |
| 设置折叠区 | ![设置折叠区 WebView 与 Native](liquid-glass-light/disclosure.png) |
| 设置帮助 | ![设置帮助 WebView 与 Native](liquid-glass-light/help.png) |
| 确认对话框 | ![确认对话框 WebView 与 Native](liquid-glass-light/confirm.png) |
| 标签对话框 | ![标签对话框 WebView 与 Native](liquid-glass-light/tag-dialog.png) |
| 删除标签内条目的确认框 | ![删除条目确认框 WebView 与 Native](liquid-glass-light/tag-entry-delete.png) |
| 短提示 | ![短提示 WebView 与 Native](liquid-glass-light/toast.png) |
| 进度提示 | ![进度提示 WebView 与 Native](liquid-glass-light/progress.png) |
| 附件预览 | ![附件预览 WebView 与 Native](liquid-glass-light/attachment-preview.png) |
| 紧凑附件卡片 | ![紧凑模式的附件缩略图和文件名](liquid-glass-light/attachment-preview-compact.png) |
| 窄窗附件卡片 | ![窄窗下的附件列数和省略提示](liquid-glass-light/attachment-preview-narrow.png) |
| 图片卡片 | ![不同原始尺寸的图片卡片](liquid-glass-light/history-image.png) |
| 紧凑图片卡片 | ![紧凑模式的缩略图尺寸](liquid-glass-light/history-image-compact.png) |
| 图片预览不可用 | ![图片不可用时的卡片状态](liquid-glass-light/history-image-unavailable.png) |
| 固定预览工具栏 | ![固定预览工具栏 WebView 与 Native](liquid-glass-light/preview-toolbar.png) |
| 悬浮预览工具栏 | ![悬浮预览工具栏 WebView 与 Native](liquid-glass-light/preview-toolbar-hover.png) |
| 图片预览 | ![图片预览 WebView 与 Native](liquid-glass-light/preview-image.png) |
| 预览窗口缩放手柄 | ![缩放手柄 WebView 与 Native](liquid-glass-light/preview-resize-handles.png) |
| 滚轮感应区域 | ![滚轮感应区域 WebView 与 Native](liquid-glass-light/wheel-hot-zone.png) |
| 设置开关 | ![设置开关 WebView 与 Native](liquid-glass-light/settings-toggle.png) |
| 带说明的设置开关 | ![粘贴后置顶与 Win+V 开关](liquid-glass-light/settings-toggle-help.png) |
| 窄栏设置开关与说明 | ![窄栏的文字与开关分行](liquid-glass-light/settings-toggle-help-narrow.png) |
| 方向键预览从属设置 | ![方向键选择和预览开关](liquid-glass-light/settings-keyboard-preview.png) |
| 设置滑块 | ![设置滑块 WebView 与 Native](liquid-glass-light/settings-slider.png) |
| 快捷键绑定 | ![快捷键绑定 WebView 与 Native](liquid-glass-light/hotkey-binding.png) |
| 快捷键冲突提示 | ![原位显示快捷键冲突](liquid-glass-light/hotkey-binding-conflict.png) |
| 窄窗口长快捷键 | ![长快捷键的标签和键帽在窄窗口中换行](liquid-glass-light/hotkey-binding-narrow.png) |
| 在说明中清除可选快捷键 | ![单快捷键的清除操作](liquid-glass-light/hotkey-optional.png) |
| 回到顶部 | ![回到顶部 WebView 与 Native](liquid-glass-light/scroll-to-top.png) |
| 表情与符号搜索框 | ![表情与符号搜索框 WebView 与 Native](liquid-glass-light/character-search.png) |
| 表情标签页 | ![表情标签页 WebView 与 Native](liquid-glass-light/emoji-tabs.png) |
| 表情网格与连续滚动 | ![表情网格 WebView 与 Native](liquid-glass-light/emoji-grid.png) |
| 滚动时自动显示后续符号 | ![滚动到底部后的符号面板](liquid-glass-light/character-panel-scroll.png) |
| 独立高级搜索栏 | ![独立高级搜索栏 WebView 与 Native](liquid-glass-light/search-bar.png) |

</details>

<details>
<summary>Liquid Glass 深色</summary>

| 组件 | 两套库的实测画面 |
| --- | --- |
| 应用顶栏 | ![应用顶栏 WebView 与 Native](liquid-glass-dark/app-header.png) |
| 剪贴板搜索与类型筛选 | ![剪贴板搜索与类型筛选 WebView 与 Native](liquid-glass-dark/clipboard-search.png) |
| 虚拟历史列表 | ![虚拟历史列表 WebView 与 Native](liquid-glass-dark/history-list.png) |
| 文本卡片与字号 | ![小字号、长文本和隐私遮挡卡片](liquid-glass-dark/history-typography.png) |
| 紧凑卡片与大字号 | ![十八像素字号下的紧凑卡片](liquid-glass-dark/history-typography-compact.png) |
| 紧凑卡片与长字符串 | ![不可断开的长字符串在一行内截断](liquid-glass-dark/history-typography-compact-token.png) |
| 文字预览状态 | ![加载中、无预览和预览失败的卡片](liquid-glass-dark/history-preview-status.png) |
| 紧凑卡片的预览状态与置顶 | ![紧凑预览状态和贴边置顶标记](liquid-glass-dark/history-preview-status-compact.png) |
| 卡片自定义字体 | ![界面字体与等宽字体设置的实际效果](liquid-glass-dark/history-typography-custom.png) |
| 普通卡片中的富文本 | ![带粗体、斜体和链接的普通卡片](liquid-glass-dark/history-rich-text.png) |
| 紧凑卡片中的富文本 | ![紧凑模式下的富文本截断](liquid-glass-dark/history-rich-text-compact.png) |
| 富文本代码块的等宽字体 | ![使用自定义等宽字体的代码块](liquid-glass-dark/history-rich-code.png) |
| 紧凑卡片中的代码空行 | ![保留代码块空行并截断在卡片内](liquid-glass-dark/history-rich-code-compact.png) |
| 历史卡片 | ![历史卡片 WebView 与 Native](liquid-glass-dark/history-card.png) |
| 图片卡片的 OCR 状态和识别结果 | ![普通卡片展开 OCR 结果](liquid-glass-dark/history-ocr.png) |
| 简洁卡片的 OCR 结果 | ![简洁卡片展开 OCR 结果](liquid-glass-dark/history-ocr-compact.png) |
| 历史卡片信息栏 | ![历史卡片信息栏 WebView 与 Native](liquid-glass-dark/history-card-meta.png) |
| 简洁卡片悬浮操作栏 | ![简洁卡片悬浮操作栏 WebView 与 Native](liquid-glass-dark/history-card-compact-actions.png) |
| 简洁卡片已选中按钮悬浮 | ![简洁卡片已选中按钮悬浮 WebView 与 Native](liquid-glass-dark/history-card-compact-active-actions.png) |
| 普通卡片操作栏 | ![普通卡片已选中按钮悬浮 WebView 与 Native](liquid-glass-dark/history-card-inline-actions.png) |
| 剪贴板卡片标签 | ![标签的颜色、文字与圆角](liquid-glass-dark/history-tags.png) |
| 简洁卡片标签 | ![覆盖在卡片右下角的标签](liquid-glass-dark/history-tags-compact.png) |
| 文字处理侧边子菜单 | ![文字处理侧边子菜单 WebView 与 Native](liquid-glass-dark/context-menu.png) |
| 隐私侧边子菜单 | ![隐私侧边子菜单 WebView 与 Native](liquid-glass-dark/context-menu-privacy.png) |
| 文本、数字和多行输入框 | ![文本、数字和多行输入框 WebView 与 Native](liquid-glass-dark/text-fields.png) |
| 设置分组卡片 | ![设置分组卡片 WebView 与 Native](liquid-glass-dark/settings-section-card.png) |
| 设置项、说明和数字输入 | ![字体说明和数字输入框](liquid-glass-dark/settings-field.png) |
| 横屏设置分栏与通栏输入框 | ![横屏设置分栏 WebView 与 Native](liquid-glass-dark/settings-section-grid.png) |
| 设置选项卡片和更新通道 | ![设置选项卡片和更新通道 WebView 与 Native](liquid-glass-dark/settings-choices.png) |
| 窄栏选项卡片 | ![长标签换行与更新通道分段按钮](liquid-glass-dark/settings-choices-narrow.png) |
| 字体与默认应用选择器 | ![字体选中值和应用搜索结果](liquid-glass-dark/search-select.png) |
| 默认应用搜索无匹配项 | ![应用选择器的无匹配项提示](liquid-glass-dark/search-select-empty.png) |
| 默认应用搜索容错 | ![程序名称拼写错误时仍返回正确选项](liquid-glass-dark/search-select-typo.png) |
| 默认应用名称重音匹配 | ![用不带重音的名称查找应用](liquid-glass-dark/search-select-accented-app.png) |
| 多快捷键与移除按钮 | ![多快捷键与移除按钮 WebView 与 Native](liquid-glass-dark/hotkey-list.png) |
| Windows 接管 Win+V 时的快捷键列表 | ![Win+V 键帽和独立的快捷键移除按钮](liquid-glass-dark/hotkey-list-win-v.png) |
| 数字小键盘与标点快捷键 | ![主键区 1、小键盘 1 与分号的独立键帽](liquid-glass-dark/hotkey-list-extended.png) |
| 设置内删除按钮 | ![设置内删除按钮 WebView 与 Native](liquid-glass-dark/settings-remove.png) |
| 隐私规则卡片与应用排除输入框 | ![隐私规则行内确认和多行应用排除输入框](liquid-glass-dark/privacy-rules.png) |
| 应用排除输入框 | ![输入框获得焦点时的主题效果](liquid-glass-dark/privacy-source-exclusion-focus.png) |
| 隐私检测开关与自定义规则 | ![窄窗下的检测开关换行与拖动调高后的规则输入框](liquid-glass-dark/privacy-detection.png) |
| 表情收藏与添加 | ![表情收藏与添加 WebView 与 Native](liquid-glass-dark/emoji-favorites.png) |
| 空表情收藏 | ![空收藏提示和居中的添加按钮](liquid-glass-dark/emoji-favorites-empty.png) |
| 添加表情悬停 | ![添加按钮悬停后的轮廓和位移](liquid-glass-dark/emoji-favorites-hover.png) |
| 拖入表情图片 | ![拖入图片时的收藏区域提示](liquid-glass-dark/emoji-favorites-drop.png) |
| 数据路径和导入导出 | ![数据路径和导入导出 WebView 与 Native](liquid-glass-dark/settings-data.png) |
| 数据目录悬浮 | ![数据路径的主题悬浮样式](liquid-glass-dark/settings-data-hover.png) |
| 备份入口悬浮 | ![导出按钮的主题悬浮样式](liquid-glass-dark/settings-data-action-hover.png) |
| 备份导出 | ![导出格式、文件路径和操作按钮](liquid-glass-dark/backup-dialog.png) |
| 加密备份导出 | ![加密备份的密码和确认输入框](liquid-glass-dark/backup-dialog-encrypted.png) |
| 备份导入 | ![导入方式、文件路径和内容预览](liquid-glass-dark/backup-dialog-import.png) |
| 加密备份导入 | ![识别加密备份后显示密码输入框](liquid-glass-dark/backup-dialog-import-encrypted.png) |
| 确认覆盖导入 | ![勾选后启用覆盖导入](liquid-glass-dark/backup-dialog-replace.png) |
| 玻璃弹窗背景 | ![深色玻璃下仍可辨认的设置页内容](liquid-glass-dark/backup-dialog-glass.png) |
| 更新下载进度 | ![当前版本、通道版本和下载百分比](liquid-glass-dark/settings-update.png) |
| 更新签名与安装状态 | ![验证通过后的安装和重启状态](liquid-glass-dark/settings-update-installing.png) |
| 更新操作 | ![检查、安装和发布页](liquid-glass-dark/settings-update-actions.png) |
| 下载中的更新操作 | ![下载时的按钮状态](liquid-glass-dark/settings-update-actions-busy.png) |
| 透明度 20% | ![透明度 20% 下的设置卡片、下拉菜单和历史卡片](liquid-glass-dark/surface-opacity-20.png) |
| 透明度 85% | ![透明度 85% 下的设置卡片、下拉菜单和历史卡片](liquid-glass-dark/surface-opacity-85.png) |
| 标签管理操作栏 | ![标签管理操作栏 WebView 与 Native](liquid-glass-dark/tag-toolbar.png) |
| 标签批量选择栏 | ![清除选择、已选数量和删除](liquid-glass-dark/tag-batch-toolbar.png) |
| 标签卡片批量选择 | ![独立复选框与选中项](liquid-glass-dark/tag-history-selection.png) |
| 简洁标签卡片批量选择 | ![简洁卡片的选中状态](liquid-glass-dark/tag-history-selection-compact.png) |
| 快速粘贴面板 | ![65% 透明度设置下的面板、搜索框与选中结果](liquid-glass-dark/quick-paste-panel.png) |
| 快速粘贴双环 | ![完整双环 WebView 与 Native](liquid-glass-dark/quick-paste-rings.png) |
| 快速粘贴贴边半环 | ![贴左侧的半环 WebView 与 Native](liquid-glass-dark/quick-paste-rings-docked.png) |
| 快速粘贴顶部半环 | ![贴顶部的半环 WebView 与 Native](liquid-glass-dark/quick-paste-rings-top.png) |
| 主题管理 | ![内置主题、已导入主题及导出和移除操作](liquid-glass-dark/theme-manager.png) |
| 窄栏主题管理 | ![单列主题卡片与较长的导入主题名称](liquid-glass-dark/theme-manager-narrow.png) |
| 自定义背景 | ![更换和清除背景、文件名与透明度](liquid-glass-dark/background-settings.png) |
| 截图操作 | ![区域截图和全屏截图](liquid-glass-dark/capture-actions.png) |
| OCR 引擎状态 | ![OCR 可用状态与重试按钮](liquid-glass-dark/capture-engine.png) |
| 快速粘贴界面设置 | ![固定的 MyGo Native 界面](liquid-glass-dark/fixed-capture-renderer.png) |
| CLI 设置 | ![已安装 CLI、PATH 副本冲突与随包指南](liquid-glass-dark/cli-settings.png) |
| 标签选择器与搜索框 | ![窄屏标签选择、侧栏搜索与条目搜索](liquid-glass-dark/tag-search.png) |
| 搜索框标签建议 | ![标签建议、键盘选中态和主题色](liquid-glass-dark/tag-suggestions.png) |
| 标签建议空状态 | ![标签建议为空时的提示与重试](liquid-glass-dark/tag-suggestions-empty.png) |
| 设置栏长标题 | ![设置侧栏的长标题换行](liquid-glass-dark/settings-rail-long-label.png) |
| 字体选择 | ![下拉选项使用各自的字体](liquid-glass-dark/font-select.png) |
| 键盘打开字体长列表 | ![从键盘打开下拉列表后显示当前字体](liquid-glass-dark/font-select-keyboard.png) |
| 文本预览字号 | ![十八像素字号下的双行文本预览](liquid-glass-dark/preview-text.png) |
| 默认应用长名称 | ![默认应用菜单内的长名称换行](liquid-glass-dark/search-select-long-options.png) |
| 代码沿用文本程序 | ![代码选择器显示沿用的文本程序](liquid-glass-dark/search-select-app-inherited.png) |
| 同名程序 | ![默认应用菜单用路径区分同名程序](liquid-glass-dark/search-select-app-same-name.png) |
| 独立搜索历史 | ![独立搜索历史 WebView 与 Native](liquid-glass-dark/search-history.png) |
| 筛选项 | ![筛选项 WebView 与 Native](liquid-glass-dark/filters.png) |
| 匹配高亮 | ![匹配高亮 WebView 与 Native](liquid-glass-dark/highlight.png) |
| 下拉选择 | ![下拉选择 WebView 与 Native](liquid-glass-dark/select.png) |
| 设置导航 | ![设置导航 WebView 与 Native](liquid-glass-dark/settings-rail.png) |
| 设置页脚 | ![设置页脚 WebView 与 Native](liquid-glass-dark/settings-footer.png) |
| 设置折叠区 | ![设置折叠区 WebView 与 Native](liquid-glass-dark/disclosure.png) |
| 设置帮助 | ![设置帮助 WebView 与 Native](liquid-glass-dark/help.png) |
| 确认对话框 | ![确认对话框 WebView 与 Native](liquid-glass-dark/confirm.png) |
| 标签对话框 | ![标签对话框 WebView 与 Native](liquid-glass-dark/tag-dialog.png) |
| 删除标签内条目的确认框 | ![删除条目确认框 WebView 与 Native](liquid-glass-dark/tag-entry-delete.png) |
| 短提示 | ![短提示 WebView 与 Native](liquid-glass-dark/toast.png) |
| 进度提示 | ![进度提示 WebView 与 Native](liquid-glass-dark/progress.png) |
| 附件预览 | ![附件预览 WebView 与 Native](liquid-glass-dark/attachment-preview.png) |
| 紧凑附件卡片 | ![紧凑模式的附件缩略图和文件名](liquid-glass-dark/attachment-preview-compact.png) |
| 窄窗附件卡片 | ![窄窗下的附件列数和省略提示](liquid-glass-dark/attachment-preview-narrow.png) |
| 图片卡片 | ![不同原始尺寸的图片卡片](liquid-glass-dark/history-image.png) |
| 紧凑图片卡片 | ![紧凑模式的缩略图尺寸](liquid-glass-dark/history-image-compact.png) |
| 图片预览不可用 | ![图片不可用时的卡片状态](liquid-glass-dark/history-image-unavailable.png) |
| 固定预览工具栏 | ![固定预览工具栏 WebView 与 Native](liquid-glass-dark/preview-toolbar.png) |
| 悬浮预览工具栏 | ![悬浮预览工具栏 WebView 与 Native](liquid-glass-dark/preview-toolbar-hover.png) |
| 图片预览 | ![图片预览 WebView 与 Native](liquid-glass-dark/preview-image.png) |
| 预览窗口缩放手柄 | ![缩放手柄 WebView 与 Native](liquid-glass-dark/preview-resize-handles.png) |
| 滚轮感应区域 | ![滚轮感应区域 WebView 与 Native](liquid-glass-dark/wheel-hot-zone.png) |
| 设置开关 | ![设置开关 WebView 与 Native](liquid-glass-dark/settings-toggle.png) |
| 带说明的设置开关 | ![粘贴后置顶与 Win+V 开关](liquid-glass-dark/settings-toggle-help.png) |
| 窄栏设置开关与说明 | ![窄栏的文字与开关分行](liquid-glass-dark/settings-toggle-help-narrow.png) |
| 方向键预览从属设置 | ![方向键选择和预览开关](liquid-glass-dark/settings-keyboard-preview.png) |
| 设置滑块 | ![设置滑块 WebView 与 Native](liquid-glass-dark/settings-slider.png) |
| 快捷键绑定 | ![快捷键绑定 WebView 与 Native](liquid-glass-dark/hotkey-binding.png) |
| 快捷键冲突提示 | ![原位显示快捷键冲突](liquid-glass-dark/hotkey-binding-conflict.png) |
| 窄窗口长快捷键 | ![长快捷键的标签和键帽在窄窗口中换行](liquid-glass-dark/hotkey-binding-narrow.png) |
| 在说明中清除可选快捷键 | ![单快捷键的清除操作](liquid-glass-dark/hotkey-optional.png) |
| 回到顶部 | ![回到顶部 WebView 与 Native](liquid-glass-dark/scroll-to-top.png) |
| 表情与符号搜索框 | ![表情与符号搜索框 WebView 与 Native](liquid-glass-dark/character-search.png) |
| 表情标签页 | ![表情标签页 WebView 与 Native](liquid-glass-dark/emoji-tabs.png) |
| 表情网格与连续滚动 | ![表情网格 WebView 与 Native](liquid-glass-dark/emoji-grid.png) |
| 滚动时自动显示后续符号 | ![滚动到底部后的符号面板](liquid-glass-dark/character-panel-scroll.png) |
| 独立高级搜索栏 | ![独立高级搜索栏 WebView 与 Native](liquid-glass-dark/search-bar.png) |

</details>
