import assert from "node:assert/strict";

const builtinNames = ["FlatWhite", "Liquid Glass", "Sci-Fi", "Retro", "Mica", "Acrylic"];
const tabMetrics = {
  FlatWhite: [31, 2, 9],
  "Liquid Glass": [31, 2, 9],
  "Sci-Fi": [26, 1, 2],
  Retro: [29, 2, 0],
  Mica: [29, 1, 6],
  Acrylic: [29, 1, 6],
};
const windowTreatments = {
  FlatWhite: [12, "blur(0px)", false, false],
  "Liquid Glass": [14, "blur(0.8px) opacity(0.14)", false, false],
  "Sci-Fi": [7, "blur(0px)", true, true],
  Retro: [0, "blur(0px)", false, true],
  Mica: [8, "blur(20px) saturate(1.4)", false, false],
  Acrylic: [8, "blur(40px) saturate(2.2)", false, false],
};
const fontWeights = {
  FlatWhite: [600, 600, 700, 500],
  "Liquid Glass": [600, 600, 700, 500],
  "Sci-Fi": [700, 600, 700, 600],
  Retro: [700, 700, 700, 600],
  Mica: [600, 600, 600, 500],
  Acrylic: [600, 600, 600, 500],
};

function rgba(color) {
  const match = color.match(/^rgba?\((\d+), (\d+), (\d+)(?:, ([\d.]+))?\)$/);
  assert.ok(match, `Unsupported browser color: ${color}`);
  return [...match.slice(1, 4).map(Number), match[4] === undefined ? 1 : Number(match[4])];
}

function luminance(rgb) {
  const linear = rgb.map(value => {
    const component = value / 255;
    return component <= 0.04045 ? component / 12.92 : ((component + 0.055) / 1.055) ** 2.4;
  });
  return 0.2126 * linear[0] + 0.7152 * linear[1] + 0.0722 * linear[2];
}

function contrast(foreground, background) {
  const ink = foreground.slice(0, 3).map((value, channel) =>
    value * foreground[3] + background[channel] * (1 - foreground[3]));
  const a = luminance(ink) + 0.05;
  const b = luminance(background) + 0.05;
  return Math.max(a, b) / Math.min(a, b);
}

async function paintSamples(page, locator, points = [[0.25, 0.5], [0.5, 0.5], [0.75, 0.5]]) {
  const png = await locator.screenshot({ scale: "css", caret: "hide",
    style: "* { -webkit-text-fill-color: transparent !important; text-shadow: none !important; }" });
  return page.evaluate(async ({ bytes, points }) => {
    const image = new Image();
    image.src = `data:image/png;base64,${bytes}`;
    await image.decode();
    const canvas = document.createElement("canvas");
    canvas.width = image.width;
    canvas.height = image.height;
    const pixels = canvas.getContext("2d");
    pixels.drawImage(image, 0, 0);
    return points.map(([x, y]) => Array.from(
      pixels.getImageData(Math.floor(x * image.width), Math.floor(y * image.height), 1, 1).data.slice(0, 3)));
  }, { bytes: png.toString("base64"), points });
}

