import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { mkdtempSync, readFileSync, readdirSync, rmdirSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import test from "node:test";
import { fileURLToPath } from "node:url";
import { compileTheme } from "./compile-theme.mjs";
import { recipePalette } from "./compile-web-preset-variables.mjs";

const fixture = JSON.parse(readFileSync(new URL("fixtures/theme-author/switchyard.json", import.meta.url), "utf8"));

test("namespaced controls use bounded semantic paint and stable geometry", () => {
  const recipe = JSON.parse(readFileSync(new URL("../examples/harbor.json", import.meta.url)));
  const id = "community.audio.knob";
  const patch = recipe.recipes[id];
  recipe.modes.dark.lengths = { knobDiameter: { value: 48, unit: "dip" } };
  const { light, dark } = compileTheme(recipe).modes;
  assert.deepEqual(light.recipes[id].default, { fill: "surface", border: "panelBorder", text: "accent", size: 60 });
  assert.deepEqual(light.recipes[id].focus, { border: "focus" });
  assert.equal(dark.recipes[id].default.size, 48);
  assert.equal(dark.recipes[id + ".pointer"].pressed.fill, "tideDown");
  const withPart = (part, value) => ({ ...recipe, recipes: { [part]: value } });
  for (const name of ["knob", "audio.knob", "community..knob", "community.audio.knob.extra.extra.extra", "a.b.c#id", "__proto__.a.b"]) {
    assert.throws(() => compileTheme(withPart(name, patch)));
  }
  for (const bad of [
    { hover: { text: "accent" } }, { default: {} }, { default: { size: "unknown" } },
    { default: { size: "borderWidth" } }, { default: { text: "noSuchColor" } },
    { ...patch, hover: { radius: "radius" } }, { ...patch, focus: { run: true } },
    { ...patch, default: { backdropBlur: "blur" } },
  ]) assert.throws(() => compileTheme(withPart(id, bad)));
  assert.throws(() => compileTheme(withPart("button", patch)));
  const many = Object.fromEntries(Array.from({ length: 65 }, (_, i) => [id + i, patch]));
  assert.throws(() => compileTheme({ ...recipe, recipes: many }), /at most 64/);
});

test("desktop palette aliases resolve per mode and fail on missing or non-color roles", () => {
  const read = file => JSON.parse(readFileSync(new URL("../" + file, import.meta.url), "utf8"));
  const recipe = read("packages/ui-react/src/recipes/scifi.json");
  const { palette } = read("design/web-semantic-appearance.json").scifi;
  for (const mode of ["light", "dark"]) {
    const colors = recipePalette(recipe, mode, palette);
    assert.equal(colors.accent, recipe.modes[mode].colors.accent);
    assert.equal(colors["text-on-accent"], recipe.modes[mode].colors.onAccent);
    assert.notEqual(colors.accent, colors["text-on-accent"]);
  }
  delete recipe.modes.dark.colors.onAccent;
  assert.throws(() => recipePalette(recipe, "dark", palette), /palette role for text-on-accent/);
  recipe.modes.dark.colors.onAccent = "var(--other-scope)";
  assert.throws(() => recipePalette(recipe, "dark", palette), /palette role for text-on-accent/);
});

test("eight MyGo recipes, five original recipes and six React recipes keep their license boundaries", () => {
  const native = new URL("../packages/ui-native/themes/", import.meta.url);
  const originals = ["cove", "folio", "liquid-glass", "macos", "scifi"];
  const nativeOnly = ["cove", "folio"];
  const skins = [...nativeOnly, "scifi"];
  const files = path => readdirSync(new URL("../packages/" + path, import.meta.url)).filter(name => name.endsWith(".json")).sort();
  const all = [...originals, "retro", "mica", "acrylic"].sort();
  assert.deepEqual(files("ui-presets/recipes"), all.map(id => id + ".json"));
  assert.deepEqual(files("ui-react/src/recipes"), all.filter(id => !nativeOnly.includes(id)).map(id => id + ".json"));
  const license = readFileSync(new URL("../packages/ui-native/LICENSE", import.meta.url), "utf8");
  assert.ok(license.includes("SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only"));
  assert.ok(license.includes("NO CLAUDE EXCLUSION AND RESERVATION OF RIGHTS"));
  assert.ok(license.includes("GNU GENERAL PUBLIC LICENSE"));
  for (const dir of ["ui-presets/recipes", "ui-react/src/recipes"]) {
    assert.equal(readFileSync(new URL("../packages/" + dir + "/LICENSE-ORIGINALS", import.meta.url), "utf8"), license);
    assert.ok(!readdirSync(new URL("../packages/" + dir, import.meta.url)).includes("LICENSE-MIT"));
  }
  assert.deepEqual(readdirSync(native).filter(file => file.endsWith(".json")).sort(), originals.map(id => id + ".json"));
  for (const id of [...originals, "acrylic", "mica", "retro"]) {
    const source = id === "macos" ? "flatwhite" : id;
    const author = JSON.parse(readFileSync(new URL(`../design/theme-recipes/${source}.json`, import.meta.url)));
    assert.equal(author.id, id);
    assert.equal(author.license, originals.includes(id) ? "LicenseRef-MITNC-1.0 OR GPL-3.0-only" : "GPL-3.0-only");
    // Independent compilation must reproduce every copy without desktop data.
    const expected = JSON.stringify(compileTheme(author), null, 2) + "\n";
    const paths = ["ui-presets/recipes"];
    if (skins.includes(id)) {
      const source = JSON.parse(readFileSync(new URL(`../design/native-skins/${id}.json`, import.meta.url)));
      for (const dir of ["ui-presets/recipes", "ui-native/themes"]) {
        assert.deepEqual(JSON.parse(readFileSync(new URL(`../packages/${dir}/skins/${id}.json`, import.meta.url))), source);
      }
    }
    if (!nativeOnly.includes(id)) {
      paths.push("ui-react/src/recipes");
    }
    if (originals.includes(id)) paths.push("ui-native/themes");
    for (const path of paths) {
      assert.equal(readFileSync(new URL(`../packages/${path}/${id}.json`, import.meta.url), "utf8"), expected);
    }
  }
});

test("each mode resolves late aliases from its own token overrides", () => {
  const { modes } = compileTheme(fixture);
  assert.equal(modes.light.tokens.accent, "#245343");
  assert.equal(modes.dark.tokens.accent, "#edbd78");
  assert.equal(modes.light.tokens.radius, 3);
  assert.equal(modes.dark.tokens.radius, 10);
  assert.equal(modes.dark.tokens.popup, "#1e2c26ed");
  assert.equal(modes.dark.tokens.popupFallback, "#342b22");
  assert.equal(modes.dark.recipes.primaryButton.default.fill, "accent");
  assert.equal(modes.light.tokens.tabHeight, 26);
  assert.equal(modes.dark.tokens.tabHeight, 33);
  assert.equal(modes.dark.tokens.tabBorderWidth, 1);
  assert.equal(modes.light.recipes.tab.selected.fill, "menuSelected");
  assert.equal(modes.dark.recipes.tab.default.radius, 10);
  assert.deepEqual(modes.light.tokens.fontFamilies, ["Segoe UI", "Noto Sans", "sans-serif"]);
  assert.deepEqual(modes.dark.tokens.fontFamilies, ["Consolas", "Noto Sans Mono", "monospace"]);
  assert.deepEqual(modes.light.tokens.monospaceFontFamilies, ["Cascadia Mono", "monospace"]);
  assert.deepEqual(modes.dark.tokens.monospaceFontFamilies, ["Courier New", "monospace"]);
  const reordered = structuredClone(fixture);
  reordered.tokens.colors = Object.fromEntries(Object.entries(reordered.tokens.colors).reverse());
  assert.equal(JSON.stringify(compileTheme(reordered)), JSON.stringify(compileTheme(fixture)));
});

test("schema errors reject the whole document", () => {
  const invalid = [
    [source => { source.schemaVersion = 2; }, /schemaVersion/],
    [source => { source.tokens.lengths.corner.unit = "px"; }, /tokens\/lengths\/corner/],
    [source => { source.tokens.lengths.borderWidth.value = -1; }, /borderWidth/],
    [source => { source.tokens.lengths.fontSize = { value: 6, unit: "dip" }; }, /fontSize must be between/],
    [source => { source.tokens.fontFamilies = []; }, /fontFamilies/],
    [source => { source.tokens.fontFamilies = ["Segoe UI", "Segoe UI"]; }, /fontFamilies/],
    [source => { source.tokens.fontFamilies = ["url(https://example.test/font.woff)"]; }, /fontFamilies/],
    [source => { source.modes.light.fontFamilies = ["Segoe UI "]; }, /fontFamilies must contain trimmed names/],
    [source => { source.modes.dark.monospaceFontFamilies = ["Courier New "]; }, /monospaceFontFamilies must contain trimmed names/],
    [source => { source.tokens.monospaceFontFamilies = ["url(file:///test)"]; }, /monospaceFontFamilies/],
    [source => { source.tokens.lengths.tabHeight.value = 23; }, /tabHeight must be between/],
    [source => { source.tokens.lengths.tabBorderWidth.value = 9; }, /tabBorderWidth must be between/],
    [source => { source.tokens.blurStrength = 1.1; }, /blurStrength/],
    [source => { source.tokens.colors.accent = "url(file:///external.png)"; }, /tokens\/colors\/accent/],
    [source => { source.recipes.productAction = {}; }, /recipes/],
    [source => { source.recipes.primaryButton.hover.radius = "radius"; }, /recipes\/primaryButton\/hover/],
    [source => { source.recipes.primaryButton.default.gradient = { from: "accent", to: "focus", angle: 361 }; }, /gradient\/angle/],
    [source => { source.recipes.primaryButton.default.gradient = { from: "accent", to: "focus", angle: 135 }; }, /cannot combine gradient/],
    [source => { source.recipes.field.default = { gradient: { from: "accent", to: "focus", angle: 135 } }; }, /field.default does not support gradients/],
    [source => { source.tokens.backdropSaturation = 3.1; }, /backdropSaturation/],
    [source => { source.tokens.tabSurfaceOpacityReference = 0; }, /tabSurfaceOpacityReference/],
    [source => { source.tokens.tabSurfaceOpacityReference = 65; delete source.recipes.tab.default.fill; }, /tab opacity requires a solid default tab fill/],
    [source => { source.recipes.dialog.default.backdropBlur = "missing"; }, /unknown backdrop blur/],
    [source => { source.recipes.card.default.backdropBlur = "blur"; }, /card does not support backdrop blur/],
    [source => { source.recipes.window = { default: { opaqueFill: "missing" } }; }, /opaqueFill must reference an opaque color/],
    [source => { source.tokens.colors.badFallback = "#ffffff88"; source.recipes.window = { default: { opaqueFill: "badFallback" } }; }, /opaqueFill must reference an opaque color/],
    [source => { source.recipes.card.default.opaqueFill = "accent"; }, /card does not support opaqueFill/],
    [source => { source.tokens.typography = { action: { weight: 425, lineHeight: 1.2 } }; }, /typography\/action\/weight/],
    [source => { source.tokens.typography = { action: { weight: 600, lineHeight: 3 } }; }, /typography\/action\/lineHeight/],
    [source => { source.recipes.field.default = { typography: "missing" }; }, /unknown typography role/],
    [source => { source.recipes.card.default.typography = "action"; }, /has no library-owned text role|does not have a library-owned text role/],
    [source => { source.recipes.button = { default: { shadow: {x: 3, y: 3, blur: -1, color: "text"} } }; }, /shadow\/blur/],
    [source => { source.recipes.card.default.shadow = {x: 3, y: 3, blur: 0, color: "missing"}; }, /shadow uses unknown color/],
    [source => { source.recipes.primaryButton.default = { gradient: { from: "missing", to: "focus", angle: 135 } }; }, /gradient uses unknown color/],
    [source => { source.tokens.colors.popupFallback = "#abcdef44"; }, /popupFallback must be opaque/],
  ];
  for (const [edit, error] of invalid) {
    const source = structuredClone(fixture);
    edit(source);
    assert.throws(() => compileTheme(source), error);
  }
});

test("typography resolves the component role after mode overrides", () => {
  const source = structuredClone(fixture);
  source.tokens.typography = { action: { weight: 600, lineHeight: 1.25 } };
  source.modes.dark.typography = { action: { weight: 700, lineHeight: 1.4 } };
  source.recipes.primaryButton.default.typography = "action";
  const { modes } = compileTheme(source);
  assert.deepEqual(modes.light.recipes.primaryButton.default.typography, { weight: 600, lineHeight: 1.25 });
  assert.deepEqual(modes.dark.recipes.primaryButton.default.typography, { weight: 700, lineHeight: 1.4 });
});

test("backdrop strength inherits and can be turned off in one mode", () => {
  const source = JSON.parse(readFileSync(new URL("../design/theme-recipes/liquid-glass.json", import.meta.url), "utf8"));
  source.modes.dark.blurStrength = 0;
  const { modes } = compileTheme(source);
  assert.equal(modes.light.tokens.blur, 0.8);
  assert.equal(modes.light.tokens.blurStrength, 0.14);
  assert.equal(modes.dark.tokens.blur, 0.8);
  assert.equal(modes.dark.tokens.blurStrength, 0);
  assert.equal(modes.light.tokens.tabSurfaceOpacityReference, 65);
  assert.equal(modes.dark.tokens.tabSurfaceOpacityReference, 65);
});

test("unknown, cross-type and circular references are rejected", () => {
  const invalid = [
    [source => { delete source.tokens.colors.focus; }, /light has no color token "focus"/],
    [source => { source.tokens.lengths.radius.ref = "signal"; }, /light has no length token "signal"/],
    [source => { source.modes.dark.colors.signal = { ref: "accent" }; }, /dark color token cycle/],
    [source => { source.recipes.field.invalid.border = "missing"; }, /field.invalid.border uses unknown color "missing"/],
    [source => { source.recipes.tab.selected.fill = "missing"; }, /tab.selected.fill uses unknown color "missing"/],
    [source => { source.recipes.primaryButton.default.radius = "missing"; }, /primaryButton uses unknown radius "missing"/],
  ];
  for (const [edit, error] of invalid) {
    const source = structuredClone(fixture);
    edit(source);
    assert.throws(() => compileTheme(source), error);
  }
});

test("a rejected author edit preserves the last published compiler output", () => {
  const work = mkdtempSync(join(tmpdir(), "deziro-theme-compiler-"));
  const compiler = fileURLToPath(new URL("compile-theme.mjs", import.meta.url));
  const input = join(work, "author.json");
  const output = join(work, "compiled.json");
  try {
    writeFileSync(input, JSON.stringify(fixture));
    assert.equal(spawnSync(process.execPath, [compiler, input, output]).status, 0);
    const last = readFileSync(output, "utf8");
    assert.equal(spawnSync(process.execPath, [compiler, input, output, "--check"]).status, 0);
    writeFileSync(input, JSON.stringify({ ...fixture, schemaVersion: 2 }));
    const bad = spawnSync(process.execPath, [compiler, input, output], { encoding: "utf8" });
    assert.notEqual(bad.status, 0, bad.stderr);
    assert.match(bad.stderr, /schemaVersion/);
    assert.equal(readFileSync(output, "utf8"), last);
  } finally {
    rmSync(input, { force: true });
    rmSync(output, { force: true });
    rmdirSync(work);
  }
});
