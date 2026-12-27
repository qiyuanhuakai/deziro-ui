import assert from "node:assert/strict";
import { execFileSync } from "node:child_process";
import { createHash } from "node:crypto";
import { constants, existsSync, copyFileSync, cpSync, mkdirSync, mkdtempSync, readFileSync, readdirSync, realpathSync, writeFileSync } from "node:fs";
import { createRequire } from "node:module";
import { tmpdir } from "node:os";
import { basename, isAbsolute, join, relative, resolve } from "node:path";
import { fileURLToPath } from "node:url";
import { chromium } from "playwright";
import { build, preview } from "vite";
import { stageReactStarter, verifyReadingList } from "./verify-starters.mjs";
import { stageReactGuide } from "./guide-examples.mjs";
import { verifyFixtureIntegrity } from "./verify-release-identity.mjs";
import { verifyReactScopes } from "./verify-react-scopes.mjs";
import { writeCompiledThemes } from "./fixtures/theme-author/write-compiled.mjs";
import { verifyReactRecipe, verifyScopedContrast } from "./verify-react-recipe.mjs";

const root = fileURLToPath(new URL("..", import.meta.url));
const pnpm = process.env.npm_execpath;
if (!pnpm) throw Error("Run through pnpm run verify:consumers");
function packageCommand(cwd, ...args) {
  const node = /\.[cm]?js$/i.test(pnpm);
  execFileSync(node ? process.execPath : pnpm, node ? [pnpm, ...args] : args, { cwd, stdio: "inherit" });
}
const { packageManager, devDependencies: tools } = JSON.parse(readFileSync(join(root, "package.json"), "utf8"));
const [mode, value, ...extra] = process.argv.slice(2);
if (mode && (!["--retain", "--archive"].includes(mode) || !value || extra.length)) {
  throw Error("Usage: pnpm run verify:react-consumer [--retain DIRECTORY | --archive TGZ]");
}
const git = (...args) => execFileSync("git", args, { cwd: root, encoding: "utf8" }).trim();
const source = git("rev-parse", "HEAD");
if (mode === "--retain") {
  assert.equal(git("status", "--porcelain", "--untracked-files=no"), "",
    "Retaining a verified archive requires committed candidate files");
}
const expected = JSON.parse(readFileSync(join(root, "packages/ui-react/package.json"), "utf8"));
const output = mkdtempSync(join(tmpdir(), "deziro-react-consumer-"));
const consumer = join(output, "app");
mkdirSync(consumer);
cpSync(new URL("fixtures/react-controls/", import.meta.url), consumer, { recursive: true });
writeCompiledThemes(consumer);
stageReactStarter(consumer);
if (mode === "--archive") {
  assert.ok(basename(value).endsWith(".tgz"), "Expected a React .tgz archive");
  copyFileSync(resolve(value), join(output, "consumer.tgz"), constants.COPYFILE_EXCL);
} else {
  packageCommand(root, "-C", "packages/ui-react", "build");
  packageCommand(root, "-C", "packages/ui-react", "pack", "--pack-destination", output);
}
const archives = readdirSync(output).filter(path => path.endsWith(".tgz"));
assert.equal(archives.length, 1);
const [archive] = archives;
const archivePath = join(output, archive);
const archiveBytes = readFileSync(archivePath);
if (mode === "--archive") verifyFixtureIntegrity(archiveBytes);
const sha256 = bytes => createHash("sha256").update(bytes).digest("hex");
writeFileSync(join(consumer, "package.json"), JSON.stringify({
  name: "deziro-project-consumer", private: true, type: "module", packageManager,
  dependencies: {
    "@deziro/ui-react": "file:../" + archive, "react": tools.react, "react-dom": tools["react-dom"],
  },
  devDependencies: { "@types/react": tools["@types/react"], "@types/react-dom": tools["@types/react-dom"] },
}, null, 2));
packageCommand(consumer, "install", "--ignore-scripts");
const installedPath = realpathSync(join(consumer, "node_modules/@deziro/ui-react"));
const installedRelative = relative(realpathSync(consumer), installedPath);
assert.ok(installedRelative && !isAbsolute(installedRelative) && !installedRelative.startsWith(".."),
  "The consumer resolved the package outside its isolated install");
