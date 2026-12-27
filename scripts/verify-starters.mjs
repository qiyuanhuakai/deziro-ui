// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only
import assert from "node:assert/strict";
import { copyFileSync, cpSync, mkdirSync, readFileSync } from "node:fs";
import { join } from "node:path";
import { compileTheme } from "./compile-theme.mjs";

const example = path => new URL(`../examples/${path}`, import.meta.url);

function verifyTheme(path) {
  const json = name => JSON.parse(readFileSync(example(name), "utf8"));
  assert.deepEqual(json(path), compileTheme(json("harbor.json")), `Regenerate examples/${path} from examples/harbor.json`);
}

// Copy only starter sources. The surrounding temporary projects provide the
// candidate dependencies. Their own lockfiles pin a separately runnable release.
export function stageReactStarter(consumer) {
  verifyTheme("react/src/theme.json");
  mkdirSync(join(consumer, "starter"));
  cpSync(example("react/src"), join(consumer, "starter/src"), { recursive: true });
  copyFileSync(example("react/index.html"), join(consumer, "starter/index.html"));
}

export function stageNativeStarter(workspace) {
  verifyTheme("native/theme.json");
  mkdirSync(join(workspace, "starter"));
  cpSync(example("native/cmd"), join(workspace, "starter/cmd"), { recursive: true });
  for (const file of ["main.go", "main_test.go", "theme.json"]) {
    copyFileSync(example(`native/${file}`), join(workspace, "starter", file));
  }
}

export async function verifyReadingList(page, url) {
  await page.goto(url);
  const input = page.getByRole("textbox", { name: "Book title" });
  const button = name => page.getByRole("button", { name, exact: true });
  const books = page.getByRole("listitem");
  const pick = async name => {
    await button("List actions").click();
    await page.getByRole("menuitem", { name }).click();
  };
  await input.fill("Night sky");
  await button("Dark mode").click();
  assert.equal(await input.inputValue(), "Night sky");
  assert.equal(await page.locator("[data-deziro-theme]").getAttribute("data-mode"), "dark");
  await button("Add book").click();
  assert.equal(await books.last().textContent(), "Night sky");
  await input.fill("Night sky");
  assert.equal(await button("Add book").isDisabled(), true);
  await input.fill("");
  await pick("Reverse order");
  assert.equal(await books.first().textContent(), "Night sky");
  await pick("Clear list");
  await button("Cancel").waitFor();
  assert.ok(await button("Cancel").evaluate(node => node === document.activeElement));
  await page.keyboard.press("Escape");
  assert.equal(await books.count(), 3);
  await pick("Clear list");
  await button("Clear books").click();
  await page.getByText("No books yet").waitFor();
  assert.equal(await books.count(), 0);
  console.log("Verified reading list form, theme switch, list order, menu and confirmation");
}
