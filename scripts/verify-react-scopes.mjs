import assert from "node:assert/strict";

export async function verifyReactScopes(page, baseURL) {
  const origin = new URL(baseURL);
  await page.goto(new URL("/scope.html", origin).href);
  const probe = async id => JSON.parse(await page.locator(`[data-part="${id}"]`).getAttribute("data-value"));
  assert.deepEqual(await probe("active"), { size: 56, radius: 0, fill: "#ac2142", text: "", border: "#1757c2" });
  assert.deepEqual(await probe("disabled"), { size: 56, radius: 0, fill: "#fffdf8", text: "#55544f", border: "" });
  assert.deepEqual(await probe("inner"), { size: 44, radius: 0, fill: "", text: "", border: "" });
  await verifyScopedComboBox(page);
  await page.evaluate(() => window.scrollTo(0, 0));
  const button = name => page.getByRole("button", { name, exact: true });
  const background = target => target.evaluate(element => getComputedStyle(element).backgroundColor);
  assert.equal(await page.locator("body").evaluate(body => getComputedStyle(body).margin), "8px");
  assert.equal(await button("Host button").evaluate(element => element.className), "");
  assert.equal(await page.getByRole("textbox", { name: "Host field" }).evaluate(element =>
    getComputedStyle(element).getPropertyValue("--deziro-surface")), "");
  assert.deepEqual(await page.evaluate(() => {
    const region = document.createElement("section");
    const paragraph = document.createElement("p");
    region.append(paragraph);
    document.body.append(region);
    const read = () => [getComputedStyle(paragraph).boxSizing, getComputedStyle(paragraph).marginBlockStart];
    const before = read();
    region.setAttribute("data-deziro-reset", "");
    const during = read();
    const outside = getComputedStyle(document.querySelector("#unthemed")).marginBlockStart;
    region.removeAttribute("data-deziro-reset");
    const after = read();
    region.remove();
    return [before[0], before[1] !== "0px", ...during, outside === before[1], ...after.map((x, i) => x === before[i])];
  }), ["content-box", true, "border-box", "0px", true, true, true]);
  assert.equal(await background(button("Paper action")), "rgb(172, 33, 66)");
  assert.equal(await background(button("Sibling action")), "rgb(66, 32, 117)");
  assert.equal(await background(button("Inspector action")), "rgb(173, 203, 255)");
  assert.equal(await button("Inspector action").evaluate(element => getComputedStyle(element).transitionDuration), "0s");
  assert.equal(await button("Inspector action").evaluate(element => getComputedStyle(element).minHeight), "30px");

  const field = page.getByRole("textbox", { name: "Workspace notes" });
  await page.locator('label[for="project-notes"]').click();
  assert.equal(await field.evaluate(input => document.activeElement === input), true);
  assert.equal(await field.evaluate(input => input.getAttribute("aria-describedby").split(" ")
    .map(id => document.getElementById(id)?.textContent).join(" ")), "Notes are internal. Shown in the workspace.");
  await field.fill("a");
  assert.equal(await field.getAttribute("aria-invalid"), "true");
  assert.equal(await field.evaluate(input => document.getElementById(input.getAttribute("aria-errormessage"))?.textContent),
    "Use at least four characters.");
  assert.ok((await field.getAttribute("aria-describedby")).split(" ").includes(await field.getAttribute("aria-errormessage")));

  const location = page.getByRole("textbox", { name: "Project location" });
  await location.focus();
  await location.press("ControlOrMeta+a");
  const original = "folder/".repeat(70);
  assert.deepEqual(await location.evaluate(input => [input.readOnly, input.selectionStart, input.selectionEnd]),
    [true, 0, original.length]);
  await location.press("Backspace");
  assert.equal(await location.inputValue(), original);
  assert.ok(await page.getByRole("textbox", { name: "Archived project name" }).isDisabled());
  const signal = page.getByRole("slider", { name: "Signal level" });
  await signal.evaluate(input => {
    input.dataset.inputEvents = "0";
    input.dataset.changeEvents = "0";
    input.addEventListener("input", () => { input.dataset.inputEvents = String(Number(input.dataset.inputEvents) + 1); });
    input.addEventListener("change", () => { input.dataset.changeEvents = String(Number(input.dataset.changeEvents) + 1); });
  });
  await signal.press("ArrowLeft");
  assert.equal(await signal.inputValue(), "30");
  assert.equal(await signal.getAttribute("aria-valuetext"), "30%");
  await signal.press("ArrowRight");
  assert.equal(await signal.inputValue(), "25");
  assert.equal(await signal.evaluate(input => getComputedStyle(input).accentColor), "rgb(172, 33, 66)");
  await signal.press("End");
  assert.equal(await signal.inputValue(), "100");
  await signal.press("ArrowLeft");
  assert.equal(await signal.inputValue(), "100");
  await signal.press("Home");
  assert.equal(await signal.inputValue(), "0");
  await signal.press("ArrowRight");
  assert.deepEqual(await signal.evaluate(input =>
    [input.value, input.dataset.inputEvents, input.dataset.changeEvents, input.dataset.reactChanges]), ["0", "4", "4", "4"]);
  await signal.evaluate(input => { input.dir = "ltr"; });
  await signal.press("ArrowRight");
  assert.equal(await signal.inputValue(), "5");
  await signal.evaluate(input => input.removeAttribute("dir"));
  assert.ok(await page.getByRole("slider", { name: "Locked level" }).isDisabled());
  const gain = page.getByRole("slider", { name: "Continuous gain" });
  await gain.press("ArrowLeft");
  assert.equal(await gain.inputValue(), "0.2");
  await gain.press("ArrowRight");
  assert.equal(await gain.inputValue(), "0.2");

  await field.fill("Keep my draft");
  assert.equal(await field.getAttribute("aria-invalid"), null);
  assert.equal(await field.getAttribute("aria-errormessage"), null);
  await field.evaluate(input => input.setSelectionRange(2, 8));
  await field.press("F2");
  assert.equal(await background(button("Paper action")), "rgb(7, 116, 72)");
  assert.equal(await background(button("Sibling action")), "rgb(66, 32, 117)");
  assert.equal(await background(button("Inspector action")), "rgb(173, 203, 255)");
  assert.deepEqual(await field.evaluate(input => [input.value, input.selectionStart, input.selectionEnd,
    input.ownerDocument.activeElement === input]), ["Keep my draft", 2, 8, true]);

  const inputSession = await page.context().newCDPSession(page);
  try {
    await field.fill("Draft ");
    await field.press("End");
    await field.evaluate(input => {
      input.addEventListener("compositionend", () => { input.dataset.compositionCommitted = "true"; }, { once: true });
    });
    await inputSession.send("Input.imeSetComposition", { text: "zhong", selectionStart: 5, selectionEnd: 5 });
    assert.equal(await field.inputValue(), "Draft zhong");
    await field.dispatchEvent("keydown", { key: "F2", code: "F2" });
    assert.equal(await background(button("Paper action")), "rgb(172, 33, 66)");
    assert.equal(await field.inputValue(), "Draft zhong");
    assert.equal(await field.getAttribute("data-composition-committed"), null);
    await inputSession.send("Input.insertText", { text: "中文" });
    assert.equal(await field.inputValue(), "Draft 中文");
    assert.equal(await field.getAttribute("data-composition-committed"), "true");
  } finally {
    await inputSession.detach();
  }

  await button("Edit project").click();
  const dialog = page.getByRole("dialog", { name: "Edit project status" });
  await dialog.waitFor();
  await button("Status").click();
  const listbox = dialog.getByRole("listbox", { name: "Status" });
  await listbox.waitFor();
  assert.equal(await listbox.evaluate(element => getComputedStyle(element).direction), "rtl");
  assert.equal(await background(listbox), "rgba(25, 37, 57, 0.94)");
  assert.equal(await listbox.evaluate(element => getComputedStyle(element).backdropFilter), "blur(12px)");
  await page.keyboard.press("ArrowDown");
  assert.equal(await page.evaluate(() => document.activeElement?.textContent?.trim()), "In progress");
  await page.keyboard.press("Enter");
  assert.equal(await button("Status").textContent(), "In progress");
  await button("Status").click();
  await listbox.getByRole("option", { name: "Done" }).click();
  assert.equal(await button("Status").textContent(), "Done");
  const queue = dialog.getByRole("combobox", { name: "Project queue" });
  await queue.press("ArrowDown");
  const queueList = dialog.getByRole("listbox");
  await queueList.waitFor({ timeout: 5000 });
  assert.deepEqual(await queueList.evaluate(element => [
    element.closest("dialog")?.open === true,
    element.closest("[data-deziro-theme]")?.getAttribute("data-deziro-theme"),
    getComputedStyle(element).direction,
    getComputedStyle(element.parentElement).backgroundColor,
  ]), [true, "dusk", "rtl", "rgba(25, 37, 57, 0.94)"]);
  assert.equal(await queueList.getByRole("option", { name: "Blocked" }).getAttribute("aria-disabled"), "true");
  const queueStatus = dialog.getByRole("status", { name: "Selected queue" });
  const initialQueue = await queueStatus.textContent();
  await queue.fill("   ");
  assert.equal(await queueList.getByRole("option", { name: "Blocked" }).count(), 1);
  await queue.fill("unmatchable-stage");
  await queueList.getByText("No matching stages", { exact: true }).waitFor();
  await queue.fill("progres");
  await queueList.getByRole("option", { name: "In progress" }).waitFor();
  await queue.evaluate(input => {
    input.dispatchEvent(new CompositionEvent("compositionstart", { bubbles: true }));
    input.dispatchEvent(new KeyboardEvent("keydown", { key: "Enter", isComposing: true, bubbles: true, cancelable: true }));
    input.dispatchEvent(new CompositionEvent("compositionend", { bubbles: true }));
  });
  assert.equal(await queueStatus.textContent(), initialQueue);
  assert.ok(await queueList.isVisible());
  await queue.press("Enter");
  assert.equal(await dialog.getByRole("status", { name: "Selected queue" }).textContent(), "doing");
  await queue.press("ArrowDown");
  await queueList.waitFor();
  await page.keyboard.press("F3");
  await queueList.waitFor({ state: "hidden" });
  assert.deepEqual(await queue.evaluate(input => [
    input === input.ownerDocument.activeElement,
    input.closest("[aria-busy]")?.getAttribute("aria-busy"),
  ]), [true, "true"]);
  await page.keyboard.press("ArrowDown");
  await page.keyboard.press("Enter");
  assert.equal(await queue.getAttribute("aria-expanded"), "false");
  assert.equal(await queueStatus.textContent(), "doing");
  await page.keyboard.press("Tab");
  assert.ok(await button("Project actions").evaluate(element => element === element.ownerDocument.activeElement));
  await page.keyboard.press("F3");
  assert.equal(await queue.getAttribute("aria-expanded"), "false");
  await queue.press("ArrowDown");
  await queueList.waitFor();
  await queue.press("Escape");
  assert.equal(await queueList.count(), 0);
  assert.ok(await dialog.isVisible());
  assert.equal(await queue.evaluate(element => element === element.ownerDocument.activeElement), true);
  await button("Project actions").click();
  const menu = dialog.getByRole("menu", { name: "Project actions" });
  const organized = dialog.getByRole("menu", { name: "Organize project" });
  const destinations = dialog.getByRole("menu", { name: "Move to folder" });
  const focusIsOn = locator => locator.evaluate(element => element === element.ownerDocument.activeElement);
  const chosen = dialog.getByRole("status", { name: "Chosen action" });
  const actionMenu = name => menu.getByRole("menuitem", { name, exact: true });
  const organize = actionMenu("Organize project");
  const rename = actionMenu("Rename project");
  const archive = actionMenu("Archive project");
  const moveFolder = actionMenu("Move to folder");
  assert.equal(await focusIsOn(actionMenu("Copy project")), true);
  await page.keyboard.press("ArrowDown");
  assert.equal(await focusIsOn(organize), true);
  await page.keyboard.press("ArrowLeft");
  await organized.waitFor();
  assert.equal(await organize.getAttribute("aria-expanded"), "true");
  assert.equal(await background(organized), await background(menu));
  assert.equal(await focusIsOn(archive), true);
  await page.keyboard.press("End");
  assert.equal(await focusIsOn(moveFolder), true);
  await page.keyboard.press("ArrowLeft");
  await destinations.waitFor();
  assert.equal(await focusIsOn(actionMenu("Design folder")), true);
  await page.keyboard.press("Escape");
  assert.equal(await destinations.count(), 0);
  assert.equal(await focusIsOn(moveFolder), true);
  await page.keyboard.press("ArrowRight");
  assert.equal(await organized.count(), 0);
  assert.equal(await focusIsOn(organize), true);
  await page.keyboard.press("Escape");
  assert.equal(await menu.count(), 0);
  assert.ok(await dialog.isVisible());
  assert.equal(await focusIsOn(button("Project actions")), true);
  assert.equal(await chosen.textContent(), "");

  const viewport = page.viewportSize();
  await page.setViewportSize({ width: 288, height: 512 });
  await button("Project actions").click();
  const rootBefore = await menu.boundingBox();
  await organize.hover();
  await organized.waitFor();
  const child = await organized.boundingBox();
  assert.deepEqual(await menu.boundingBox(), rootBefore);
  assert.ok(child.x >= 8 && child.x + child.width <= 280);
  assert.ok(child.x + child.width <= rootBefore.x || child.x >= rootBefore.x + rootBefore.width);
  assert.equal(await actionMenu("Archive as admin").isDisabled(), true);
  await archive.click();
  assert.equal(await chosen.textContent(), "archive");
  assert.equal(await focusIsOn(button("Project actions")), true);
  await button("Project actions").click();
  await organize.hover();
  await rename.click();
  assert.equal(await chosen.textContent(), "rename");
  await button("Project actions").click();
  await organize.hover();
  await dialog.getByRole("heading", { name: "Edit project status" }).click();
  assert.equal(await menu.count(), 0);
  assert.equal(await chosen.textContent(), "rename");
  if (viewport) await page.setViewportSize(viewport);

  await page.keyboard.press("Escape");
  assert.equal(await dialog.count(), 0);
  assert.equal(await button("Edit project").evaluate(element => element === document.activeElement), true);

  const file = button("Project file");
  const fileMenu = page.getByRole("menu", { name: "File actions" });
  const fileBounds = await file.boundingBox();
  await file.click({ button: "right" });
  const fileMenuBounds = await fileMenu.boundingBox();
  assert.ok(Math.abs(fileMenuBounds.x - (fileBounds.x + fileBounds.width / 2)) <= 1);
  assert.ok(Math.abs(fileMenuBounds.y - (fileBounds.y + fileBounds.height / 2)) <= 1);
  assert.equal(await background(fileMenu), "rgb(255, 253, 248)");
  await fileMenu.getByRole("menuitem", { name: "Organize project" }).hover();
  await fileMenu.getByRole("menuitem", { name: "Archive project" }).click();
  assert.equal(await page.getByRole("status", { name: "File action" }).textContent(), "archive");
  assert.equal(await focusIsOn(file), true);
  await file.press("Shift+F10");
  await page.keyboard.press("End");
  assert.equal(await focusIsOn(fileMenu.getByRole("menuitem", { name: "Rename project" })), true);
  await page.keyboard.press("Escape");
  assert.equal(await fileMenu.count(), 0);
  assert.equal(await focusIsOn(file), true);

  await button("Edge status").click();
  const edge = page.getByRole("listbox", { name: "Edge status" });
  assert.equal(await edge.evaluate(element => {
    const bounds = element.getBoundingClientRect();
    return bounds.right < innerWidth && bounds.top >= 0 && bounds.bottom <= innerHeight;
  }), true);
  await edge.getByRole("option", { name: "In progress" }).click();
  assert.equal(await button("Edge status").textContent(), "In progress");
  const edgeQueue = page.getByRole("combobox", { name: "Edge queue" });
  await edgeQueue.press("ArrowDown");
  const edgeQueueList = page.getByRole("listbox");
  assert.equal(await edgeQueueList.evaluate(element => {
    const bounds = element.getBoundingClientRect();
    return bounds.left >= 0 && bounds.right <= innerWidth && bounds.top >= 0 && bounds.bottom <= innerHeight;
  }), true);
  await edgeQueueList.getByRole("option", { name: "Done" }).click();
  assert.equal(await page.getByRole("status", { name: "Selected edge queue" }).textContent(), "done");

  const scrollingAnchor = button("Scrolling status");
  const scroller = page.getByLabel("Scrolling tools");
  await scroller.evaluate(element => element.scrollIntoView({ block: "center" }));
  await scrollingAnchor.click();
  const scrollingPopup = page.getByRole("listbox", { name: "Scrolling status" });
  const previous = await scrollingPopup.evaluate(element => element.getBoundingClientRect().top);
  await scroller.evaluate(element => { element.scrollTop = 30; });
  await page.waitForFunction(top => {
    const element = document.querySelector("[role=listbox]:popover-open");
    return element && Math.abs(element.getBoundingClientRect().top - (top - 30)) < 1;
  }, previous);
  await scrollingPopup.getByRole("option", { name: "Done" }).click();
  assert.equal(await scrollingAnchor.textContent(), "Done");
  assert.equal(await scroller.evaluate(element => element.scrollTop), 30);
  await scrollingAnchor.click();
  await scrollingPopup.waitFor();
  await button("Remove scrolling tools").evaluate(element => element.click());
  await scrollingPopup.waitFor({ state: "detached" });
  assert.equal(await page.locator("[popover]:popover-open").count(), 0);
  await verifySections(page, button, focusIsOn);
  const fileCard = page.getByRole("article", { name: "Budget file" });
  assert.equal(await fileCard.getByText("31 KB").isVisible(), true);
  assert.equal(await fileCard.getByText("Finance").isVisible(), true);
  assert.equal(await fileCard.getAttribute("data-compact"), "true");
  const favoriteFile = fileCard.getByRole("button", { name: "Favorite file" });
  const beforeSelection = await background(fileCard);
  await favoriteFile.press("Enter");
  assert.equal(await favoriteFile.getAttribute("aria-pressed"), "true");
  assert.equal(await fileCard.getAttribute("data-selected"), "true");
  assert.notEqual(await background(fileCard), beforeSelection);
  assert.equal(await focusIsOn(favoriteFile), true);
  const fileShortcut = page.getByRole("region", { name: "Project shortcut" });
  assert.equal(await background(fileShortcut.getByText("Ctrl", { exact: true })), "rgb(255, 253, 248)");
  assert.equal(await background(fileShortcut.getByText("Alt", { exact: true })), "rgb(36, 51, 76)");
  const removeShortcut = fileShortcut.getByRole("button", { name: "Remove folder shortcut" });
  assert.deepEqual(await removeShortcut.evaluate(element => [element.offsetWidth, element.offsetHeight]), [24, 24]);
  await removeShortcut.press("Enter");
  assert.equal(await fileShortcut.getByText("Unassigned").isVisible(), true);
  assert.equal(await removeShortcut.isDisabled(), true);
  await verifyVirtualLists(page, button);
  await verifyReflow(page);
  console.log("Verified packed scoped themes, modal overlays, focus restoration, clipping, scrolling and teardown");
}