const installed = JSON.parse(readFileSync(join(installedPath, "package.json"), "utf8"));
assert.deepEqual(
  [installed.name, installed.version, installed.license, installed.exports],
  [expected.name, expected.version, expected.license, expected.exports],
  "The installed package does not match the candidate's public package metadata",
);
for (const entry of [".", "./components/*", "./styles/*", "./styles/base.css", "./native-appearance"]) {
  assert.ok(!Object.hasOwn(installed.exports, entry), "Retired export in the archive " + entry);
}
for (const path of ["showcase", "dist/index.js", "dist/themes.js", "dist/components", "dist/native-appearance.js",
  "src/index.ts", "src/components", "src/base.css", "dist/base.css", "dist/styles/themes", "dist/styles/theme-core",
  "dist/styles/tokens", "dist/styles/base.css", "dist/styles/components/clipboard-search.css"]) {
  assert.ok(!existsSync(join(installedPath, path)), "Retired page dependency in the archive " + path);
}
for (const name of ["LICENSE", "NOTICE"]) {
  assert.ok(readFileSync(join(installedPath, name)).length > 0, `The package is missing ${name}`);
}
for (const dir of ["src/recipes", "dist/recipes"]) {
  const ids = ["macos", "liquid-glass", "scifi", "retro", "mica", "acrylic"];
  assert.deepEqual(readdirSync(join(installedPath, dir)).sort(), ["LICENSE-ORIGINALS", ...ids.map(id => id + ".json")].sort(),
    "Unexpected React recipe or stale notice in " + dir);
  assert.equal(readFileSync(join(installedPath, dir, "LICENSE-ORIGINALS"), "utf8"),
    readFileSync(join(root, "packages/ui-native/LICENSE"), "utf8"));
  for (const id of ids) {
    const file = id + ".json";
    assert.deepEqual(readFileSync(join(installedPath, dir, file)),
      readFileSync(join(root, "packages/ui-presets/recipes", file)), `Packaged recipe mismatch: ${dir}/${file}`);
  }
}
const guideFiles = stageReactGuide(consumer, installedPath);
execFileSync(process.execPath, [join(root, "node_modules/typescript/bin/tsc"), "--noEmit", "--jsx", "react-jsx",
  "--target", "es2022", "--module", "esnext", "--moduleResolution", "bundler", "--resolveJsonModule",
  "--strict", "--skipLibCheck", "main.tsx", "scope.tsx", "starter/src/main.tsx", ...guideFiles,
], { cwd: consumer, stdio: "inherit" });

console.log(`Type-checked ${guideFiles.length} README examples with the installed package`);
const config = {
  root: realpathSync(consumer),
  configFile: false,
  esbuild: { jsx: "automatic" },
  resolve: { dedupe: ["react", "react-dom"] },
};

async function verifyWorkspaceDialogs(page) {
  const scope = page.getByRole("region", { name: "Workspace dialogs" });
  const launch = name => scope.getByRole("button", { name, exact: true });
  const focusIsOn = element => element.evaluate(node => node === node.ownerDocument.activeElement);
  const backup = page.getByRole("dialog", { name: "Export workspace" });
  const backupTrigger = launch("Open backup");
  await backupTrigger.click();
  await backup.waitFor();
  assert.equal(await focusIsOn(backup.getByRole("heading")), true);
  await backupTrigger.evaluate(element => element.focus());
  assert.equal(await focusIsOn(backup.getByRole("heading")), true);
  await backup.getByRole("button", { name: "Start export" }).click();
  assert.equal(await backup.getAttribute("aria-busy"), "true");
  assert.equal(await backup.getByRole("button", { name: "Cancel export" }).isDisabled(), true);
  await page.keyboard.press("Escape");
  await page.mouse.click(3, 3);
  assert.equal(await backup.isVisible(), true);
  await backup.getByRole("button", { name: "Finish export" }).click();
  await page.mouse.click(3, 3);
  await backup.waitFor({ state: "hidden" });
  assert.equal(await focusIsOn(backupTrigger), true);

  const tagTrigger = launch("Open tag editor");
  await tagTrigger.click();
  const tags = page.getByRole("dialog", { name: "Edit tag" });
  const field = tags.getByRole("textbox", { name: "Tag name" });
  await field.waitFor();
  assert.equal(await focusIsOn(field), true);
  await field.press("End");
  await field.press("!");
  assert.equal(await field.inputValue(), "Original!");
  await page.keyboard.press("Escape");
  await tags.waitFor({ state: "hidden" });
  assert.equal(await focusIsOn(tagTrigger), true);

  const confirmTrigger = launch("Open confirmation");
  await confirmTrigger.click();
  const confirm = page.getByRole("dialog", { name: "Clear workspace" });
  const cancel = confirm.getByRole("button", { name: "Cancel clear" });
  await confirm.waitFor();
  assert.equal(await focusIsOn(cancel), true);
  const description = await confirm.getAttribute("aria-describedby");
  assert.ok(description);
  assert.equal(await page.locator("[id=" + JSON.stringify(description) + "]").textContent(), "Remove all drafts?");
  await page.keyboard.press("Escape");
  assert.equal(await focusIsOn(confirmTrigger), true);
  await confirmTrigger.click();
  await page.mouse.click(3, 3);
  await confirm.waitFor({ state: "hidden" });
  assert.equal(await focusIsOn(confirmTrigger), true);
  const count = scope.getByRole("status", { name: "Confirmations" });
  assert.equal(await count.textContent(), "0");
  await confirmTrigger.click();
  await confirm.getByRole("button", { name: "Clear", exact: true }).click();
  await confirm.waitFor({ state: "hidden" });
  assert.equal(await count.textContent(), "1");
}

