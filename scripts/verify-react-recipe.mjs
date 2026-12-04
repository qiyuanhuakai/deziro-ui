import assert from "node:assert/strict";

export async function verifyReactRecipe(page) {
  const form = page.getByRole("region", { name: "Switchyard project form" });
  const trigger = form.getByRole("button", { name: "Apply signal" });
  const disabled = form.getByRole("button", { name: "Signal offline" });
  const field = form.getByRole("textbox", { name: "Track number" });
  const style = (target, property) => target.evaluate((element, name) => getComputedStyle(element).getPropertyValue(name), property);
  assert.equal(await style(trigger, "background-color"), "rgb(36, 83, 67)");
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
  console.log("Verified a generated theme's controls in both modes in the packed React consumer");
}