async function verifyReflow(page) {
  const fullViewport = page.viewportSize();
  await page.setViewportSize({ width: 640, height: 540 });
  await page.evaluate(() => {
    document.getElementById("edge-root").hidden = true;
    document.documentElement.style.zoom = "2";
  });
  const exportPanel = page.getByRole("region", { name: "Project export example" });
  const opener = exportPanel.getByRole("button", { name: "Export project archive", exact: true });
  const dialog = page.getByRole("dialog", { name: "导出项目归档并保留原始资料和说明" });
  const field = dialog.getByRole("textbox", { name: "ProjectStorageLocationForArchivalDocumentsAndValidationReports" });
  const save = dialog.getByRole("button", { name: "ExportAllSelectedProjectVerifications" });
  const format = dialog.getByRole("button", { name: "Archive format" });
  const assertInView = locator => locator.evaluate(element => {
    const bounds = element.getBoundingClientRect();
    return bounds.left >= -1 && bounds.right <= innerWidth + 1;
  });
  try {
    await opener.click({ timeout: 5000 });
    await dialog.waitFor();
    assert.equal(await dialog.evaluate(element => getComputedStyle(element).direction), "rtl");
    assert.equal(await assertInView(dialog), true, "the zoomed dialog extends horizontally past the viewport");
    assert.equal(await assertInView(field), true, "the zoomed long field extends horizontally past the viewport");
    assert.equal(await assertInView(save), true, "the zoomed export action extends horizontally past the viewport");
    assert.equal(await dialog.locator(".deziro-dialog-content").evaluate(element =>
      element.scrollWidth <= element.clientWidth), true, "zoomed fields must reflow without horizontal scrolling");
    await field.fill("Project/archive");
    await format.click();
    const list = dialog.getByRole("listbox", { name: "Archive format" });
    await list.waitFor();
    assert.equal(await list.getByRole("option", { name: "Unavailable format" }).isDisabled(), true);
    assert.equal(await assertInView(list), true, "the zoomed RTL choice popup extends past the viewport");
    assert.equal(await list.evaluate(element => {
      const bounds = element.getBoundingClientRect();
      return bounds.height > 0 && bounds.top >= 0 && bounds.bottom <= innerHeight + 1;
    }), true, "the zoomed RTL choice popup extends vertically past the viewport");
    await page.keyboard.press("ArrowDown");
    await page.keyboard.press("Enter");
    await list.waitFor({ state: "hidden" });
    assert.equal(await format.evaluate(element => element === document.activeElement), true);
    await save.click({ timeout: 5000 });
    assert.equal(await exportPanel.getByRole("status", { name: "Exported format" }).textContent(), "report");
    assert.equal(await opener.evaluate(element => element === document.activeElement), true);
    console.log("Verified 200% document zoom and narrow RTL reflow for the packed bilingual export form");
  } finally {
    await page.evaluate(() => {
      document.getElementById("edge-root").hidden = false;
      document.documentElement.style.removeProperty("zoom");
    });
    await page.setViewportSize(fullViewport);
  }
}