async function verifyRevisionDialog(page) {
  const launch = page.getByRole("button", { name: "Add revision" });
  await launch.click();
  const dialog = page.getByRole("dialog", { name: "Name the revision" });
  const input = dialog.getByRole("textbox", { name: "Revision name" });
  const save = dialog.getByRole("button", { name: "Save revision" });
  await input.waitFor();
  assert.equal(await input.evaluate(node => node === node.ownerDocument.activeElement), true);
  assert.equal(await save.isDisabled(), true);
  await dialog.getByRole("button", { name: "Use draft name" }).click();
  assert.equal(await input.inputValue(), "Orchard draft");
  assert.equal(await save.isEnabled(), true);
  await input.fill("Orchard proof");
  const reviewLimits = dialog.getByRole("button", { name: "Review revision limits" });
  await reviewLimits.click();
  const limits = page.getByRole("dialog", { name: "Revision limits" });
  const closeLimits = limits.getByRole("button", { name: "Close revision limits" });
  await closeLimits.waitFor();
  assert.equal(await closeLimits.evaluate(node => node === node.ownerDocument.activeElement), true);
  await page.keyboard.press("Escape");
  await limits.waitFor({ state: "detached" });
  assert.equal(await dialog.isVisible(), true, "Escape must dismiss only the child dialog");
  assert.equal(await reviewLimits.evaluate(node => node === node.ownerDocument.activeElement), true);
  assert.equal(await input.inputValue(), "Orchard proof");
  await input.press("Enter");
  await dialog.getByRole("button", { name: "Finish saving revision" }).waitFor();
  assert.equal(await dialog.getAttribute("aria-busy"), "true");
  assert.equal(await save.isDisabled(), true);
  assert.equal(await dialog.getByRole("button", { name: "Discard revision" }).isDisabled(), true);
  await page.keyboard.press("Escape");
  assert.equal(await dialog.isVisible(), true);
  await dialog.getByRole("button", { name: "Finish saving revision" }).click();
  await dialog.waitFor({ state: "hidden" });
  assert.equal(await launch.evaluate(node => node === node.ownerDocument.activeElement), true);
  assert.equal(await page.getByRole("status", { name: "Saved revision" }).textContent(), "Orchard proof");
}

async function verifyInlineConfirmation(page) {
  const filters = page.getByRole("region", { name: "Saved filters" });
  const opener = filters.getByRole("button", { name: "Delete filter" });
  const group = filters.getByRole("group", { name: "Remove filter" });
  await opener.press("Enter");
  const cancel = group.getByRole("button", { name: "Keep filter" });
  await cancel.waitFor();
  assert.equal(await cancel.evaluate(node => node === node.ownerDocument.activeElement), true);
  assert.equal(await group.evaluate(node => node.ownerDocument.getElementById(node.getAttribute("aria-describedby")).textContent),
    "The documents are kept.");
  assert.equal(await filters.getByRole("button", { name: "Add a filter" }).isEnabled(), true);
  await cancel.press("Escape");
  await group.waitFor({ state: "detached" });
  assert.equal(await opener.evaluate(node => node === node.ownerDocument.activeElement), true);
  await opener.press("Enter");
  await group.getByRole("button", { name: "Delete filter" }).click();
  await filters.getByText("Filter removed").waitFor();
}

