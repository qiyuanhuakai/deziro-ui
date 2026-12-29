import assert from "node:assert/strict";
import { execFileSync, spawnSync } from "node:child_process";
import { mkdirSync, mkdtempSync, readFileSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join, resolve } from "node:path";
import { setTimeout as delay } from "node:timers/promises";
import { fileURLToPath } from "node:url";
import { candidateManifest, freezeCandidate, loadCandidate, restorePublicationEvidence } from "./release-verification.mjs";
import { expectResponse, github, githubJson, githubPages, githubRepoPath, repository, sha256 } from "./release-github.mjs";
import { verifyReleaseIdentity } from "./verify-release-identity.mjs";

const root = fileURLToPath(new URL("..", import.meta.url));
const releasesPath = githubRepoPath + "/releases";
const receiptName = "publication.json";

function releaseStamp(files) {
  const manifest = files.find(file => file.name === candidateManifest);
  return "<!-- deziro-ui-candidate: sha256:" + manifest.sha256 + " -->";
}

function assertRelease(release, candidate, files) {
  assert.ok(Number.isSafeInteger(release?.id), "Missing release identity");
  assert.deepEqual([release.tag_name, release.prerelease],
    [candidate.version, candidate.version.includes("-")], "The release belongs to another version or channel");
  const stamps = release.body?.split(/\r?\n/).filter(line => line.startsWith("<!-- deziro-ui-candidate:"));
  assert.deepEqual(stamps, [releaseStamp(files)], "The release belongs to another frozen candidate");
  assert.equal(typeof release.draft, "boolean");
}

function expectedAssets(directory, candidate) {
  return [candidate.react.archive, candidateManifest].map(name => {
    const path = join(directory, name);
    const bytes = readFileSync(path);
    return { name, path, bytes: bytes.length, sha256: sha256(bytes) };
  });
}

async function readAssets(assets, files, download, allowMissing) {
  const wanted = new Map(files.map(file => [file.name, file]));
  const verified = new Map();
  for (const asset of assets) {
    const file = wanted.get(asset.name);
    assert.ok(file && !verified.has(asset.name), "Unexpected or duplicate release asset: " + asset.name);
    assert.equal(asset.state, "uploaded", "Release asset is not fully uploaded: " + asset.name);
    assert.ok(Number.isSafeInteger(asset.id), "Missing release asset ID: " + asset.name);
    assert.equal(asset.size, file.bytes, "Release asset size mismatch: " + asset.name);
    if (asset.digest) assert.equal(asset.digest, "sha256:" + file.sha256, "Release asset digest mismatch: " + asset.name);
    const bytes = await download(asset);
    assert.equal(bytes.length, file.bytes, "Downloaded release asset size mismatch: " + asset.name);
    assert.equal(sha256(bytes), file.sha256, "Downloaded release asset digest mismatch: " + asset.name);
    verified.set(asset.name, { id: asset.id, name: asset.name, bytes: file.bytes, sha256: file.sha256 });
  }
  if (!allowMissing) assert.equal(verified.size, wanted.size, "A required release asset is missing");
  return verified;
}

export async function publishCandidate(candidate, files, io) {
  let release = await io.find();
  let existing = new Map();
  if (release) {
    assertRelease(release, candidate, files);
    existing = await readAssets(await io.list(release.id), files, io.download, release.draft);
  }
  await io.ensureTags(release === undefined || release.draft);
  await io.verifyNative();
  if (release && !release.draft) {
    return { release: release.id, assets: [...existing.values()].sort(byName) };
  }

  if (!release) {
    release = await io.create();
    assertRelease(release, candidate, files);
    assert.equal(release.draft, true, "Release creation must produce a draft");
  }
  for (const file of files.filter(asset => !existing.has(asset.name))) {
    await io.upload(release.id, file);
  }
  const verified = await readAssets(await io.list(release.id), files, io.download, false);
  const published = await io.publish(release.id);
  assertRelease(published, candidate, files);
  assert.equal(published.id, release.id);
  assert.equal(published.draft, false);
  return { release: published.id, assets: [...verified.values()].sort(byName) };
}

