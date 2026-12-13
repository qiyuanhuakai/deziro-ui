import assert from "node:assert/strict";

// Use the existing gallery browser and Vite server. The catalog must also
// work before any legacy preset styles have been loaded in this document.
export async function verifyCatalog(page, base) {
  const button = name => page.getByRole("button", { name, exact: true });
  const url = new URL("/packages/ui-react/showcase/", base);
  await page.setViewportSize({ width: 1080, height: 800 });
  await page.goto(url.href);
  await page.getByRole("heading", { name: "Component library" }).waitFor();
  for (const [name, command] of [["React", "pnpm install --frozen-lockfile"], ["Native", "go mod verify"]]) {
    await button(name + " starter").click();
    const dialog = page.getByRole("dialog");
    assert.ok((await dialog.innerText()).includes(command));
    await button("Close").click();
    await dialog.waitFor({ state: "hidden" });
  }

  const filter = page.getByRole("searchbox");
  await filter.fill("Inputs.Combo");
  await page.locator("summary").filter({ hasText: "ComboBox" }).click();
  await page.getByRole("heading", { name: "Theme and states" }).waitFor();
  await filter.fill("ItemCard");
  assert.ok(await page.getByRole("tab", { name: /Patterns/, selected: true }).count());
  await page.locator("summary").filter({ hasText: "ItemCardMeta" }).waitFor();
  await filter.fill("");

  // Browser line metrics can exceed min-height. Compare the rendered boxes,
  // along with the scoped properties, in both densities for every preview.
  const measure = element => {
    const css = getComputedStyle(element);
    return [element.getBoundingClientRect().height, css.fontFamily, css.fontSize, css.fontWeight, css.lineHeight,
      css.letterSpacing, css.paddingInlineStart, css.borderRadius, css.color, css.backgroundColor];
  };
  const field = page.getByRole("textbox", { name: "Book title" });
  const combo = page.locator(".preview-scope .deziro-combo-box__control");
  const themes = ["Harbor", "FlatWhite", "Liquid Glass", "Retro", "Acrylic", "Mica", "Sci-Fi"];
  for (const theme of themes) {
    await button("Theme").click();
    await page.getByRole("option", { name: theme, exact: true }).click();
    for (const mode of ["light", "dark"]) {
      for (const density of ["comfortable", "compact"]) {
        await page.locator(`.preview-scope[data-mode="${mode}"][data-density="${density}"]`).waitFor();
        assert.deepEqual(await combo.evaluate(measure), await field.evaluate(measure), `${theme}/${mode}/${density}`);
        await button("Compact").click();
      }
      await button(mode === "light" ? "Dark mode" : "Light mode").click();
    }
  }
  await button("Dark mode").click();
  await button("Compact").click();
  await page.locator('[data-deziro-theme="scifi"][data-mode="dark"][data-density="compact"]').waitFor();
  await page.setViewportSize({ width: 345, height: 800 });
  assert.ok(await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth));
  await page.getByRole("combobox", { name: "Shelf" }).click();
  await page.getByRole("option", { name: "Reading", exact: true }).click();
  await button("Save book").click();
  await button("Save").click();
  await page.getByRole("status").filter({ hasText: /to Reading/ }).waitFor();
  await page.getByRole("link", { name: "Migration gallery" }).click();
  await page.locator("main.showcase > section[data-fixture]").first().waitFor();
  console.log("Verified the component catalog, starters, 28 ComboBox/Field pairs, portable preview and migration link");
}
