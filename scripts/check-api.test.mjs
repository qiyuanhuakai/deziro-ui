// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

import { test } from "node:test";
import assert from "node:assert/strict";
import { compareSurface } from "./check-api.mjs";

test("API guard checks existing interfaces, signatures, export paths and additions", () => {
  const before = { "desktop.Styles": "type interface{Button()}", "export ./controls": "entry",
    "theme.d.ts#Theme": "type Theme = string", "Kit.Button": "func()" };
  const after = { "desktop.Styles": "type interface{Button(); New()}", "theme.d.ts#Theme": "type Theme = number",
    "Kit.Button": "pointer func()", "Kit.Card": "func()" };
  assert.deepEqual(compareSurface(before, after), [
    "changed Kit.Button", "added Kit.Card", "changed desktop.Styles", "removed export ./controls", "changed theme.d.ts#Theme",
  ]);
  assert.deepEqual(compareSurface(before, Object.fromEntries(Object.entries(before).reverse())), []);
});