const byName = (a, b) => a.name.localeCompare(b.name, "en");

export async function verifyPublicCandidate(candidate, files, publication, release, download) {
  assertRelease(release, candidate, files);
  assert.equal(release.id, publication.release, "Public release ID changed");
  assert.equal(release.draft, false, "Expected a public release");
  const verified = await readAssets(release.assets, files, download, false);
  const assets = [...verified.values()].sort(byName);
  assert.deepEqual(assets, publication.assets, "Public release asset IDs or bytes changed after draft verification");
  return assets;
}

function git(...args) {
  return execFileSync("git", args, { cwd: root, encoding: "utf8", timeout: 60000 });
}

function ensureTags(version, source, dir, allowCreation) {
  const current = verifyReleaseIdentity(version, source, dir, !allowCreation);
  const missing = current.tags.filter(tag => tag.state === "missing");
  if (missing.length) {
    git("-c", "credential.helper=", "-c", "credential.helper=!gh auth git-credential",
      "push", "--atomic", "origin", ...missing.map(tag => source + ":refs/tags/" + tag.name));
  }
  verifyReleaseIdentity(version, source, dir, true);
}

async function verifyRemoteNative(version) {
  const env = { ...process.env, GOWORK: "off", GOFLAGS: "", GOPROXY: "https://proxy.golang.org,direct",
    GOPRIVATE: "", GONOPROXY: "none", GONOSUMDB: "none", GOSUMDB: "sum.golang.org",
    GOMODCACHE: mkdtempSync(join(tmpdir(), "deziro-released-modules-")), GIT_TERMINAL_PROMPT: "0" };
  delete env.GH_TOKEN;
  delete env.GITHUB_TOKEN;
  const go = env.DEZIRO_GO ?? "go";
  const modules = ["ui-native", "ui-presets"].map(name => "github.com/" + repository + "/packages/" + name + "@" + version);
  for (const wait of [0, 8000, 20000, 40000]) {
    if (wait) await delay(wait);
    const downloaded = spawnSync(go, ["mod", "download", "-json", ...modules],
      { cwd: env.GOMODCACHE, env, encoding: "utf8", timeout: 90000 });
    if (downloaded.status === 0) {
      execFileSync(process.execPath, [join(root, "scripts/verify-native-consumers.mjs"), "--published", version],
        { cwd: root, env, stdio: "inherit", timeout: 300000 });
      return;
    }
    console.error(downloaded.stdout || downloaded.stderr || downloaded.error?.message || "Go download failed");
  }
  throw Error("The selected Go versions could not be downloaded after the tags were verified");
}