export async function verifyScopedContrast(page) {
  const form = page.getByRole("region", { name: "Switchyard project form" });
  const scope = form.locator("..");
  const windowSurface = scope.locator(".recipe-window-sample");
  const trigger = form.getByRole("button", { name: "Apply signal" });
  const field = form.getByRole("textbox", { name: "Track number" });
  const card = form.getByRole("article", { name: "Signal card" });
  const editor = form.getByRole("button", { name: "Open signal editor" });
  const views = form.getByRole("tablist", { name: "Signal views" });
  const overview = views.getByRole("tab", { name: "Overview" });
  const details = views.getByRole("tab", { name: "Details" });
  const dialog = page.getByRole("dialog", { name: "Signal editor" });
  const title = dialog.getByRole("heading", { name: "Signal editor" });
  const headingColors = [];
  const measurements = [];
  async function assertTypography(locator, weight, height, name) {
    const font = await locator.evaluate(element => {
      const style = getComputedStyle(element);
      return [Number(style.fontWeight), parseFloat(style.lineHeight) / parseFloat(style.fontSize)];
    });
    assert.equal(font[0], weight, `${name} font weight`);
    assert.ok(Math.abs(font[1] - height) < .01, `${name} line height ${font[1]}, expected ${height}`);
  }
  const background = color => page.locator("body").evaluate((body, backgroundColor) => {
    body.style.backgroundColor = backgroundColor;
  }, color);
  const textContrast = async (locator, name, theme, mode) => {
    const style = await locator.evaluate(element => {
      const computed = getComputedStyle(element);
      return { color: computed.color, background: computed.backgroundColor, image: computed.backgroundImage };
    });
    const foreground = rgba(style.color);
    const fill = rgba(style.background);
    const samples = fill[3] === 1 && style.image === "none" ? [fill.slice(0, 3)] : await paintSamples(page, locator);
    measurements.push({ theme, mode, name, minimum: 4.5,
      ratio: Math.min(...samples.map(sample => contrast(foreground, sample))) });
  };

  try {
    await field.fill("204");
    for (const theme of builtinNames) {
      await form.getByRole("button", { name: `Use ${theme}`, exact: true }).click();
      for (const mode of ["light", "dark"]) {
        if (await scope.getAttribute("data-mode") !== mode) {
          await form.getByRole("button", { name: "Switch mode", exact: true }).click();
        }
        const canvasColor = await scope.evaluate(element => getComputedStyle(element).getPropertyValue("--deziro-background"));
        await background(canvasColor);
        const badges = await form.locator(".deziro-status-badge").evaluateAll(nodes => nodes.map(node => {
          const paint = getComputedStyle(node);
          return [node.textContent, paint.color, paint.backgroundColor, getComputedStyle(node.firstElementChild).backgroundColor];
        }));
        assert.deepEqual(badges.map(item => item[0]), ["Healthy", "Waiting"]);
        assert.equal(badges[0][3], "rgb(52, 199, 89)");
        for (const [label, text, fill] of badges) {
          assert.equal(rgba(fill)[3], 1);
          assert.equal(rgba(text)[3], 1);
          measurements.push({ theme, mode, label, minimum: 4.5, ratio: contrast(rgba(text), rgba(fill)) });
        }
        const windowPaint = await windowSurface.evaluate(element => {
          const style = getComputedStyle(element);
          return [parseFloat(style.borderTopLeftRadius), style.backdropFilter,
            style.backgroundImage.includes("gradient"), style.boxShadow !== "none"];
        });
        assert.deepEqual(windowPaint, windowTreatments[theme], `${theme} ${mode} window geometry and paint`);
        await textContrast(windowSurface, "window text", theme, mode);
        const [actionWeight, tabWeight, titleWeight, optionWeight] = fontWeights[theme];
        await assertTypography(trigger, actionWeight, 1.25, `${theme} ${mode} primary button`);
        await assertTypography(overview, tabWeight, 1.25, `${theme} ${mode} tab`);
        await assertTypography(field, 400, 1.4, `${theme} ${mode} field`);
        await page.mouse.move(0, 0);
        await textContrast(trigger, "primary button", theme, mode);
        await trigger.hover();
        await textContrast(trigger, "hovered primary button", theme, mode);
        await page.mouse.down();
        try { await textContrast(trigger, "pressed primary button", theme, mode); }
        finally { await page.mouse.up(); }
        await page.mouse.move(0, 0);
        await textContrast(field, "field value", theme, mode);
        const metrics = await overview.evaluate(tab => {
          const style = getComputedStyle(tab);
          return [style.minHeight, style.borderTopWidth, style.borderTopLeftRadius].map(parseFloat);
        });
        assert.deepEqual(metrics, tabMetrics[theme], `${theme} ${mode} tab metrics`);
        await textContrast(overview, "selected tab", theme, mode);
        await textContrast(details, "unselected tab", theme, mode);
        if (theme === "Liquid Glass") {
          const toggleOpacity = form.getByRole("button", { name: "Toggle tab surface opacity", exact: true });
          const backgroundColor = locator => locator.evaluate(tab => getComputedStyle(tab).backgroundColor);
          const selectedPaint = await backgroundColor(overview);
          const defaultPaint = await backgroundColor(details);
          await toggleOpacity.click();
          assert.equal(rgba(await backgroundColor(details))[3], 0, `${mode} transparent tab`);
          assert.equal(await backgroundColor(overview), selectedPaint, `${mode} selected tab ignores surface opacity`);
          await toggleOpacity.click();
          assert.equal(await backgroundColor(details), defaultPaint);
        }
        await field.focus();
        const focus = await field.evaluate(element => {
          const { outlineColor, outlineStyle, outlineWidth, outlineOffset } = getComputedStyle(element);
          const field = element.getBoundingClientRect();
          const card = element.closest(".deziro-card").getBoundingClientRect();
          const distance = parseFloat(outlineWidth) + parseFloat(outlineOffset) + 1;
          const y = (field.top + field.height / 2 - card.top) / card.height;
          return { outlineColor, outlineStyle, outlineWidth,
            points: [[(field.left - distance - card.left) / card.width, y],
              [(field.right + distance - card.left) / card.width, y]] };
        });
        assert.equal(focus.outlineStyle, "solid");
        assert.ok(parseFloat(focus.outlineWidth) > 0);
        assert.ok(focus.points.every(([x, y]) => x > 0 && x < 1 && y > 0 && y < 1));
        const surrounding = await paintSamples(page, card, focus.points);
        measurements.push({ theme, mode, name: "field focus outline", minimum: 3,
          ratio: Math.min(...surrounding.map(sample => contrast(rgba(focus.outlineColor), sample))) });
        await editor.click();
        await dialog.waitFor();
        await assertTypography(title, titleWeight, 1.2, `${theme} ${mode} dialog title`);
        await textContrast(title, "dialog title", theme, mode);
        await dialog.getByRole("button", { name: "Track direction", exact: true }).click();
        const list = dialog.getByRole("listbox", { name: "Track direction" });
        await assertTypography(list.getByRole("option", { selected: true }), optionWeight, 1.25, `${theme} ${mode} option`);
        await textContrast(list.getByRole("option", { selected: true }), "selected menu item", theme, mode);
        await textContrast(list.getByRole("option", { selected: false }), "unselected menu item", theme, mode);
        await page.keyboard.press("Escape");
        if (theme === "Liquid Glass") {
          await background(mode === "dark" ? "#fff" : "#000");
          const text = await title.evaluate(element => getComputedStyle(element).color);
          const pixels = await paintSamples(page, title);
          headingColors.push({ theme, mode, name: "dialog title on opposite canvas",
            ratio: Math.min(...pixels.map(sample => contrast(rgba(text), sample))) });
          measurements.push({ ...headingColors.at(-1), minimum: 4.5 });
          const switchMaterial = dialog.getByRole("button", { name: "Switch popup material", exact: true });
          await switchMaterial.click();
          const fallback = await dialog.evaluate(element => getComputedStyle(element).backgroundColor);
          assert.equal(rgba(fallback)[3], 1, `${theme} ${mode} opaque dialog fill`);
          const windowFallback = await windowSurface.evaluate(element => {
            const style = getComputedStyle(element);
            return [style.backgroundColor, style.backdropFilter];
          });
          assert.equal(rgba(windowFallback[0])[3], 1, `${mode} opaque window fill`);
          assert.equal(windowFallback[1], "blur(0px)");
          await textContrast(title, "opaque dialog title on opposite canvas", theme, mode);
          await switchMaterial.click();
        }
        await page.keyboard.press("Escape");
      }
    }
  } finally {
    await background("");
  }
  await page.emulateMedia({ forcedColors: "active" });
  try {
    const { fill, ink, backdrop, shadow } = await windowSurface.evaluate(element => {
      const style = getComputedStyle(element);
      return { fill: style.backgroundColor, ink: style.color, backdrop: style.backdropFilter, shadow: style.boxShadow };
    });
    assert.equal(rgba(fill)[3], 1);
    assert.ok(contrast(rgba(ink), rgba(fill)) >= 4.5);
    assert.equal(backdrop, "none");
    assert.equal(shadow, "none");
  } finally {
    await page.emulateMedia({ forcedColors: null });
  }
  const below = measurements.filter(sample => sample.ratio < sample.minimum);
  const lowest = minimum => measurements.filter(sample => sample.minimum === minimum)
    .reduce((previous, sample) => sample.ratio < previous.ratio ? sample : previous);
  console.log("Scoped recipe contrast", JSON.stringify({ samples: measurements.length, below,
    text: lowest(4.5), focus: lowest(3), autoBackdrop: headingColors }));
  assert.deepEqual(below, [], "Scoped controls must retain readable text and visible field focus");
}