async function verifySettingsCards(page) {
  const settings = page.getByRole("region", { name: "Document settings" });
  const sharing = settings.getByRole("button", { name: "Sharing and review preferences" });
  const indexing = settings.getByRole("button", { name: "文件索引与搜索选项" });
  const panelId = await sharing.getAttribute("aria-controls");
  const panel = settings.locator("[id=" + JSON.stringify(panelId) + "]");
  assert.ok(panelId && panelId !== await indexing.getAttribute("aria-controls"));
  assert.equal(await sharing.getAttribute("aria-expanded"), "false");
  assert.equal(await panel.evaluate(element => element.hidden && element.inert), true);
  assert.equal(await settings.getByRole("heading", { name: "Workspace limits" }).count(), 1);
  assert.equal(await settings.getByRole("button", { name: "Workspace limits" }).count(), 0);
  await settings.getByRole("button", { name: "Collapse sharing" }).focus();
  await page.keyboard.press("Tab");
  assert.equal(await sharing.evaluate(element => document.activeElement === element), true);
  assert.equal(await sharing.evaluate(element => getComputedStyle(element).outlineStyle), "solid");
  assert.equal(await sharing.evaluate(element => [...element.children].every(child =>
    child.getBoundingClientRect().right <= element.getBoundingClientRect().right + 1)), true);
  await page.keyboard.press("Space");
  assert.equal(await sharing.getAttribute("aria-expanded"), "true");
  assert.equal(await settings.getByRole("group", { name: "Sharing and review preferences" }).getAttribute("id"), panelId);
  await page.keyboard.press("Tab");
  const reviewer = panel.getByRole("textbox", { name: "Project reviewer" });
  assert.equal(await reviewer.evaluate(element => document.activeElement === element), true);
  await settings.getByRole("button", { name: "Collapse sharing" }).evaluate(element => element.click());
  assert.equal(await sharing.getAttribute("aria-expanded"), "false");
  assert.equal(await sharing.evaluate(element => document.activeElement === element), true);
  assert.equal(await reviewer.count(), 0);
  await page.keyboard.press("Tab");
  assert.equal(await indexing.evaluate(element => document.activeElement === element), true);
  await page.keyboard.press("Enter");
  assert.equal(await indexing.getAttribute("aria-expanded"), "true");
  await page.keyboard.press("Enter");
  assert.equal(await indexing.getAttribute("aria-expanded"), "false");
  console.log("Verified packed settings cards at 200% zoom with keyboard, focus restoration and a fixed heading");
}