function publishingIO(version, source, dir, files) {
  const prerelease = version.includes("-");
  const create = {
    tag_name: version, target_commitish: source, name: "Deziro UI " + version,
    draft: true, prerelease, make_latest: "false",
    body: "Verified React archive and separately versioned Native and preset modules. See release-candidate.json for the exact source and verification run.\n\n" +
      (version === "v0.10.5" ? [
        "## Native 液态玻璃",
        "",
        "新增随指针位置变化的高光。修复透明画布在底板透明度为零时的残留底色和阴影。",
        "",
        "Native hosts can use desktop.GlassRim for pointer-responsive highlights. Transparent surfaces now fade to clear. The React API is unchanged.",
        "",
        "[Window composition](https://github.com/qiyuanhuakai/deziro-ui/blob/v0.10.5/docs/native-skins.md#window-composition)",
        "", "",
      ].join("\n") : "") +
      (version === "v0.10.4" ? [
        "## Native 液态玻璃透明度修复",
        "",
        "透明窗口可通过 desktop.Options.TransparentCanvas 保留系统背景模糊，避免顶部栏和卡片遮住桌面。半透明背景图片使用 Backdrop.TranslucentImage，完全不透明的图片继续使用 MyGo 折射。",
        "",
        "## Native Liquid Glass transparency",
        "",
        "Native hosts can preserve the compositor backdrop through glass controls. Set desktop.Options.TransparentCanvas for see-through windows and Backdrop.TranslucentImage for translucent artwork. The React API is unchanged.",
        "",
        "[Window composition](https://github.com/qiyuanhuakai/deziro-ui/blob/v0.10.4/docs/native-skins.md#window-composition)",
        "", "",
      ].join("\n") : "") +
      (version === "v0.10.3" ? [
        "## Native 液态玻璃",
        "",
        "工具栏、卡片、设置分组、菜单与对话框改用 MyGo Glass。自定义背景支持边缘折射与明暗适配。窗口背后的桌面由系统合成器处理，不读取屏幕。",
        "",
        "## Native Liquid Glass",
        "",
        "MyGo Glass now renders Native panes and refracts local artwork. Desktop backdrops remain compositor-owned. Upgrade both Go modules to v0.10.3 with MyGo v1.0.0-beta.17. The React API is unchanged.",
        "",
        "[Window composition](https://github.com/qiyuanhuakai/deziro-ui/blob/v0.10.3/docs/native-skins.md#window-composition)",
        "", "",
      ].join("\n") : "") +
      (version === "v0.10.2" ? [
        "## 跟随系统时保留中文输入",
        "",
        "- 修复 Native 在系统明暗切换时重建输入框的问题。正在输入的拼音、光标、选区和焦点会保留，输入法选字后文字插入原位置。",
        "- 输入框、卡片、按钮、开关、选择框和浮层会在原控件上更新配色。可搜索下拉框保留尚未确认的查询。",
        "- 八套 Native 预设增加双向切换回归。Windows 中文输入法实测在 a 与 b 之间输入 ni，切换明暗后选择「你」，两次都得到 a你b。",
        "",
        "## Native IME continuity",
        "",
        "System scopes now update paint in place. Switching between light and dark keeps preedit, caret position and focus, including in search fields and open dialogs. Host code that relied on a full rebuild should read Mode in a live binding.",
        "",
        "Use v0.10.2 for both Go modules with MyGo v1.0.0-beta.17. The React archive keeps the same public API.",
        "",
        "[Upgrade guide](https://github.com/qiyuanhuakai/deziro-ui/blob/v0.10.2/docs/migration-0.10.md) · [Input verification](https://github.com/qiyuanhuakai/deziro-ui/blob/v0.10.2/docs/native-live-verification.md#windows-x64-system-mode-preedit-in-v0102)",
        "",
        "",
      ].join("\n") : "") +
      (version === "v0.10.1" ? [
        "## 原生主题切换和输入焦点",
        "",
        "- 修复局部主题读取导致的额外重建。固定主题保留原有配色，跟随系统的主题按新模式构建。",
        "- 调整字号和高对比度时，表格行高与滑块外观可以同步更新，保留输入焦点、选中项和数值。",
        "- 继续使用 MyGo v1.0.0-beta.17。Windows 讲述人测试增加了实际焦点和阅读光标检查，按钮播报仍属实验性支持。",
        "",
        "## Native theme and focus fixes",
        "",
        "Scoped controls now distinguish construction-time recipes from live color bindings. Row sizing and slider contrast respond to accessibility changes without resetting focus, selection or values. Narrator button speech remains experimental.",
        "",
        "Use matching v0.10.1 versions of the Native and optional presets modules.",
        "",
        "```sh",
        "go run github.com/qiyuanhuakai/deziro-ui/packages/ui-presets/cmd/deziro-explorer@v0.10.1",
        "```",
        "",
        "[Upgrade guide](https://github.com/qiyuanhuakai/deziro-ui/blob/v0.10.1/docs/migration-0.10.md) · [Platform support](https://github.com/qiyuanhuakai/deziro-ui/blob/v0.10.1/docs/support.md)",
        "",
        "",
      ].join("\n") : "") +
      (version === "v0.10.0" ? [
        "## Native 组件浏览器与局部主题",
        "",
        "- 升级到 MyGo v1.0.0-beta.17。新窗口可以从 `dui.New` 和 `dui.Current()` 开始，子组件与浮层继承完整控件配方。",
        "- 新增多选、数字输入、可拖动分栏、数据表、树形表格、属性编辑、命令面板等控件。修复键盘切换下拉选项时高亮行不可见、按钮忙碌和无效状态缺失的问题。",
        "- Explorer 提供 30 个可操作示例、八套主题、代码复制和离线主题预览。Native 与 React 都能加载带命名空间的第三方组件配方。",
        "",
        "## Native Explorer and local themes",
        "",
        "MyGo v1.0.0-beta.17 powers the new `dui` API. Try live examples, copy Go snippets, inspect state and accessibility variants, and open offline themes. Select now scrolls the active row into view. Buttons expose busy and invalid state. The six-theme React package adds `useThemePart`.",
        "",
        "Upgrade both Go modules together when using the full catalog. Use `native.CompileSkin` or `native.PackageCompiler()` for Retro, Mica and Acrylic.",
        "",
        "```sh",
        "go run github.com/qiyuanhuakai/deziro-ui/packages/ui-presets/cmd/deziro-explorer@v0.10.0",
        "```",
        "",
        "[Quick start](https://github.com/qiyuanhuakai/deziro-ui/tree/v0.10.0#readme) · [Migration](https://github.com/qiyuanhuakai/deziro-ui/blob/v0.10.0/docs/migration-0.10.md) · [Control extensions](https://github.com/qiyuanhuakai/deziro-ui/blob/v0.10.0/docs/extensions.md) · [Platform scope](https://github.com/qiyuanhuakai/deziro-ui/blob/v0.10.0/docs/support.md)",
        "",
        "",
      ].join("\n") : "") +
      (version === "v0.9.1" ? [
        "## Native 分段选项",
        "",
        "修复同一行中较长的标签在有足够空间时被断开的问题。分段选项会同时测量普通与选中状态，等宽排列时为最长标签预留位置。窄窗仍允许换行。两个 Go 模块请一起升级至 v0.9.1。React 接口保持不变。",
        "",
        "## Native segmented choices",
        "",
        "Each segment now reserves space for the longest label in both states. Short labels no longer force adjacent text onto a second line when there is room. Narrow layouts still allow wrapping. Upgrade both Go modules to v0.9.1. React APIs are unchanged.",
        "",
        "[Native controls](https://github.com/qiyuanhuakai/deziro-ui/blob/v0.9.1/packages/ui-native/README.md) · [Offline themes](https://github.com/qiyuanhuakai/deziro-ui/blob/v0.9.1/docs/native-packages.md)",
        "",
        "",
      ].join("\n") : "") +
      (version === "v0.9.0" ? [
        "## Native 主题和离线资源包",
        "",
        "八套 MyGo 主题现在都有可导出的皮肤。自定义主题可以独立选择控件组、配色与材质，用轮廓、纹理、光影和动效组合卡片。使用 `native.CompileSkin` 读取完整预设，两个 Go 模块请同步升级至 v0.9.0。React 仍提供六套主题。",
        "",
        "新增 `.dezirotheme` 离线资源包。可用鸢尾笔记示例打开主题并生成明暗截图。只支持受限的本地图片、静态矢量和声明式绘制。",
        "",
        "## Native skins and offline packages",
        "",
        "All eight MyGo designs have portable skins. Combine typed controls with independent palettes, materials, paths, gradients, textures, shadows and motion. Use `native.CompileSkin` for the full catalog. Update both Go modules to v0.9.0. React retains six themes.",
        "",
        "The Iris notebook can open a `.dezirotheme` offline and render light and dark snapshots. The reader accepts bounded local artwork and declarative paint only.",
        "",
        "[Iris and offline packages](https://github.com/qiyuanhuakai/deziro-ui/blob/v0.9.0/docs/native-packages.md) · [Desktop controls](https://github.com/qiyuanhuakai/deziro-ui/blob/v0.9.0/docs/native-skins.md)",
        "",
        "",
      ].join("\n") : "") +
      (version === "v0.8.4" ? [
        "## 澄湾与窗口材质",
        "",
        "- 普通与紧凑卡片的四角和窗口共用 16 DIP 半径。选中边框四边等宽，紧凑卡片的置顶标记向内收。",
        "- MyGo Native 的 `blur` 材质为窗口内的背景图加入高斯预滤波和五点扩散。宿主提供窗后合成时，请按窗口配方裁切底层，由主题绘制高光和底色。",
        "- 内嵌澄湾的应用请同步更新配方和皮肤。两个 Go 模块均使用 v0.8.4。React 包同步发布，六套内置主题保持不变。",
        "",
        "## Cove and window materials",
        "",
        "- Cove windows and cards share a 16 DIP radius. Both card densities use an even selection outline, and the compact pin marker sits inside the curved edge.",
        "- Native `blur` skins apply a Gaussian prefilter and five-sample diffusion to in-window artwork. Clip the host underlay to the window recipe and let the skin supply the tint.",
        "- Refresh embedded Cove recipes and skins. Use v0.8.4 for both Go modules. The React archive keeps the same six built-in themes.",
        "",
        "[Window composition](https://github.com/qiyuanhuakai/deziro-ui/blob/v0.8.4/docs/native-skins.md#window-composition)",
        "", "",
      ].join("\n") : "") +
      (version === "v0.8.3" ? [
        "## 科幻主题重绘",
        "",
        "- 浅色采用冰蓝底和深青选中色，深色采用藏蓝底和亮青选中色。React 与 MyGo Native 共享配色、网格顶栏和切角卡片。",
        "- MyGo 新增 0/1 开关、控制台顶栏和带状态刻度的切角绘制层。普通与紧凑卡片都保留悬浮和选中反馈。",
        "- 主题 ID 仍为 `scifi`。使用内嵌副本的项目请同步更新配方。React 使用新版 `styles/core.css`，Go 使用同版本的 Native 和预设模块。",
        "",
        "## Sci-Fi redesign",
        "",
        "- React and MyGo Native share a cool light palette, a navy and cyan dark palette, a gridded header and chamfered cards.",
        "- Native skins can use the `binary` toggle, `console` toolbar and `chamfer` layer on cards and sections. The shipped Sci-Fi recipe selects these automatically.",
        "- Keep the `scifi` ID. Refresh embedded recipes, load the matching React core stylesheet and keep both Go modules on v0.8.3 when using presets.",
        "",
        "[Native guide](https://github.com/qiyuanhuakai/deziro-ui/blob/v0.8.3/docs/native-skins.md) · [React guide](https://github.com/qiyuanhuakai/deziro-ui/blob/v0.8.3/packages/ui-react/README.md)",
        "", "",
      ].join("\n") : "") +
      (version === "v0.8.2" ? [
        "## MyGo Native 修复",
        "",
        "- 修复动态窗口材质在调整透明度、切换背景或恢复已保存的设置时可能引发的崩溃。现有应用可以继续从 `MaterialFunc` 返回材质副本。",
        "- 修复透明窗口中状态徽标在浅色模式下显示黑底的问题。已有 `patterns.StatusBadge` 和 `patterns.StatusActions` 调用无需修改。新增 `Form.StatusBadge`，可单独使用表单的状态配色。",
        "",
        "## MyGo Native fixes",
        "",
        "- Backdrop copies are safe to return from `MaterialFunc` when changing opacity, switching artwork or restoring saved settings.",
        "- Standalone status badges and rows follow the light or dark control surface on transparent windows. The new `Form.StatusBadge` uses the same recipe roles as `Form.StatusActions`.",
        "",
        "Upgrade `ui-native` to v0.8.2. If you also use `ui-presets`, update it to the same version. The React archive is republished without visual changes.",
        "",
        "[Native guide](https://github.com/qiyuanhuakai/deziro-ui/blob/v0.8.2/docs/native-skins.md#window-composition)",
        "", "",
      ].join("\n") : "") +
      (version === "v0.8.1" ? [
        "## Native 主题与兼容性",
        "",
        "平白和液态玻璃在 `desktop.FromRecipe` 和 `desktop.FromSkin` 中自动应用桌面控件样式，修复分段按钮、滑条、面板、卡片和弹窗的显示差异。新增澄湾与折页，MyGo Native 现有八套主题，React 保留六套。",
        "",
        "应用可继续读取 v0.8.0 内嵌的原始配方。若构建时逐字节对比 JSON，请同时更新配方副本和许可声明。原创 Native 代码和五套原创配方可选 MITNC-1.0 或 GPL-3.0-only。旧版本及上游素材保留原授权。",
        "",
        "## Native themes and compatibility",
        "",
        "FlatWhite and Liquid Glass now apply their desktop controls automatically through `desktop.FromRecipe` and `desktop.FromSkin`. Cove and Folio bring the Native catalog to eight themes. React retains its six themes.",
        "",
        "Update both Go modules to v0.8.1. Existing v0.8.0 JSON still works. If your build compares bundled files byte for byte, sync the JSON and notices together. Original Native code and five original recipes now offer a choice of MITNC-1.0 or GPL-3.0-only. Earlier releases and third-party assets retain their existing licenses.",
        "",
        "[Native guide](https://github.com/qiyuanhuakai/deziro-ui/blob/v0.8.1/docs/native-skins.md) · [File licenses](https://github.com/qiyuanhuakai/deziro-ui/blob/v0.8.1/LICENSE.md)",
        "", "",
      ].join("\n") : "") +
      (version === "v0.8.0" ? [
        "## Native 外观扩展",
        "",
        "新增方形勾选框、双位开关、圆形和无底工具键、下划线搜索、标签栏与卡片变体。描边、圆角和阴影可按状态配置。窗口材质与预设尺寸可以分别选择，缺少系统模糊时有实色回退。",
        "",
        "Native applications can opt into scoped desktop skins with `desktop.CompileSkin` and `desktop.FromSkin`. Existing recipe, React and preset APIs are retained. The license boundaries introduced in v0.7.4 still apply.",
        "",
        "[Native skin guide](https://github.com/qiyuanhuakai/deziro-ui/blob/v0.8.0/docs/native-skins.md) · [License boundaries](https://github.com/qiyuanhuakai/deziro-ui/blob/v0.8.0/LICENSE.md)",
        "", "",
      ].join("\n") : "") +
      (version === "v0.7.4" ? [
        "## 三套原创主题的 MIT 授权范围",
        "",
        "自 v0.7.4 起，qiyuanhuakai 原创的 **平白（FlatWhite）、Liquid Glass 和 Sci-Fi** 的独立 JSON 配方采用 MIT 许可。主题 ID、明暗模式和外观保持不变。",
        "",
        "| 主题 | 作者配方（`design/theme-recipes/`） | 编译副本 |",
        "| --- | --- | --- |",
        "| 平白 FlatWhite | `flatwhite.json` | `macos.json` |",
        "| Liquid Glass | `liquid-glass.json` | `liquid-glass.json` |",
        "| Sci-Fi | `scifi.json` | `scifi.json` |",
        "",
        "MIT 授权涵盖上表的源文件和 `packages/ui-native/themes/`、`packages/ui-presets/recipes/`、React 包的 `src/recipes/` 与 `dist/recipes/` 中的对应副本。分发时请保留版权声明和 MIT 许可全文（Native 模块的 `LICENSE` 或混合配方目录中的 `LICENSE-MIT`）。",
        "",
        "Native 应用可直接调用 `themes.Read(\"macos\")`，无需引入 `ui-presets`。该入口支持上表三个主题。",
        "",
        "**继续适用 GPL 的部分**包括 Retro、Mica 和 Acrylic 配方（GPL-3.0-only）、React 组件、共用 CSS、兼容调色板和六套主题的详细桌面外观数据。两个混合发布包未整体改为 MIT。v0.7.3 及此前版本的授权保持不变。",
        "",
        "## MIT license scope",
        "",
        "The three original author JSON files above and their standalone compiled copies in Native, Go Presets and React are MIT licensed. Include the copyright and MIT permission notice when redistributing them. Native apps can use `ui-native/themes` without `ui-presets`. The other three recipes, React components, shared CSS, compatibility palettes and detailed desktop catalogs remain GPL. Earlier releases retain their original licenses.",
        "",
        `[File licenses](https://github.com/qiyuanhuakai/deziro-ui/blob/${source}/LICENSE.md) · [Native example](https://github.com/qiyuanhuakai/deziro-ui/blob/${source}/packages/ui-native/README.md#use-an-original-mit-theme)`,
        "", "",
      ].join("\n") : "") +
      (version === "v0.7.0" ? "Breaking changes in v0.7.0\n\nThe React root export, product pages, global CSS loader and Native uikit façade have been removed. Use scoped controls, patterns and recipes. Existing imported theme data remains supported. [Migration guide](https://github.com/qiyuanhuakai/deziro-ui/blob/v0.7.0/docs/migration-0.7.md)\n\n" : "") +
      (version === "v0.7.3" ? "Native desktop cards, dialogs and primary buttons now follow component recipes. The default React ComboBox follows the local theme and density. Desktop styling remains available by explicit opt-in.\n\n[Component contracts](https://github.com/qiyuanhuakai/deziro-ui/blob/v0.7.3/docs/components.md) · [Theme authoring](https://github.com/qiyuanhuakai/deziro-ui/blob/v0.7.3/docs/authoring.md) · [Reading list starters](https://github.com/qiyuanhuakai/deziro-ui/tree/v0.7.3/examples)\n\n" : "") +
      (version === "v0.7.2" ? "Readable status badge pairs for all built-in themes and typed Native desktop patterns for portable recipes. The opt-in legacy desktop stylesheet remains supported.\n\n" : "") +
      (version === "v0.7.1" ? "Improved dark shortcut contrast in Mica and Acrylic, restored disabled command opacity and aligned metadata spacing in Native forms. [Upgrade from 0.6](https://github.com/qiyuanhuakai/deziro-ui/blob/v0.7.1/docs/migration-0.7.md)\n\n" : "") +
      releaseStamp(files),
  };
  return {
    async find() {
      const releases = (await githubPages(releasesPath)).filter(release => release.tag_name === version);
      assert.ok(releases.length <= 1, "Multiple Releases exist for " + version);
      return releases[0];
    },
    list: id => githubPages(releasesPath + "/" + id + "/assets"),
    async download(asset) {
      const response = await expectResponse(await github(releasesPath + "/assets/" + asset.id,
        { accept: "application/octet-stream", followDownload: true }), "Read release asset " + asset.id);
      return Buffer.from(await response.arrayBuffer());
    },
    ensureTags: allowCreation => ensureTags(version, source, dir, allowCreation),
    verifyNative: () => verifyRemoteNative(version),
    create: () => githubJson(releasesPath, { method: "POST", body: JSON.stringify(create) }),
    upload: (id, file) => githubJson(releasesPath + "/" + id + "/assets?name=" + encodeURIComponent(file.name),
      { method: "POST", hostname: "https://uploads.github.com", body: readFileSync(file.path),
        contentType: "application/octet-stream" }),
    publish: id => githubJson(releasesPath + "/" + id, {
      method: "PATCH", body: JSON.stringify({ draft: false, make_latest: prerelease ? "false" : "legacy" }),
    }),
  };
}

