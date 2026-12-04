import assert from "node:assert/strict";

export async function verifyReactScopes(page, baseURL) {
  const origin = new URL(baseURL);
  await page.goto(new URL("/scope.html", origin).href);
  const button = name => page.getByRole("button", { name, exact: true });
  const background = target => target.evaluate(element => getComputedStyle(element).backgroundColor);
  assert.equal(await page.locator("body").evaluate(body => getComputedStyle(body).margin), "8px");
  assert.equal(await button("Host button").evaluate(element => element.className), "");
  assert.equal(await page.getByRole("textbox", { name: "Host field" }).evaluate(element =>
    getComputedStyle(element).getPropertyValue("--deziro-surface")), "");
  assert.equal(await background(button("Paper action")), "rgb(172, 33, 66)");
  assert.equal(await background(button("Sibling action")), "rgb(66, 32, 117)");
  assert.equal(await background(button("Inspector action")), "rgb(173, 203, 255)");
  assert.equal(await button("Inspector action").evaluate(element => getComputedStyle(element).transitionDuration), "0s");
  assert.equal(await button("Inspector action").evaluate(element => getComputedStyle(element).minHeight), "30px");

  const field = page.getByRole("textbox", { name: "Workspace notes" });
  await field.fill("Keep my draft");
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
  await button("Project actions").click();
  const menu = dialog.getByRole("menu", { name: "Project actions" });
  await menu.getByRole("menuitem", { name: "Archive project" }).click();
  assert.equal(await dialog.getByRole("status", { name: "Chosen action" }).textContent(), "archive");
  await button("Project actions").click();
  await page.keyboard.press("Escape");
  assert.equal(await menu.count(), 0);
  assert.ok(await dialog.isVisible());
  assert.equal(await button("Project actions").evaluate(element => element === document.activeElement), true);
  await page.keyboard.press("Escape");
  assert.equal(await dialog.count(), 0);
  assert.equal(await button("Edit project").evaluate(element => element === document.activeElement), true);

  await button("Edge status").click();
  const edge = page.getByRole("listbox", { name: "Edge status" });
  assert.equal(await edge.evaluate(element => {
    const bounds = element.getBoundingClientRect();
    return bounds.right < innerWidth && bounds.top >= 0 && bounds.bottom <= innerHeight;
  }), true);
  await edge.getByRole("option", { name: "In progress" }).click();
  assert.equal(await button("Edge status").textContent(), "In progress");

  const scrollingAnchor = button("Scrolling status");
  await scrollingAnchor.click();
  const scrollingPopup = page.getByRole("listbox", { name: "Scrolling status" });
  const scroller = page.getByLabel("Scrolling tools");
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
  assert.equal(await page.locator("[popover]").count(), 0);
  console.log("Verified packed scoped themes, modal overlays, focus restoration, clipping, scrolling and teardown");
}