async function verifyAuthoredTabs(page, form, style) {
  const tabs = form.getByRole("tablist", { name: "Signal views" });
  const overview = tabs.getByRole("tab", { name: "Overview" });
  const details = tabs.getByRole("tab", { name: "Details" });
  const offline = tabs.getByRole("tab", { name: "Offline" });
  assert.equal(await style(overview, "min-height"), "26px");
  assert.equal(await style(overview, "border-top-width"), "3px");
  assert.equal(await style(overview, "background-color"), "rgb(179, 194, 238)");
  assert.equal(await style(details, "background-color"), "rgb(247, 251, 248)");
  await details.hover();
  assert.equal(await style(details, "background-color"), "rgb(198, 223, 182)");
  await page.mouse.down();
  try {
    assert.equal(await style(details, "background-color"), "rgb(17, 56, 42)");
  } finally {
    await page.mouse.up();
  }
  await offline.hover();
  assert.equal(await style(offline, "background-color"), "rgb(205, 219, 211)");
  assert.ok(await offline.isDisabled());
  assert.equal(await details.getAttribute("aria-selected"), "true");
  assert.equal(await style(details, "background-color"), "rgb(179, 194, 238)");
  await details.press("ArrowLeft");
  await overview.press("Enter");
  assert.equal(await overview.getAttribute("aria-selected"), "true");
  assert.equal(await style(overview, "outline-color"), "rgb(38, 62, 188)");
  assert.equal(await style(overview, "outline-style"), "solid");
  console.log("Verified independently authored tab sizes, paint, action and focus");
}

