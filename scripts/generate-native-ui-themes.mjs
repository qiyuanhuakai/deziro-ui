import { once } from "node:events";
import { readFile, writeFile } from "node:fs/promises";
import { resolve } from "node:path";
import { fileURLToPath } from "node:url";
import { chromium } from "playwright";
import { createServer } from "vite";

const root = fileURLToPath(new URL("..", import.meta.url));
const generated = resolve(root, "packages/ui-presets/builtin-presets.json");
const server = await createServer({ root, configFile: false, server: { host: "127.0.0.1", hmr: false, watch: null } });
let browser;
try {
  const listening = once(server.httpServer, "listening");
  server.httpServer.listen(0, "127.0.0.1");
  await listening;
  const address = server.httpServer.address();
  browser = await chromium.launch({ headless: true });
  const page = await browser.newPage({ viewport: { width: 560, height: 420 }, locale: "en-US" });
  const themes = ["retro", "mica", "acrylic", "liquid-glass", "macos", "scifi"];
  const output = {};
  for (const theme of themes) {
    output[theme] = {};
    for (const mode of ["light", "dark"]) {
      const url = new URL("/packages/ui-react/showcase/", "http://127.0.0.1:" + address.port);
      url.search = new URLSearchParams({ theme, mode }).toString();
      await page.goto(url.href);
      const appearance = JSON.parse(await page.locator("body[data-appearance]").getAttribute("data-appearance"));
      if (appearance.Mode !== mode || !/^#[0-9a-f]{6}$/.test(appearance.Tokens.Text)) {
        throw Error("Invalid rendered appearance for " + theme + " " + mode);
      }
      output[theme][mode] = appearance.Tokens;
      if (["mica", "acrylic", "liquid-glass"].includes(theme)) {
        const rgb = await page.evaluate(() =>
          getComputedStyle(document.documentElement).getPropertyValue("--surface-shell-rgb").trim());
        const channels = rgb.split(/\s+/).map(Number);
        if (channels.length !== 3 || channels.some(value => !Number.isInteger(value) || value < 0 || value > 255)) {
          throw Error("Invalid window tint for " + theme + " " + mode);
        }
        output[theme][mode].SurfaceTint = "#" + channels.map(value => value.toString(16).padStart(2, "0")).join("");
      }
    }
  }
  const data = JSON.stringify(output, null, 2) + "\n";
  if (process.argv.includes("--check")) {
    if (await readFile(generated, "utf8") !== data) throw Error("Native theme data differs from Web CSS: " + generated);
  } else {
    await writeFile(generated, data, "utf8");
  }
  console.log("Verified 12 CSS-derived theme palettes");
} finally {
  if (browser) await browser.close();
  await server.close();
}