async function verifySections(page, button, focusIsOn) {
  const list = page.getByRole("tablist", { name: "Project views" });
  const outline = list.getByRole("tab", { name: "Outline" });
  const notes = list.getByRole("tab", { name: "记录项目当前状态和下一步" });
  const memo = page.getByRole("textbox", { name: "Project memo" });
  await button("Before sections").focus();
  await page.keyboard.press("Tab");
  assert.equal(await focusIsOn(outline), true);
  await page.keyboard.press("ArrowLeft");
  assert.equal(await focusIsOn(notes), true);
  assert.equal(await outline.getAttribute("aria-selected"), "true");
  assert.equal(await memo.count(), 0);
  await page.keyboard.press("Enter");
  const panel = page.getByRole("tabpanel", { name: "记录项目当前状态和下一步" });
  assert.equal(await notes.getAttribute("aria-controls"), await panel.getAttribute("id"));
  assert.equal(await button("Outline action").count(), 0);
  await page.keyboard.press("Tab");
  assert.equal(await focusIsOn(panel), true);
  await memo.fill("Kept draft");
  await button("Select outline externally").evaluate(element => element.click());
  assert.equal(await focusIsOn(outline), true);
  await page.keyboard.press("End");
  await page.keyboard.press("Space");
  assert.equal(await memo.inputValue(), "Kept draft");

  const issues = page.getByRole("tablist", { name: "Issue views" });
  const openIssues = issues.getByRole("tab", { name: "Open issues" });
  const closedIssues = issues.getByRole("tab", { name: "Closed issues" });
  assert.notEqual(await notes.getAttribute("aria-controls"), await openIssues.getAttribute("aria-controls"));
  await openIssues.focus();
  await page.keyboard.press("ArrowDown");
  assert.equal(await focusIsOn(closedIssues), true);
  assert.equal(await openIssues.getAttribute("aria-selected"), "true");

  const details = button("Project details");
  assert.equal(await details.getAttribute("aria-expanded"), "false");
  await details.press("Space");
  const detail = page.getByRole("textbox", { name: "Detail value" });
  assert.equal(await details.getAttribute("aria-expanded"), "true");
  await detail.focus();
  await button("Collapse details externally").evaluate(element => element.click());
  assert.equal(await details.getAttribute("aria-expanded"), "false");
  assert.equal(await detail.count(), 0);
  assert.equal(await focusIsOn(details), true);

  const metadata = button("File metadata");
  const metadataPanel = page.getByTestId("file-metadata").locator("[id]").first();
  assert.equal(await metadata.getAttribute("aria-controls"), await metadataPanel.getAttribute("id"));
  assert.equal(await metadata.getAttribute("data-tone"), "primary");
  assert.equal(await metadataPanel.evaluate(element => element.hidden && element.inert), true);
  await metadata.press("Space");
  assert.equal(await metadata.getAttribute("aria-expanded"), "true");
  await page.getByRole("textbox", { name: "File owner" }).waitFor();
  await metadata.press("Enter");
  assert.equal(await metadata.getAttribute("aria-expanded"), "false");
  assert.equal(await metadataPanel.getByLabel("File owner").count(), 0);
  console.log("Verified packed tabs and disclosure with RTL, disabled options, hidden panels and focus restoration");
}