export async function verifyReactRecipe(page) {
  const form = page.getByRole("region", { name: "Switchyard project form" });
  const trigger = form.getByRole("button", { name: "Apply signal" });
  const disabled = form.getByRole("button", { name: "Signal offline" });
  const field = form.getByRole("textbox", { name: "Track number" });
  const code = form.getByRole("textbox", { name: "Signal code" });
  const search = form.getByRole("textbox", { name: "Find a signal" });
  const card = form.getByRole("article", { name: "Signal card" });
  const style = (target, property) => target.evaluate((element, name) => getComputedStyle(element).getPropertyValue(name), property);
  const fonts = async target => (await style(target, "font-family"))
    .split(",").map(family => family.trim().replace(/^['"]|['"]$/g, ""));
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
  assert.deepEqual(await fonts(trigger), ["Segoe UI", "Noto Sans", "sans-serif"]);
  assert.deepEqual(await fonts(field), await fonts(trigger));
  assert.deepEqual(await fonts(code), ["Cascadia Mono", "monospace"]);
  await form.evaluate(element => element.parentElement.style.setProperty("--deziro-font-family-override", "Georgia, serif"));
  assert.deepEqual(await fonts(trigger), ["Georgia", "serif"]);
  assert.deepEqual(await fonts(field), await fonts(trigger));
  assert.deepEqual(await fonts(code), ["Cascadia Mono", "monospace"]);
  await form.evaluate(element => element.parentElement.style.setProperty("--deziro-font-monospace-override", '"Courier New", monospace'));
  assert.deepEqual(await fonts(code), ["Courier New", "monospace"]);
  assert.deepEqual(await fonts(field), ["Georgia", "serif"]);
  await form.evaluate(element => {
    element.parentElement.style.removeProperty("--deziro-font-family-override");
    element.parentElement.style.removeProperty("--deziro-font-monospace-override");
  });
  assert.deepEqual(await fonts(code), ["Cascadia Mono", "monospace"]);
  assert.deepEqual(await fonts(trigger), ["Segoe UI", "Noto Sans", "sans-serif"]);
  await verifyAuthoredTabs(page, form, style);
  await trigger.hover();
  assert.equal(await style(trigger, "background-color"), "rgb(52, 109, 85)");
  await page.mouse.down();
  assert.equal(await style(trigger, "background-color"), "rgb(17, 56, 42)");
  await page.mouse.up();
  await disabled.hover();
  assert.equal(await style(disabled, "background-color"), "rgb(205, 219, 211)");
  assert.equal(await style(field, "border-top-color"), "rgb(173, 36, 73)");
  assert.equal(await style(search, "border-radius"), await style(field, "border-radius"));
  await field.focus();
  assert.equal(await style(field, "outline-color"), "rgb(38, 62, 188)");
  await form.getByRole("button", { name: "Switch mode" }).click();
  const darkTab = form.getByRole("tab", { name: "Overview" });
  assert.equal(await style(darkTab, "border-top-width"), "1px");
  assert.equal(await style(darkTab, "min-height"), "33px");
  assert.equal(await style(darkTab, "background-color"), "rgb(80, 102, 122)");
  assert.equal(await style(trigger, "background-color"), "rgb(237, 189, 120)");
  assert.equal(await style(trigger, "border-radius"), "10px");
  assert.equal(await style(field, "border-top-color"), "rgb(255, 160, 174)");
  assert.equal(await style(search, "border-radius"), await style(field, "border-radius"));
  assert.equal(await style(card, "background-color"), "rgb(55, 66, 49)");
  assert.deepEqual(await fonts(trigger), ["Consolas", "Noto Sans Mono", "monospace"]);
  assert.deepEqual(await fonts(code), ["Courier New", "monospace"]);

  const editor = page.getByRole("button", { name: "Open signal editor" });
  await editor.click();
  const dialog = page.getByRole("dialog", { name: "Signal editor" });
  await dialog.waitFor();
  assert.deepEqual(await fonts(dialog), await fonts(trigger));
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
  assert.deepEqual(await fonts(code), ["monospace"]);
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
  await translucent(trigger, [11, 132, 255], 240 / 255);
  await translucent(card, [48, 50, 58], 153 / 255);
  assert.equal(await style(trigger, "border-radius"), "8px");
  assert.equal(await style(field, "border-radius"), "8px");
  assert.equal(await style(search, "border-radius"), "8px");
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

  await form.getByRole("button", { name: "Use Liquid Glass" }).click();
  assert.equal(await style(field, "border-radius"), "10px");
  await translucent(card, [255, 255, 255], 128 / 255);
  await editor.click();
  await translucent(dialog, [255, 255, 255], 166 / 255);
  assert.equal(await style(dialog, "border-radius"), "16px");
  assert.equal(await style(dialog, "backdrop-filter"), "blur(0.8px) opacity(0.14)");
  await page.keyboard.press("Escape");
  await form.getByRole("button", { name: "Switch mode" }).click();
  await translucent(card, [29, 33, 42], 199 / 255);
  await editor.click();
  await translucent(dialog, [15, 18, 24], 166 / 255);
  assert.equal(await style(dialog, "backdrop-filter"), "blur(0.8px) opacity(0.14)");
  await dialog.getByRole("button", { name: "Switch popup material" }).click();
  assert.equal(await style(dialog, "background-color"), "rgb(39, 51, 75)");
  assert.equal(await style(dialog, "backdrop-filter"), "blur(0px)");
  await page.keyboard.press("Escape");

  await form.getByRole("button", { name: "Use Sci-Fi" }).click();
  const darkGradient = "linear-gradient(135deg, rgb(89, 240, 255), rgb(66, 174, 255))";
  const lightGradient = "linear-gradient(135deg, rgb(0, 118, 134), rgb(7, 76, 172))";
  const checkFrame = async (face, trace) => {
    const [corner, ink, surface, hit] = await card.evaluate(node => {
      const line = getComputedStyle(node, "::before");
      const fill = getComputedStyle(node, "::after");
      return [line.clipPath, line.getPropertyValue("--deziro-frame-mark").trim(), fill.backgroundColor, fill.pointerEvents];
    });
    assert.match(corner, /^polygon\(/);
    assert.deepEqual([surface, ink, hit], [face, trace, "none"]);
  };
  await checkFrame("rgb(12, 28, 47)", "#3397b6");
  assert.equal(await style(trigger, "background-image"), darkGradient);
  await trigger.hover();
  assert.equal(await style(trigger, "background-image"), darkGradient);
  assert.equal(await style(trigger, "border-top-color"), "rgb(123, 234, 255)");
  await disabled.hover();
  assert.equal(await style(disabled, "background-image"), "none");
  assert.equal(await style(disabled, "background-color"), "rgb(19, 38, 56)");
  await editor.hover();
  assert.equal(await style(editor, "background-image"), "none");
  await page.mouse.down();
  assert.equal(await style(editor, "background-image"), darkGradient);
  await page.mouse.move(0, 0);
  await page.mouse.up();
  assert.equal(await style(editor, "background-image"), "none");
  await form.getByRole("button", { name: "Switch mode" }).click();
  assert.equal(await style(trigger, "background-image"), lightGradient);
  await checkFrame("rgb(249, 253, 255)", "#358ca8");
  assert.equal(await style(field, "border-top-color"), "rgb(176, 37, 54)");
  await editor.click();
  assert.equal(await style(dialog, "border-radius"), "3px");
  await direction.click();
  const selectedOption = list.getByRole("option", { name: "West" });
  await list.getByRole("option", { name: "North" }).hover();
  assert.match(await style(selectedOption, "background-image"), /^linear-gradient\(135deg,/);
  await selectedOption.hover();
  assert.equal(await style(selectedOption, "background-image"), "none");
  assert.equal(await style(selectedOption, "color"), "rgb(11, 37, 64)");
  await page.keyboard.press("Escape");
  await page.keyboard.press("Escape");

  await form.getByRole("button", { name: "Use Retro" }).click();
  assert.equal(await card.getAttribute("data-deziro-frame"), null);
  await page.mouse.move(0, 0);
  assert.equal(await style(trigger, "border-width"), "2px");
  assert.equal(await style(trigger, "border-radius"), "0px");
  assert.equal(await style(trigger, "box-shadow"), "rgb(55, 55, 55) 3px 3px 0px 0px");
  await trigger.hover();
  assert.equal(await style(trigger, "box-shadow"), "rgb(55, 55, 55) 4px 4px 0px 0px");
  await page.mouse.down();
  assert.equal(await style(trigger, "box-shadow"), "rgb(55, 55, 55) 1px 1px 0px 0px");
  await page.mouse.up();
  await form.getByRole("button", { name: "Switch mode" }).click();
  assert.equal(await style(trigger, "box-shadow"), "rgb(0, 0, 0) 3px 3px 0px 0px");
  assert.equal(await style(trigger, "background-color"), "rgb(117, 158, 255)");
  await editor.click();
  assert.equal(await style(dialog, "background-color"), "rgb(23, 23, 23)");
  await page.keyboard.press("Escape");
  await form.getByRole("button", { name: "Switch mode" }).click();

  for (const [name, lightCardAlpha, darkFilter, darkCard] of [
    ["Mica", 0.25, "blur(22px) saturate(1.5)", ["rgb(36, 36, 36)", "rgb(30, 30, 30)"]],
    ["Acrylic", 0.18, "blur(26px) saturate(1.6)", ["rgb(42, 42, 42)", "rgb(34, 34, 34)"]],
  ]) {
    await form.getByRole("button", { name: `Use ${name}` }).click();
    const lightCard = await style(card, "background-image");
    const alphas = [...lightCard.matchAll(/rgba\(255, 255, 255, ([\d.]+)\)/g)].map(match => Number(match[1]));
    assert.equal(alphas.length, 2);
    assert.ok(alphas.every(alpha => Math.abs(alpha - lightCardAlpha) < 0.005), lightCard);
    assert.equal(await style(card, "border-radius"), "12px");
    assert.equal(await style(field, "border-radius"), "8px");
    await editor.click();
    await translucent(dialog, [255, 255, 255], 217 / 255);
    assert.equal(await style(dialog, "backdrop-filter"), "blur(20px)");
    await direction.click();
    assert.equal(await style(list, "backdrop-filter"), "blur(0px)");
    await page.keyboard.press("Escape");
    await page.keyboard.press("Escape");
    await form.getByRole("button", { name: "Switch mode" }).click();
    assert.equal(await style(card, "background-image"), `linear-gradient(145deg, ${darkCard.join(", ")})`);
    await editor.click();
    await translucent(dialog, [30, 30, 30], 217 / 255);
    assert.equal(await style(dialog, "backdrop-filter"), darkFilter);
    await dialog.getByRole("button", { name: "Switch popup material" }).click();
    assert.equal(await style(dialog, "background-color"), "rgb(25, 25, 25)");
    assert.equal(await style(dialog, "backdrop-filter"), "blur(0px)");
    await page.keyboard.press("Escape");
    await form.getByRole("button", { name: "Switch mode" }).click();
  }

  assert.equal(await page.locator("body").evaluate(body => getComputedStyle(body).margin), "8px");
  console.log("Verified flat, framed, gradient and translucent recipes in the packed React consumer");
}