async function fetchPublic(url, readRestrictedMetadata) {
  for (const wait of [0, 3000, 8000, 15000]) {
    if (wait) await delay(wait);
    const response = await fetch(url, { signal: AbortSignal.timeout(30000) });
    if (response.ok) return response;
    await response.body?.cancel();
    if ([403, 429].includes(response.status) && readRestrictedMetadata) {
      return readRestrictedMetadata();
    }
    if (![404, 429, 500, 502, 503, 504].includes(response.status)) {
      throw Error("Public download returned HTTP " + response.status + " from " + url);
    }
  }
  throw Error("Public download could not be read after bounded retries: " + url);
}

export async function readPublicRelease(candidate, files, publication) {
  const { version } = candidate;
  const metadataPath = releasesPath + "/tags/" + encodeURIComponent(version);
  let metadataAccess = "anonymous";
  const readRestrictedMetadata = process.env.GH_TOKEN ? async () => {
    metadataAccess = "authenticated";
    return expectResponse(await github(metadataPath), "Read release metadata " + version);
  } : undefined;
  const response = await fetchPublic("https://api.github.com" + metadataPath, readRestrictedMetadata);
  const release = await response.json();
  let archive;
  const assets = await verifyPublicCandidate(candidate, files, publication, release, async asset => {
    const url = "https://github.com/" + repository + "/releases/download/" + version + "/" + asset.name;
    assert.equal(asset.browser_download_url, url);
    const file = await fetchPublic(url);
    const bytes = Buffer.from(await file.arrayBuffer());
    if (asset.name === candidate.react.archive) archive = bytes;
    return bytes;
  });
  return { release: release.id, assets, archive, metadataAccess };
}

