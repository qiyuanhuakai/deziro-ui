// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only
import assert from "node:assert/strict";
import { execFileSync } from "node:child_process";
import { readFileSync } from "node:fs";
import { fileURLToPath } from "node:url";

const root = fileURLToPath(new URL("..", import.meta.url));
const required = JSON.parse(readFileSync(new URL("./required-tests.json", import.meta.url), "utf8"));

function run(command, args) {
  try {
    return execFileSync(command, args, { cwd: root, encoding: "utf8", maxBuffer: 32 * 1024 * 1024 });
  } catch (error) {
    if (error.stdout) process.stdout.write(error.stdout);
    throw error;
  }
}

function verify(suite, names) {
  const passed = new Set(names);
  assert.ok(required[suite]?.length && passed.size, "Empty suite " + suite);
  assert.equal(passed.size, names.length, "Repeated test in " + suite);
  assert.deepEqual(required[suite].filter(name => !passed.has(name)), [], "Missing required tests in " + suite);
  console.log(JSON.stringify({ suite, platform: process.platform, passed: names }));
}

const [suite, ...files] = process.argv.slice(2);
if (suite === "node") {
  assert.ok(files.length);
  const tap = run(process.execPath, ["--test", "--test-reporter=tap", ...files]);
  process.stdout.write(tap);
  assert.match(tap, /^# skipped 0\r?$/m);
  assert.match(tap, /^# todo 0\r?$/m);
  verify(suite, Array.from(tap.matchAll(/^ok \d+ - (.+)$/gm), match => match[1]));
} else {
  assert.ok(suite === "ui-native" || suite === "ui-presets");
  const prefix = "github.com/qiyuanhuakai/deziro-ui/packages/" + suite;
  const report = run(process.env.DEZIRO_GO ?? "go", ["-C", "packages/" + suite, "test", "-json", "./..."]);
  const names = [];
  for (const line of report.trim().split(/\r?\n/)) {
    const event = JSON.parse(line);
    if (!event.Test) continue; // Go reports packages without any tests as skipped.
    assert.notEqual(event.Action, "skip", "Skipped " + event.Package + "/" + event.Test);
    if (event.Action !== "pass" || event.Test.includes("/")) continue;
    assert.ok(event.Package === prefix || event.Package.startsWith(prefix + "/"));
    names.push((event.Package.slice(prefix.length + 1) || ".") + "/" + event.Test);
  }
  verify(suite, names);
}