await build({ ...config, build: { minify: false, rollupOptions: { input: [join(config.root, "index.html"), join(config.root, "scope.html"), join(config.root, "starter/index.html")] } } });
const server = await preview({ ...config, preview: { host: "127.0.0.1", port: 0 } });
let browser;
try {
  browser = await chromium.launch({ channel: process.env.PLAYWRIGHT_CHROMIUM_CHANNEL });
  const page = await browser.newPage();
  const errors = [];
  page.on("pageerror", error => errors.push(error.message));
  const loaded = await page.goto(server.resolvedUrls.local[0]);
  assert.ok(loaded?.ok(), "The independent App did not load");
  const field = page.getByRole("textbox", { name: "Project name" });
  try {
    await field.waitFor({ timeout: 10000 });
  } catch (error) {
    if (errors.length) console.error(errors.join("\n"));
    throw error;
  }
  const description = await field.getAttribute("aria-describedby");
  assert.ok(description);
  assert.equal(await page.locator("[id=" + JSON.stringify(description) + "]").textContent(), "Shown in the project list.");
  await field.fill("Orchard map");
  await page.getByRole("button", { name: "Reset name" }).click();
  assert.equal(await field.inputValue(), "Orchard");
  const saved = page.getByRole("status", { name: "Saved project" });
  assert.equal(await saved.textContent(), "");
  await field.fill("Orchard map");
  await page.getByRole("button", { name: "Save project" }).click();
  assert.equal(await saved.textContent(), "Orchard map");
  assert.ok(await page.getByRole("button", { name: "Uploading project" }).isDisabled());
  assert.equal(await page.getByRole("textbox", { name: "Workspace alias" }).inputValue(), "Orchard team");
  assert.equal(await page.locator("body").evaluate(body => getComputedStyle(body).margin), "8px");
  const header = page.getByRole("banner", { name: "Workspace" });
  assert.equal(await header.getByText("Orchard", { exact: true }).textContent(), "Orchard");
  const row = header.locator('[data-workspace-header="toolbar"]');
  assert.equal(await row.evaluate(element => getComputedStyle(element).display), "flex");
  const back = row.getByRole("button", { name: "Back to projects" });
  const archive = row.getByRole("button", { name: "Archive project" });
  await back.focus();
  await page.keyboard.press("Tab");
  assert.equal(await archive.evaluate(element => element === element.ownerDocument.activeElement), true);
  await page.keyboard.press("Space");
  assert.equal(await archive.getAttribute("aria-pressed"), "true");
  const projectState = header.getByRole("status", { name: "Project state" });
  assert.equal(await projectState.textContent(), "Archived");
  await back.press("Enter");
  assert.equal(await projectState.textContent(), "Active");
  const blueprint = page.getByRole("toolbar", { name: "Blueprint" });
  const grid = blueprint.getByRole("button", { name: "Show grid" });
  await grid.press("Space");
  assert.equal(await grid.getAttribute("aria-pressed"), "true");
  const ink = blueprint.getByRole("slider", { name: "Ink density" });
  await ink.press("Home");
  assert.equal(await ink.getAttribute("aria-valuetext"), "0%");
  const magnification = blueprint.getByRole("group", { name: "Magnification" });
  const value = magnification.getByRole("status");
  await magnification.getByRole("button", { name: "Enlarge" }).press("Enter");
  assert.equal(await value.textContent(), "75%");
  const fitDrawing = magnification.getByRole("button", { name: "Fit drawing" });
  await fitDrawing.press("Space");
  assert.equal(await fitDrawing.getAttribute("aria-pressed"), "true");
  await magnification.getByRole("button", { name: "Actual drawing size" }).click();
  assert.equal(await value.textContent(), "100%");
  await page.setViewportSize({ width: 390, height: 840 });
  assert.equal(await blueprint.evaluate(element => getComputedStyle(element).display), "grid");
  await page.setViewportSize({ width: 1280, height: 720 });
  const drawings = page.getByRole("region", { name: "Drawing selection" });
  const archiveDrawings = drawings.getByRole("button", { name: "Archive drawings" });
  assert.equal(await archiveDrawings.isDisabled(), true);
  const previewAction = drawings.getByText("Open map", { exact: true });
  assert.equal(await previewAction.evaluate(button => {
    button.focus();
    return button === document.activeElement;
  }), false);
  const map = drawings.getByRole("checkbox", { name: "Select map" });
  await map.press("Space");
  assert.equal(await map.isChecked(), true);
  await map.press("Enter");
  assert.equal(await map.isChecked(), false);
  await drawings.locator('[aria-label="Map drawing"]').press("Enter");
  assert.equal(await map.isChecked(), true);
  await drawings.locator('[aria-label="Locked drawing"]').press("Enter");
  assert.equal(await drawings.getByRole("status", { name: "Open state" }).textContent(), "Closed");
  assert.equal(await drawings.getByRole("checkbox", { name: "Select locked drawing" }).isDisabled(), true);
  await archiveDrawings.press("Enter");
  assert.equal(await drawings.getByRole("status", { name: "Archive state" }).textContent(), "Archived");
  const blueprintLibrary = page.getByRole("region", { name: "Blueprint library" });
  const planFiles = blueprintLibrary.getByRole("group", { name: "Site plan files" });
  const survey = planFiles.getByRole("img", { name: "Survey.png" });
  await survey.waitFor();
  await page.waitForFunction(() => document.querySelector('img[alt="Survey.png"]')?.naturalWidth === 1);
  assert.equal(await planFiles.getByText("Site plan.pdf").isVisible(), true);
  console.log("Verified a blueprint gallery renders caller-supplied images and filenames from the packed package");
  const annotation = blueprintLibrary.getByRole("group", { name: "Drawing annotations" });
  const diameter = annotation.getByRole("button", { name: "∅" });
  await diameter.scrollIntoViewIfNeeded();
  assert.equal(await diameter.getAttribute("aria-description"), "Diameter");
  await diameter.press("Enter");
  assert.equal(await blueprintLibrary.getByRole("status", { name: "Annotation symbol" }).textContent(), "∅");
  const additional = annotation.getByRole("button", { name: "↯" });
  await additional.waitFor();
  assert.equal(await additional.getAttribute("aria-description"), "Electrical symbol · U+21AF");
  assert.equal(await additional.locator('[aria-hidden="true"]').textContent(), "U+21AFElectrical symbol");
  await additional.click();
  assert.equal(await blueprintLibrary.getByRole("status", { name: "Annotation symbol" }).textContent(), "↯");
  const surveyViewer = page.getByRole("region", { name: "Survey image" });
  const surveyPicture = surveyViewer.getByRole("img", { name: "Site survey drawing" });
  await surveyViewer.getByRole("status", { name: "Drawing load state" }).getByText("loaded", { exact: true }).waitFor();
  const surveyViewport = surveyViewer.locator(".deziro-image-viewer");
  await surveyViewport.press("=");
  assert.equal(await surveyPicture.getAttribute("width"), "384");
  await surveyViewport.press("-");
  assert.equal(await surveyPicture.getAttribute("width"), "320");
  await surveyViewer.getByRole("button", { name: "Show unavailable image" }).click();
  await surveyViewer.getByRole("status", { name: "Drawing load state" }).getByText("error", { exact: true }).waitFor();
  const surveyVideo = page.getByRole("region", { name: "Survey camera" });
  const playVideo = surveyVideo.getByRole("button", { name: "Play survey video" });
  await playVideo.press("Enter");
  const video = surveyVideo.locator("video");
  const videoElement = await video.elementHandle();
  await page.waitForFunction(element => element.readyState >= 1 && element.duration > 0, videoElement);
  assert.equal(await video.evaluate(element => element.paused), true);
  await playVideo.press("Enter");
  await surveyVideo.getByRole("button", { name: "Pause survey video" }).waitFor();
  await surveyVideo.getByRole("button", { name: "Unload survey video" }).click();
  await video.waitFor({ state: "detached" });
  assert.equal(await videoElement.getAttribute("src"), null);
  assert.equal(await videoElement.evaluate(element => element.paused), true);
  const notifications = page.getByRole("region", { name: "Drawing notifications" });
  const paper = notifications.getByRole("group", { name: "Drawing paper size" });
  assert.equal(await paper.getByRole("button", { name: "A4" }).getAttribute("aria-pressed"), "true");
  await paper.getByRole("button", { name: "A3" }).press("Space");
  assert.equal(await paper.getByRole("button", { name: "A3" }).getAttribute("aria-pressed"), "true");
  assert.equal(await paper.getByRole("button", { name: "A4" }).getAttribute("aria-pressed"), "false");
  assert.ok(await paper.getByRole("button", { name: "Poster" }).isDisabled());
  const startExport = notifications.getByRole("button", { name: "Start drawing export" });
  const exportStatus = notifications.getByRole("status");
  assert.equal(await exportStatus.textContent(), "Ready to export drawings");
  await startExport.press("Enter");
  assert.equal(await exportStatus.textContent(), "Drawing export queued");
  const progress = notifications.getByRole("progressbar", { name: "Exporting drawings" });
  assert.equal(await progress.getAttribute("aria-valuenow"), "38");
  assert.equal(await notifications.locator('[aria-live="polite"]').textContent(), "Drawing export scheduled");
  assert.equal(await notifications.getByRole("alert").textContent(), "Could not publish drawing");
  assert.equal(await startExport.evaluate(element => element === document.activeElement), true);
  await notifications.getByRole("button", { name: "Dismiss drawing error" }).press("Enter");
  assert.equal(await notifications.getByRole("alert").count(), 0);
  assert.equal(await progress.count(), 1);
  const chooseDrawing = blueprintLibrary.getByRole("button", { name: "Choose drawing" });
  await chooseDrawing.click();
  const query = page.getByRole("combobox", { name: "Search drawings" });
  await query.waitFor();
  assert.equal(await query.evaluate(element => element === document.activeElement), true);
  const drawingsList = page.getByRole("listbox", { name: "Drawings" });
  assert.ok(await drawingsList.getByRole("option").count() < 30);
  await query.press("ArrowUp");
  await drawingsList.getByRole("option", { name: "Blueprint 1200" }).waitFor();
  const activeOption = await drawingsList.getByRole("option", { name: "Blueprint 1200" }).getAttribute("id");
  await page.waitForFunction(id => document.activeElement?.getAttribute("aria-activedescendant") === id, activeOption);
  await query.evaluate(element => element.dispatchEvent(new KeyboardEvent("keydown", { key: "Enter", bubbles: true, isComposing: true })));
  assert.equal(await query.isVisible(), true);
  await query.press("Enter");
  assert.equal(await blueprintLibrary.getByRole("status", { name: "Drawing number" }).textContent(), "1200");
  assert.equal(await chooseDrawing.evaluate(element => element === document.activeElement), true);
  await chooseDrawing.click();
  await query.fill("not present");
  await page.getByText("No drawings", { exact: true }).waitFor();
  await query.press("Escape");
  assert.equal(await chooseDrawing.evaluate(element => element === document.activeElement), true);
  const blueprintActions = blueprintLibrary.getByRole("button", { name: "Blueprint actions" });
  await blueprintActions.click();
  const anchoredMenu = page.getByRole("menu", { name: "Blueprint actions" });
  await anchoredMenu.waitFor();
  assert.equal(await anchoredMenu.getByRole("menuitem", { name: "Scan drawing" }).evaluate(element => element === document.activeElement), true);
  await page.keyboard.press("End");
  await page.keyboard.press("Enter");
  await anchoredMenu.waitFor({ state: "hidden" });
  assert.equal(await blueprintLibrary.getByRole("status", { name: "Drawing action" }).textContent(), "export");
  assert.equal(await blueprintActions.evaluate(element => element === document.activeElement), true);
  const documents = page.getByRole("region", { name: "Documents" });
  const search = documents.getByRole("combobox", { name: "Find a document" });
  await search.fill("or");
  const options = documents.getByRole("listbox", { name: "Matching documents" });
  await options.waitFor();
  assert.equal(await search.getAttribute("aria-controls"), await options.getAttribute("id"));
  await search.dispatchEvent("compositionstart");
  assert.equal(await search.evaluate(input => input.dispatchEvent(new KeyboardEvent("keydown", {
    key: "Escape", bubbles: true, cancelable: true,
  }))), true);
  assert.equal(await search.getAttribute("aria-expanded"), "true");
  await search.dispatchEvent("compositionend");
  assert.equal(await search.evaluate(input => input.dispatchEvent(new KeyboardEvent("keydown", {
    key: "Escape", keyCode: 229, bubbles: true, cancelable: true,
  }))), true);
  assert.equal(await search.getAttribute("aria-expanded"), "true");
  await search.press("Escape");
  await options.waitFor({ state: "hidden" });
  assert.equal(await search.getAttribute("aria-expanded"), "false");
  await search.click();
  const result = options.getByRole("option", { name: "Orchard map" });
  await result.waitFor();
  await page.keyboard.press("Tab");
  assert.equal(await result.evaluate(element => element === element.ownerDocument.activeElement), true);
  await page.keyboard.press("Enter");
  assert.equal(await search.inputValue(), "Orchard map");
  const format = documents.getByRole("group", { name: "Document format" });
  const pdf = format.getByRole("button", { name: "PDF" });
  const drawing = format.getByRole("button", { name: "Drawing" });
  await pdf.press("Space");
  assert.equal(await pdf.getAttribute("aria-pressed"), "true");
  await drawing.press("Enter");
  assert.equal(await pdf.getAttribute("aria-pressed"), "false");
  assert.equal(await drawing.getAttribute("aria-pressed"), "true");
  await drawing.press("Space");
  assert.equal(await drawing.getAttribute("aria-pressed"), "false");
  await verifyRevisionDialog(page);
  await verifyInlineConfirmation(page);
  await verifyWorkspaceDialogs(page);
  await verifySettingsCards(page);
  await verifyReactScopes(page, server.resolvedUrls.local[0]);
  await verifyReactRecipe(page);
  await verifyScopedContrast(page);
  await verifyReadingList(page, new URL("/starter/index.html", server.resolvedUrls.local[0]).href);
  await page.goto("about:blank");
  await page.setContent(`
    <input aria-label="Existing field" class="deziro-field-input">
    <input aria-label="Opt-in field" class="deziro-field-input deziro-field-paint"
      style="--deziro-recipe-default-fill: #123456; --deziro-recipe-disabled-fill: #090a0b">
    <button class="deziro-button">Existing action</button>
  `);
  const optInField = page.getByRole("textbox", { name: "Opt-in field" });
  const existing = () => page.locator("input,button").evaluateAll(nodes => [nodes[0], nodes[2]].map(node => {
    const style = getComputedStyle(node);
    return [style.backgroundColor, style.color, style.border, style.minHeight];
  }));
  const legacyPaint = await existing();
  const resolveFromConsumer = createRequire(join(consumer, "package.json")).resolve;
  await page.addStyleTag({ path: resolveFromConsumer("@deziro/ui-react/styles/field.css") });
  assert.deepEqual(await existing(), legacyPaint);
  assert.equal(await optInField.evaluate(node => getComputedStyle(node).backgroundColor), "rgb(18, 52, 86)");
  await page.keyboard.press("Tab");
  await page.keyboard.press("Tab");
  assert.equal(await optInField.evaluate(node => node.matches(":focus-visible") && getComputedStyle(node).outlineWidth === "2px"), true);
  await optInField.evaluate(node => { node.disabled = true; });
  assert.equal(await optInField.evaluate(node => getComputedStyle(node).backgroundColor), "rgb(9, 10, 11)");
  await page.goto("about:blank");
  await page.setContent('<html class="theme-macos"><body class="theme-macos"><main id="root"><button class="btn-icon">Action</button><input class="search-input"></main></body></html>');
  const widgetPaint = () => page.evaluate(() => {
    const read = selector => getComputedStyle(document.querySelector(selector)).borderTopLeftRadius;
    return [read("#root"), read("button"), read("input")];
  });
  await page.addStyleTag({ path: resolveFromConsumer("@deziro/ui-react/styles/components/buttons.css") });
  const unmarked = await widgetPaint();
  await page.addStyleTag({ path: resolveFromConsumer("@deziro/ui-react/styles/desktop-widgets.css") });
  assert.deepEqual(await widgetPaint(), unmarked);
  await page.evaluate(() => { document.documentElement.dataset.deziroDesktopWidgets = "macos"; });
  await page.waitForFunction(() => getComputedStyle(document.querySelector("button")).borderTopLeftRadius === "9px");
  assert.deepEqual(await widgetPaint(), [unmarked[0], "9px", "10px"]);
  await page.evaluate(() => { delete document.documentElement.dataset.deziroDesktopWidgets; });
  await page.waitForFunction(radius => getComputedStyle(document.querySelector("button")).borderTopLeftRadius === radius, unmarked[1]);
  assert.deepEqual(await widgetPaint(), unmarked);
  assert.deepEqual(errors, []);
  console.log("Verified packed React controls, stylesheet, workspace fields and dialogs in an independent project");
} finally {
  await browser?.close();
  await server.close();
}

