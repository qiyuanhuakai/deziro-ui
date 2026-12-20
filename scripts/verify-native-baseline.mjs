// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only
// Run the last façade's tests against today's implementations without exporting,
// copying or installing a second set of controls in the Native module.
import assert from "node:assert/strict";
import { execFileSync } from "node:child_process";
import { existsSync, mkdtempSync, readdirSync, unlinkSync, writeFileSync, rmdirSync } from "node:fs";
import { join, relative } from "node:path";
import { fileURLToPath } from "node:url";

const native = fileURLToPath(new URL("../packages/ui-native/", import.meta.url));
assert.ok(!existsSync(join(native, "uikit")), "The Native module still ships the retired façade");
const go = process.env.DEZIRO_GO ?? "go";
const baseline = "github.com/qiyuanhuakai/deziro-ui/packages/ui-native@v0.6.5";
const options = { cwd: native, encoding: "utf8", env: { ...process.env, GOWORK: "off", GOFLAGS: "" } };
const release = JSON.parse(execFileSync(go, ["mod", "download", "-json", baseline], options));
assert.equal(release.Path + "@" + release.Version, baseline);
assert.equal(release.Sum, "h1:Sr8ArKyfpfNB9J2cspGP3X53DxkZmPavzUKlVesSQJo=");
const source = join(release.Dir, "uikit");
const files = readdirSync(source).filter(file => file.endsWith(".go"));
assert.equal(files.length, 66, "Expected the complete v0.6.5 regression fixture");
// go vet changes into the package directory even when every source file is virtual.
const dir = mkdtempSync(join(native, "internal", "baseline065-"));
const overlay = join(dir, "overlay.json");
try {
  const Replace = Object.fromEntries(files.map(file => [join(dir, file), join(source, file)]));
  writeFileSync(overlay, JSON.stringify({ Replace }));
  const result = execFileSync(go, ["test", "-count=1", "-json", "-overlay", overlay, "./" + relative(native, dir).replaceAll("\\", "/")], options);
  const tests = result.trim().split(/\r?\n/).map(line => JSON.parse(line))
    .filter(event => event.Test && !event.Test.includes("/") && event.Action === "pass");
  assert.equal(tests.length, 57, "Every historical Native test must pass without skips");
  console.log("All 57 v0.6.5 Native regression tests passed against the candidate implementation");
} catch (error) {
  if (error.stdout) process.stderr.write(error.stdout);
  throw error;
} finally {
  unlinkSync(overlay);
  rmdirSync(dir);
}
