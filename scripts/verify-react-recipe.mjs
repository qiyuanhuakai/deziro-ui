import assert from "node:assert/strict";

export async function verifyReactRecipe(page) {
  const form = page.getByRole("region", { name: "Switchyard project form" });
  const trigger = form.getByRole("button", { name: "Apply signal" });
  const disabled = form.getByRole("button", { name: "Signal offline" });
  const field = form.getByRole("textbox", { name: "Track number" });
  const card = form.getByRole("article", { name: "Signal card" });
  const style = (target, property) => target.evaluate((element, name) => getComputedStyle(element).getPropertyValue(name), property);
  const translucent = async (target, expected, alpha = 230 / 255) => {
    const actual = (await style(target, "background-color")).match(/^rgba\((\d+), (\d+), (\d+), ([\d.]+)\)$/);
    assert.ok(actual, "expected a translucent CSS color");
    assert.deepEqual(actual.slice(1, 4).map(Number), expected);
    assert.ok(Math.abs(Number(actual[4]) - alpha) < 0.004);
  };
  assert.equal(await style(trigger, "background-color"), "rgb(36, 83, 67)");
  assert.equal(await style(card, "background-color"), "rgb(230, 240, 162)");
  assert.equal(await style(trigger, "border-width"), "2px");
  assert.equal(await style(trigger, "border-radius"), "3px");
  await trigger.hover();
  assert.equal(await style(trigger, "background-color"), "rgb(52, 109, 85)");
  await page.mouse.down();
  assert.equal(await style(trigger, "background-color"), "rgb(17, 56, 42)");
  await page.mouse.up();
  await disabled.hover();
  assert.equal(await style(disabled, "background-color"), "rgb(205, 219, 211)");
  assert.equal(await style(field, "border-top-color"), "rgb(173, 36, 73)");
  await field.focus();
  assert.equal(await style(field, "outline-color"), "rgb(38, 62, 188)");
  await form.getByRole("button", { name: "Switch mode" }).click();
  assert.equal(await style(trigger, "background-color"), "rgb(237, 189, 120)");
  assert.equal(await style(trigger, "border-radius"), "10px");
  assert.equal(await style(field, "border-top-color"), "rgb(255, 160, 174)");
  assert.equal(await style(card, "background-color"), "rgb(55, 66, 49)");

  const editor = page.getByRole("button", { name: "Open signal editor" });
  await editor.click();
  const dialog = page.getByRole("dialog", { name: "Signal editor" });
  await dialog.waitFor();
  await translucent(dialog, [78, 54, 39]);
  assert.equal(await style(dialog, "backdrop-filter"), "blur(8px)");
  const direction = dialog.getByRole("button", { name: "Track direction" });
  assert.equal(await style(direction, "background-color"), "rgb(30, 44, 38)");
  await direction.click();
  const list = dialog.getByRole("listbox", { name: "Track direction" });
  await translucent(list, [48, 35, 66]);
  const north = list.getByRole("option", { name: "North" });
  const west = list.getByRole("option", { name: "West" });
  await west.hover();
  assert.equal(await style(west, "background-color"), "rgb(49, 94, 64)");
  await list.evaluate(element => element.focus());
  assert.equal(await style(north, "background-color"), "rgb(80, 102, 122)");
  await west.click();
  assert.equal(await direction.textContent(), "West");
  await dialog.getByRole("button", { name: "Switch popup material" }).click();
  assert.equal(await style(dialog, "background-color"), "rgb(52, 43, 34)");
  assert.equal(await style(dialog, "backdrop-filter"), "blur(0px)");
  await page.keyboard.press("Escape");
  assert.equal(await editor.evaluate(element => element === document.activeElement), true);

  await form.getByRole("button", { name: "Use plain theme" }).click();
  assert.equal(await style(card, "background-color"), "rgb(28, 41, 51)");
  assert.equal(await style(card, "border-width"), "0px");
  assert.equal(await style(card, "border-radius"), "0px");
  assert.equal(await style(trigger, "background-color"), "rgb(175, 206, 236)");
  assert.equal(await style(trigger, "min-height"), "30px");
  assert.equal(await style(trigger, "padding-inline-start"), "9px");
  assert.equal(await style(trigger, "font-size"), "14px");
  await form.getByRole("button", { name: "Use compact controls" }).click();
  assert.equal(await style(trigger, "min-height"), "25px");
  assert.equal(await style(trigger, "padding-inline-start"), "6px");
  await editor.click();
  assert.equal(await style(dialog, "background-color"), "rgb(36, 53, 66)");
  assert.equal(await style(dialog, "backdrop-filter"), "blur(0px)");
  await page.emulateMedia({ forcedColors: "active" });
  try {
    await direction.click();
    assert.equal(await style(list.getByRole("option", { name: "West" }), "outline-style"), "solid");
    await page.keyboard.press("Escape");
  } finally {
    await page.emulateMedia({ forcedColors: null });
  }
  await page.keyboard.press("Escape");
  await form.getByRole("button", { name: "Use migrated palette" }).click();
  assert.equal(await style(trigger, "background-color"), "rgb(51, 100, 136)");
  assert.equal(await style(trigger, "min-height"), "30px");
  assert.equal(await style(card, "background-color"), "rgb(59, 60, 112)");
  assert.equal(await style(card, "border-radius"), "12px");
  await editor.click();
  await translucent(dialog, [18, 52, 86], 191 / 255);
  await page.keyboard.press("Escape");

  await form.getByRole("button", { name: "Use FlatWhite" }).click();
  await translucent(trigger, [11, 132, 255], 217 / 255);
  await translucent(card, [48, 50, 58], 153 / 255);
  assert.equal(await style(trigger, "border-radius"), "8px");
  assert.equal(await style(field, "border-radius"), "8px");
  assert.equal(await style(card, "border-radius"), "14px");
  await editor.click();
  await translucent(dialog, [30, 30, 30], 204 / 255);
  assert.equal(await style(dialog, "border-radius"), "14px");
  await direction.click();
  assert.equal(await style(list, "border-radius"), "10px");
  assert.equal(await style(list.getByRole("option", { name: "West" }), "border-radius"), "5.4px");
  await page.keyboard.press("Escape");
  await page.keyboard.press("Escape");
  await form.getByRole("button", { name: "Switch mode" }).click();
  assert.equal(await style(trigger, "background-color"), "rgb(10, 132, 255)");
  await translucent(card, [255, 255, 255], 158 / 255);
  await trigger.hover();
  assert.equal(await style(trigger, "background-color"), "rgb(51, 149, 255)");

  assert.equal(await page.locator("body").evaluate(body => getComputedStyle(body).margin), "8px");
  console.log("Verified the packed React consumer's flat, framed and translucent recipes");
}