const digest = sha256(archiveBytes);
assert.equal(sha256(readFileSync(archivePath)), digest, "The package changed during verification");
const receipt = {
  source,
  input: mode === "--archive" ? "supplied-archive" : "packed-checkout",
  verification: process.env.GITHUB_ACTIONS === "true" ? {
    run: process.env.GITHUB_RUN_ID,
    attempt: process.env.GITHUB_RUN_ATTEMPT,
    os: process.env.RUNNER_OS,
  } : null,
  package: installed.name,
  version: installed.version,
  archive: mode === "--archive" ? basename(value) : archive,
  bytes: archiveBytes.length,
  sha256: digest,
  passed: ["installed-archive", "public-types", "production-build", "browser-interactions"],
};
if (mode === "--retain") {
  assert.equal(git("rev-parse", "HEAD"), source, "The candidate changed during verification");
  assert.equal(git("status", "--porcelain", "--untracked-files=no"), "",
    "Tracked candidate files changed during verification");
  const destination = resolve(value);
  mkdirSync(destination, { recursive: true });
  assert.deepEqual(readdirSync(destination), [], "The retention directory must be empty");
  copyFileSync(archivePath, join(destination, archive), constants.COPYFILE_EXCL);
  assert.equal(sha256(readFileSync(join(destination, archive))), digest);
  writeFileSync(join(destination, "react-consumer.json"), JSON.stringify(receipt, null, 2) + "\n", { flag: "wx" });
}
console.log(JSON.stringify(receipt));
