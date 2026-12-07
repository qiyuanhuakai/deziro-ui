import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { createHash } from "node:crypto";
import { mkdtempSync, readFileSync, rmdirSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import test from "node:test";
import { fileURLToPath } from "node:url";
import { compileTheme } from "./compile-theme.mjs";
import { reviewLegacyTheme } from "./review-legacy-theme.mjs";

const fixture = readFileSync(new URL("fixtures/theme-author/legacy-rail-sample.json", import.meta.url), "utf8");
const source = JSON.parse(fixture);
const base = {
  ...JSON.parse(readFileSync(new URL("fixtures/theme-author/plain.json", import.meta.url), "utf8")),
  id: "mica",
};

test("convert light and dark roles with computed CSS inheritance and a readable base fallback", () => {
  const before = JSON.stringify(base);
  const result = reviewLegacyTheme(fixture, base);
  assert.equal(result.status, "partial");
  assert.deepEqual(result.diagnostics.map(item => [item.kind, item.line]),
    [["at-rule", 4], ["selector", 5], ["custom-property", 3]]);
  assert.equal(result.legacy.sourceSha256, createHash("sha256").update(fixture).digest("hex"));
  assert.equal(result.recipe.id, source.id);
  assert.equal(result.recipe.author, source.author);
  assert.equal(result.recipe.license, "NOASSERTION");
  assert.equal(JSON.stringify(base), before);
  const theme = compileTheme(result.recipe);
  assert.equal(theme.modes.light.tokens.accent, "#294463");
  assert.equal(theme.modes.dark.tokens.accent, "#336488");
  assert.equal(theme.modes.dark.tokens.radius, 12);
  assert.equal(theme.modes.dark.tokens.popup, "#123456bf");
  assert.equal(theme.modes.dark.tokens.popupFallback, "#1c2933");
  assert.equal(theme.modes.dark.tokens.controlHeight, 30);
  assert.equal(theme.modes.dark.colors[theme.modes.dark.recipes.card.default.fill], "#3b3c70");
  assert.equal(theme.modes.light.colors[theme.modes.light.recipes.card.default.fill], "#fafbfd");
});

test("replace an authored card gradient only for a valid legacy panel fill", () => {
  const card = {
    default: { gradient: { from: "surface", to: "popup", angle: 120 }, border: "border" },
  };
  const button = {
    ...base.recipes.button,
    hover: { gradient: { from: "cardFillFrom", to: "cardFill", angle: 45 } },
  };
  const tokens = { ...base.tokens, colors: { ...base.tokens.colors, cardFillFrom: "#ccddee", cardFill: "#aabbcc" } };
  const gradientBase = { ...base, tokens, recipes: { ...base.recipes, card, button } };
  const original = structuredClone(gradientBase);
  const review = css => reviewLegacyTheme(JSON.stringify({ ...source, css }), gradientBase);
  const darkOverride = ":root.theme-custom.dark-mode { --dc-surface-panel: #203127; }";
  const singleMode = review(darkOverride);
  assert.equal(singleMode.status, "convertible");
  const single = compileTheme(singleMode.recipe);
  for (const [mode, expected] of Object.entries({ dark: ["#203127", "#203127"], light: ["#fafbfd", "#f8f9fc"] })) {
    const { colors, recipes } = single.modes[mode];
    const { from, to, angle } = recipes.card.default.gradient;
    assert.deepEqual([colors[from], colors[to]], expected);
    assert.equal(angle, 120);
    assert.equal(recipes.card.default.border, "border");
    assert.deepEqual(recipes.button.hover, button.hover);
    assert.equal(colors.cardFillFrom, "#ccddee");
    assert.equal(colors.cardFill, "#aabbcc");
  }

  const bothModes = review(darkOverride + "\n:root.theme-custom.light-mode { --dc-surface-panel: #e1ebe1; }");
  assert.equal(bothModes.status, "convertible");
  const both = compileTheme(bothModes.recipe);
  for (const [mode, expected] of Object.entries({ dark: "#203127", light: "#e1ebe1" })) {
    const { colors, recipes } = both.modes[mode];
    assert.equal(colors[recipes.card.default.fill], expected);
    assert.equal(recipes.card.default.gradient, undefined);
    assert.equal(recipes.card.default.border, "border");
    assert.deepEqual(recipes.button.hover, button.hover);
    assert.equal(colors.cardFill, "#aabbcc");
  }

  const rejected = review(":root.theme-custom { --dc-accent: #456789; --dc-surface-panel: red; }");
  assert.equal(rejected.status, "partial");
  assert.ok(rejected.diagnostics.some(issue => issue.property === "--dc-surface-panel"));
  assert.deepEqual(rejected.recipe.recipes.card, card);
  assert.deepEqual(gradientBase, original);
});

test("resolve simple fallback and cascade, and reject ambiguous CSS instead of evaluating it", () => {
  const review = css => reviewLegacyTheme(JSON.stringify({ ...source, css }), base);
  const converted = review(`
    :root.theme-custom { --dc-accent: var(--missing, #456789) !important; --dc-text-on-accent: var(--dc-text-primary); }
    :root.theme-custom.dark-mode { --dc-accent: #aa0011; }
    body.theme-custom.light-mode { --dc-accent: #00aa11; --dc-surface-input: #4568; }
  `);
  assert.equal(converted.status, "convertible");
  const theme = compileTheme(converted.recipe);
  assert.equal(theme.modes.light.tokens.accent, "#00aa11");
  assert.equal(theme.modes.dark.tokens.accent, "#456789");
  assert.equal(theme.modes.dark.tokens.onAccent, "#edf3f9");
  assert.equal(theme.modes.light.tokens.surface, "#44556688");
  assert.equal(theme.modes.light.tokens.popupFallback, "#fafbfd");

  const invalid = review(`:root.theme-custom {
    --dc-accent: var(--loop); --loop: var(--dc-accent);
    --dc-radius: calc(2em + 1px);
    --dc-surface-panel: rgb(1, 2 3);
    --dc-surface-raised: url(file:///not-a-palette.png);
  }`);
  assert.equal(invalid.status, "blocked");
  assert.equal(invalid.recipe, null);
  assert.ok(invalid.diagnostics.some(item => item.message.includes("Cyclic")));
  assert.ok(invalid.diagnostics.some(item => item.property === "--dc-radius"));
  assert.ok(invalid.diagnostics.some(item => item.property === "--dc-surface-raised"));
  assert.equal(review(":root.theme-custom { --dc-accent: #345678").diagnostics[0].kind, "syntax");
  assert.throws(() => reviewLegacyTheme(fixture, { ...base, id: "retro" }), /base ID/);
  for (const bad of [{ id: "slug\n" }, { name: "line\nbreak" }, { description: {} }]) {
    assert.throws(() => reviewLegacyTheme(JSON.stringify({ ...source, ...bad }), base), /DezirClip CSS theme export/);
  }
});

test("a review can never replace the exported CSS, its base, or an earlier review", () => {
  const work = mkdtempSync(join(tmpdir(), "deziro-legacy-theme-"));
  const cli = fileURLToPath(new URL("review-legacy-theme.mjs", import.meta.url));
  const legacy = join(work, "theme.json");
  const inputBase = join(work, "base.json");
  const output = join(work, "review.json");
  try {
    writeFileSync(legacy, fixture);
    const baseContents = JSON.stringify(base);
    writeFileSync(inputBase, baseContents);
    for (const path of [legacy, inputBase]) {
      assert.notEqual(spawnSync(process.execPath, [cli, legacy, inputBase, path]).status, 0);
    }
    assert.equal(readFileSync(legacy, "utf8"), fixture);
    assert.equal(readFileSync(inputBase, "utf8"), baseContents);
    const result = spawnSync(process.execPath, [cli, legacy, inputBase, output], { encoding: "utf8" });
    assert.equal(result.status, 0, result.stderr);
    const previous = readFileSync(output, "utf8");
    writeFileSync(legacy, JSON.stringify({ ...source, css: ":root.theme-custom { --dc-accent: #1f007f }" }));
    assert.notEqual(spawnSync(process.execPath, [cli, legacy, inputBase, output]).status, 0);
    assert.equal(readFileSync(output, "utf8"), previous);
  } finally {
    for (const path of [legacy, inputBase, output]) rmSync(path, { force: true });
    rmdirSync(work);
  }
});