async function verifyVirtualLists(page, button) {
  const shelf = page.getByRole("region", { name: "File shelf example" });
  const files = shelf.getByRole("region", { name: "Files", exact: true });
  const scroller = target => target.getByTestId("virtuoso-scroller");
  const settle = () => page.evaluate(() => new Promise(resolve =>
    requestAnimationFrame(() => requestAnimationFrame(() => requestAnimationFrame(resolve)))));
  const settleLayout = () => page.evaluate(() => new Promise(resolve => {
    let frames = 8;
    const frame = () => { if (--frames === 0) resolve(); else requestAnimationFrame(frame); };
    requestAnimationFrame(frame);
  }));
  const measures = [];
  for (const total of [2_000, 100_000]) {
    if (total > 2_000) await button("Use large shelf").click();
    await button("Read middle files").click();
    await files.getByText(`File ${total / 2}`, { exact: true }).waitFor();
    await settle();
    const offset = await scroller(files).evaluate(element => element.scrollTop);
    await button("Select last file without scrolling").click();
    await settle();
    assert.equal(await scroller(files).evaluate(element => element.scrollTop), offset);
    assert.equal(await shelf.getByRole("status", { name: "Selected file" }).textContent(), String(total - 1));
    const rendered = files.locator("[data-file]");
    const first = Number(await rendered.first().getAttribute("data-file"));
    await button("Reset row counter").evaluate(element => element.click());
    await scroller(files).evaluate(element => { element.scrollTop += 280; });
    await page.waitForFunction(before => Number(document.querySelector("[data-file]")?.getAttribute("data-file")) > before,
      first, { timeout: 5000 });
    await settle();
    const mounted = await rendered.count();
    const counter = button("Read row counter");
    await counter.evaluate(element => element.click());
    const calls = Number(await counter.getAttribute("data-row-calls"));
    assert.ok(mounted > 0 && mounted < 40 && calls > 0 && calls < 100, JSON.stringify({ total, mounted, calls }));
    measures.push({ total, mounted, calls, indexMs: Number(await shelf.getAttribute("data-index-ms")) });
  }

  const readingPosition = () => scroller(files).evaluate(element => {
    const top = element.getBoundingClientRect().top;
    for (const row of element.querySelectorAll("[data-file]")) {
      const bounds = row.getBoundingClientRect();
      if (bounds.bottom > top) {
        return { row: Number(row.getAttribute("data-file")), height: bounds.height,
          fraction: (top - bounds.top) / bounds.height, scrollTop: element.scrollTop };
      }
    }
    return null;
  });
  const waitForReadingPosition = ({ row, fraction, height }, direction) => page.evaluate(
    ({ row, fraction, height, direction }) => new Promise((resolve, reject) => {
      const deadline = performance.now() + 5000;
      let stableSince;
      const frame = now => {
        const item = document.querySelector(`[data-file="${row}"]`);
        const scroller = item?.closest('[data-testid="virtuoso-scroller"]');
        if (item && scroller) {
          const bounds = item.getBoundingClientRect();
          const clippedFraction = (scroller.getBoundingClientRect().top - bounds.top) / bounds.height;
          const matchedHeight = direction === 0 || (bounds.height - height) * direction > 0;
          if (matchedHeight && Math.abs(clippedFraction - fraction) < 0.06) stableSince ??= now;
          else stableSince = undefined;
        } else {
          stableSince = undefined;
        }
        if (stableSince !== undefined && now - stableSince >= 160) resolve();
        else if (now >= deadline) reject(new Error(`File ${row} did not retain its reading position`));
        else requestAnimationFrame(frame);
      };
      requestAnimationFrame(frame);
    }), { row, fraction, height, direction });
  await scroller(files).evaluate(element => { element.scrollTop += 7; });
  await settle();
  const original = await readingPosition();
  assert.ok(original && original.fraction > 0.15 && original.fraction < 0.4, JSON.stringify(original));
  await button("Change shelf color").evaluate(element => element.click());
  await settle();
  assert.deepEqual(await readingPosition(), original);
  await button("Change shelf density").evaluate(element => element.click());
  await settleLayout();
  await waitForReadingPosition(original, -1);
  await settle();
  const compact = await readingPosition();
  assert.ok(compact && compact.height < original.height, JSON.stringify(compact));
  assert.equal(compact.row, original.row, JSON.stringify({ original, compact }));
  assert.ok(Math.abs(compact.fraction - original.fraction) < 0.06, JSON.stringify({ original, compact }));
  await button("Change shelf row heights").evaluate(element => element.click());
  await settleLayout();
  await waitForReadingPosition(compact, 0);
  await settle();
  const mixed = await readingPosition();
  assert.equal(mixed?.row, compact.row, JSON.stringify({ compact, mixed }));
  assert.ok(Math.abs(mixed.fraction - compact.fraction) < 0.06, JSON.stringify({ compact, mixed }));
  await files.getByRole("button", { name: `Remove File ${mixed.row}`, exact: true }).evaluate(element => element.click());
  await settle();
  const afterRemoval = await readingPosition();
  assert.equal(afterRemoval?.row, mixed.row + 1, JSON.stringify({ mixed, afterRemoval }));
  await scroller(files).evaluate(element => {
    const tall = [...element.querySelectorAll("[data-file]")].find(row =>
      Number(row.getAttribute("data-file")) % 3 === 2 && row.getBoundingClientRect().top >= element.getBoundingClientRect().top);
    if (!tall) throw new Error("No tall row in the viewport");
    const bounds = tall.getBoundingClientRect();
    element.scrollTop += bounds.top - element.getBoundingClientRect().top + bounds.height * 0.75;
  });
  await settle();
  const tall = await readingPosition();
  assert.ok(tall && tall.row % 3 === 2 && tall.fraction > 0.7, JSON.stringify(tall));
  await button("Hide shelf").click();
  await files.waitFor({ state: "hidden" });
  await button("Change shelf row heights").click();
  await button("Receive new file").click();
  await button("Show shelf").click();
  await settleLayout();
  await waitForReadingPosition(tall, -1);
  await settle();
  const shortened = await readingPosition();
  assert.equal(shortened?.row, tall.row, JSON.stringify({ tall, shortened }));
  assert.ok(Math.abs(shortened.fraction - tall.fraction) < 0.06, JSON.stringify({ tall, shortened }));
  await button("Change shelf density").evaluate(element => element.click());
  await button("Read early files").evaluate(element => element.click());
  await waitForReadingPosition({ row: 9, fraction: 0, height: 0 }, 0);
  assert.equal((await readingPosition())?.row, 9, "A caller's explicit scroll takes priority");
  console.log("Verified packed shelf reading position across color, density, unequal row heights, removal and hidden layout changes");

  const pages = page.getByRole("region", { name: "File search results" });
  const requests = page.getByRole("status", { name: "Page requests" });
  const bottom = () => scroller(pages).evaluate(element => { element.scrollTop = element.scrollHeight; });
  const top = () => scroller(pages).evaluate(element => { element.scrollTop = 0; });
  await bottom();
  await pages.getByText("Loading…", { exact: true }).waitFor();
  await top();
  await settle();
  await bottom();
  await settle();
  assert.equal(await requests.textContent(), "1");
  await button("Reject page").evaluate(element => element.click());
  await pages.getByRole("button", { name: "Retry" }).click();
  assert.equal(await requests.textContent(), "2");
  await button("Advance file cursor").evaluate(element => element.click());
  await settle();
  assert.equal(await requests.textContent(), "3", "an advanced cursor can request again with the same row count");
  console.log("Verified packed virtual list bounded rows and page demand", JSON.stringify(measures));

  const actions = page.getByRole("region", { name: "File actions" });
  const ring = actions.locator("[data-radial-dock]");
  const tools = actions.getByRole("group", { name: "File tools" });
  const operations = actions.getByRole("group", { name: "File operations" });
  const organize = tools.getByRole("button", { name: "Organize file" });
  const mark = operations.getByRole("button", { name: "Mark file" });
  const labelPoint = (target) => target.evaluate(element => {
    const label = element.querySelector(".deziro-radial-label").getBoundingClientRect();
    return { x: label.x + label.width / 2, y: label.y + label.height / 2 };
  });
  await ring.scrollIntoViewIfNeeded();
  await organize.waitFor();
  const hover = await labelPoint(organize);
  await page.mouse.move(hover.x, hover.y);
  assert.equal(await organize.getAttribute("aria-pressed"), "true");
  assert.equal(await operations.getByRole("button").count(), 1, "Empty sectors must stay out of the controls");
  const output = actions.getByRole("status", { name: "File marked" });
  for (const [name, edge, counter] of [["Full circle", "", 1], ["Left edge", "left", 2],
    ["Right edge", "right", 3], ["Top edge", "top", 4]]) {
    await actions.getByRole("button", { name, exact: true }).click();
    await ring.scrollIntoViewIfNeeded();
    assert.equal(await ring.getAttribute("data-radial-dock"), edge);
    const box = await ring.boundingBox();
    const x = edge === "left" ? box.x + 3 : edge === "right" ? box.x + box.width - 3 : box.x + box.width / 2;
    const y = edge === "top" ? box.y + 3 : box.y + box.height / 2;
    await page.mouse.click(x, y);
    assert.equal(await output.textContent(), String(counter - 1), "The empty center must pass a click through");
    const point = await labelPoint(mark);
    const hit = await mark.evaluate((element, { x, y }) => document.elementFromPoint(x, y) === element, point);
    assert.equal(hit, true, "The clipped sector must contain its accessible label point");
    await page.mouse.click(point.x, point.y);
    assert.equal(await output.textContent(), String(counter));
  }
  await mark.focus();
  await mark.press("Enter");
  assert.equal(await output.textContent(), "5");
  console.log("Verified file actions through the packed radial menu in full, left, right and top placements");

  const picker = page.getByRole("region", { name: "Open a file" });
  const query = picker.getByRole("textbox", { name: "Filter files", exact: true });
  const opened = picker.getByRole("status", { name: "Opened files", exact: true });
  await query.fill("File 1");
  assert.equal(await picker.getByRole("button").count(), 8);
  for (let step = 0; step < 6; step++) await query.press("ArrowDown");
  const current = picker.getByRole("button", { name: "File 16", exact: true });
  assert.equal(await current.getAttribute("aria-current"), "true");
  assert.equal(await query.evaluate(node => node === node.ownerDocument.activeElement), true);
  await page.waitForFunction(() => document.querySelector(".deziro-picker-list")?.scrollTop > 0);
  await query.dispatchEvent("keydown", { key: "Enter", isComposing: true });
  assert.equal(await opened.textContent(), "");
  await query.press("Enter");
  assert.equal(await opened.textContent(), "File 16");
  const other = picker.getByRole("button", { name: "File 17", exact: true });
  await other.focus();
  await other.press("Space");
  await picker.getByRole("button", { name: "File 13", exact: true }).click();
  assert.equal(await opened.textContent(), "File 16, File 17, File 13");
  await query.fill("missing");
  await picker.getByText("No matching files", { exact: true }).waitFor();
  await query.press("Enter");
  assert.equal(await opened.textContent(), "File 16, File 17, File 13");
  console.log("Verified packed searchable picker filtering, retained input focus and keyboard and pointer actions");

  const index = page.getByRole("region", { name: "File index", exact: true });
  const status = index.getByRole("status");
  const refresh = index.getByRole("button", { name: "Refresh index", exact: true });
  assert.equal(await status.textContent(), "The file index is out of date");
  const bounds = await index.boundingBox();
  const action = await refresh.boundingBox();
  assert.ok(bounds && action && action.x + action.width <= bounds.x + bounds.width + 1,
    "a wrapped status action must fit in the narrow file index");
  await refresh.focus();
  await refresh.press("Enter");
  assert.equal(await status.textContent(), "Index is ready");
  assert.equal(await refresh.isDisabled(), true);
  console.log("Verified the packed file index status and keyboard action");
}