async function publicVerification(candidate, files, publication, location, checkoutRoot = root) {
  const { release, assets, archive, metadataAccess } = await readPublicRelease(candidate, files, publication);
  const dir = join(location, "public");
  mkdirSync(dir, { recursive: true });
  const path = join(dir, candidate.react.archive);
  writeFileSync(path, archive);
  const env = { ...process.env };
  delete env.GH_TOKEN;
  delete env.GITHUB_TOKEN;
  execFileSync(process.execPath, [join(checkoutRoot, "scripts/verify-react-consumer.mjs"), "--archive", path],
    { cwd: checkoutRoot, env, stdio: "inherit", timeout: 300000 });
  return { version: candidate.version, source: candidate.source, release, assets, metadataAccess, reactConsumer: "passed" };
}

if (process.argv[1] && resolve(process.argv[1]) === fileURLToPath(import.meta.url)) {
  const [mode, version, source, destination, branch, run, attempt, candidateRoot, ...extra] = process.argv.slice(2);
  assert.ok(["freeze", "publish", "verify-public", "recover-public"].includes(mode) && version && source && destination && !extra.length,
    "Usage: node scripts/release-library.mjs <freeze|publish|verify-public|recover-public> <version> <source> <dir> [<branch> <run> <attempt> [<candidate checkout>]]");
  assert.equal(process.env.GITHUB_REPOSITORY, repository, "Library release must run in its source repository");
  const location = resolve(destination);
  if (mode === "freeze") {
    assert.ok(branch && run && attempt && !candidateRoot, "Expected branch, Verify run ID and attempt");
    const frozen = await freezeCandidate(version, source, location, branch, run, attempt);
    console.log("Frozen React package " + frozen.react.archive + " sha256:" + frozen.react.sha256);
  } else {
    let origin;
    let checkoutRoot;
    if (mode === "recover-public") {
      assert.ok(branch && run && attempt && candidateRoot, "Expected branch, publication run ID, attempt and candidate checkout");
      checkoutRoot = resolve(candidateRoot);
      origin = await restorePublicationEvidence(version, location, branch, run, attempt);
    } else {
      assert.ok(!branch && !run && !attempt && !candidateRoot, "Use the selected candidate receipt");
    }
    const { dir, candidate } = loadCandidate(version, source, location, {
      requireTags: mode !== "publish", checkoutRoot,
    });
    const files = expectedAssets(dir, candidate);
    const receipt = join(location, receiptName);
    if (mode === "publish") {
      const record = await publishCandidate(candidate, files, publishingIO(version, source, dir, files));
      writeFileSync(receipt, JSON.stringify({ version, source, ...record }, null, 2) + "\n");
    } else {
      const record = JSON.parse(readFileSync(receipt, "utf8"));
      assert.deepEqual([record.version, record.source], [version, source], "Wrong publication receipt");
      const result = await publicVerification(candidate, files, record, location, checkoutRoot);
      if (origin) result.publicationEvidence = origin;
      writeFileSync(join(location, "public-verification.json"), JSON.stringify(result, null, 2) + "\n");
    }
  }
}