async function verifyScopedComboBox(page) {
  const group = page.getByRole("region", { name: "Nested queues" });
  const queue = name => group.getByRole("combobox", { name });
  const input = queue("Scoped queue");
  const frame = name => queue(name).locator("xpath=ancestor::*[contains(@class,'__control')][1]");
  const control = frame("Scoped queue");
  const field = group.getByRole("textbox", { name: "Stage name" });
  const css = (node, ...keys) => node.evaluate((element, keys) => {
    const style = getComputedStyle(element);
    return keys.map(key => style[key]);
  }, keys);
  const comparison = ["minHeight", "paddingInlineStart", "fontFamily", "fontWeight", "fontSize", "lineHeight",
    "letterSpacing", "backgroundColor", "color", "borderTopWidth", "borderTopColor", "borderRadius", "boxShadow"];
  await group.scrollIntoViewIfNeeded();
  await page.mouse.move(1, 1);
  assert.deepEqual(await css(control, ...comparison), await css(field, ...comparison));
  assert.deepEqual(await css(control, "minHeight", "fontSize", "fontWeight", "paddingInlineStart", "borderRadius",
    "color", "backgroundColor"), ["48px", "18px", "600", "18px", "18px", "rgb(82, 21, 59)", "rgb(255, 243, 182)"]);
  assert.deepEqual(await css(control.locator(".deziro-combo-box__single-value"), "color", "fontSize"),
    ["rgb(82, 21, 59)", "18px"]);
  assert.deepEqual(await css(frame("Invalid queue"), "borderTopColor"), ["rgb(173, 36, 73)"]);
  assert.equal(await queue("Invalid queue").getAttribute("aria-errormessage"), "queue-error");
  assert.equal(await queue("Disabled queue").isDisabled(), true);
  assert.deepEqual(await css(frame("Disabled queue"), "backgroundColor", "color"),
    ["rgb(205, 219, 211)", "rgb(71, 101, 87)"]);
  assert.deepEqual(await css(frame("Preset queue"), "minHeight", "borderRadius", "fontSize", "backgroundColor"),
    ["34px", "0px", "12px", "rgb(255, 255, 255)"]);
  await group.getByRole("button", { name: "Change queue density" }).click();
  assert.deepEqual(await css(control, ...comparison), await css(field, ...comparison));
  assert.deepEqual(await css(control, "minHeight", "paddingInlineStart"), ["40px", "12px"]);
  await control.hover();
  assert.deepEqual(await css(control, "borderTopColor"), ["rgb(38, 62, 188)"]);
  await page.mouse.down();
  assert.deepEqual(await css(control, "backgroundColor"), ["rgb(148, 228, 250)"]);
  await page.mouse.up();
  await input.press("ArrowDown");
  const list = group.getByRole("listbox");
  await list.waitFor();
  const menu = list.locator("..");
  const option = name => list.getByRole("option", { name });
  assert.deepEqual(await css(menu, "borderRadius", "backdropFilter", "backgroundColor"),
    ["18px", "blur(10px)", "rgba(238, 255, 245, 0.5)"]);
  assert.deepEqual(await css(option("Blocked"), "fontSize", "fontWeight", "minHeight", "color"),
    ["18px", "600", "40px", "rgb(71, 101, 87)"]);
  assert.deepEqual(await css(option("To do"), "backgroundColor"), ["rgb(179, 194, 238)"]);
  await option("In progress").hover();
  assert.deepEqual(await css(option("In progress"), "backgroundColor"), ["rgb(198, 223, 182)"]);
  await input.fill("progres");
  await input.press("F4");
  assert.equal(await input.inputValue(), "progres");
  assert.equal(await input.evaluate(node => node === document.activeElement), true);
  assert.equal(await list.getByRole("option").count(), 1);
  assert.deepEqual(await css(menu, "backgroundColor", "backdropFilter"), ["rgb(251, 235, 207)", "blur(0px)"]);
  assert.deepEqual(await css(option("In progress"), "backgroundColor"), ["rgb(49, 94, 64)"]);
  await input.press("Enter");
  assert.equal(await control.textContent(), "In progress");
  await queue("Preset queue").press("ArrowDown");
  assert.deepEqual(await css(list.locator(".."), "backgroundColor", "boxShadow"),
    ["rgb(255, 255, 255)", "rgb(26, 26, 26) 4px 4px 0px 0px"]);
  await queue("Preset queue").press("Escape");
  console.log("Verified nested ComboBox density, state recipes, live menu switch, input focus and opt-in desktop styles");
}
