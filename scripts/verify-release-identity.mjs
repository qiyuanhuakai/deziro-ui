import assert from "node:assert/strict";
import { execFileSync } from "node:child_process";
import { createHash } from "node:crypto";
import { readFileSync } from "node:fs";
import { join, resolve } from "node:path";
import { fileURLToPath } from "node:url";

const root = fileURLToPath(new URL("..", import.meta.url));
const nativeModule = "github.com/qiyuanhuakai/deziro-ui/packages/ui-native";
export const versionPattern = /^v(?:0|[1-9][0-9]*)\.(?:0|[1-9][0-9]*)\.(?:0|[1-9][0-9]*)(?:-[0-9A-Za-z-]+(?:\.[0-9A-Za-z-]+)*)?$/;
export const revisionPattern = /^[0-9a-f]{40}$/;
const use = "Usage: pnpm run verify:release-identity <vVERSION> <40-character SHA> <verified package dir> [--require-tags]";

// The frozen Linux archive must install with npm ci in the WebView2 fixture.
// In-development archives can still change between release pins.
export function verifyFixtureIntegrity(bytes, lock = JSON.parse(readFileSync(
  new URL("./fixtures/native-live/windows-webview2/package-lock.json", import.meta.url), "utf8"
))) {
  const installed = lock.packages["node_modules/@deziro/ui-react"];
  const integrity = "sha512-" + createHash("sha512").update(bytes).digest("base64");
  assert.equal(installed.integrity, integrity, "Refresh the WebView2 lock with the verified Linux archive");
}

export function releaseTags(version, source, refs, requireTags = false) {
  assert.match(version, versionPattern);
  assert.match(source, revisionPattern);
  const tags = [version, `packages/ui-native/${version}`, `packages/ui-presets/${version}`];
  const remote = new Map(refs.trim().split(/\r?\n/).filter(Boolean).map(line => {
    const [sha, name] = line.split("\t");
    assert.match(sha, revisionPattern, "Git returned an invalid reference identity");
    assert.ok(name?.startsWith("refs/tags/"), "Git returned an unexpected reference");
    return [name, sha];
  }));
  return tags.map(name => {
    const ref = `refs/tags/${name}`;
    const commit = remote.get(`${ref}^{}`) ?? remote.get(ref);
    if (commit !== undefined) assert.equal(commit, source, `Tag ${name} belongs to another source revision`);
    if (requireTags) assert.ok(commit, `Release tag ${name} is missing`);
    return { name, state: commit ? "matched" : "missing", commit: commit ?? null };
  });
}

function run(command, args, cwd = root) {
  return execFileSync(command, args, { cwd, encoding: "utf8" }).trim();
}

export function verifyReleaseIdentity(version, source, dir, requireTags = false, checkoutRoot = root) {
  assert.match(version, versionPattern, use);
  assert.match(source, revisionPattern, use);
  assert.equal(run("git", ["rev-parse", "HEAD"], checkoutRoot), source, "Check out the exact candidate source");
  assert.equal(run("git", ["status", "--porcelain", "--untracked-files=no"], checkoutRoot), "",
    "Commit all tracked changes before verifying release identity");
  const checkout = JSON.parse(readFileSync(join(checkoutRoot, "packages/ui-react/package.json"), "utf8"));
  assert.equal(`v${checkout.version}`, version, "React package version differs from the release version");
  const presets = JSON.parse(run(process.env.DEZIRO_GO ?? "go", ["mod", "edit", "-json"],
    join(checkoutRoot, "packages/ui-presets")));
  assert.equal(presets.Require.find(entry => entry.Path === nativeModule)?.Version, version,
    "The presets module must require the matching Native module version");
  const tags = releaseTags(version, source, run("git", ["ls-remote", "--tags", "origin"], checkoutRoot), requireTags);

  const receipt = JSON.parse(readFileSync(join(dir, "react-consumer.json"), "utf8"));
  assert.equal(receipt.source, source, "React package receipt belongs to another source revision");
  assert.equal(receipt.input, "packed-checkout", "Expected a receipt from packing the candidate checkout");
  const filename = `deziro-ui-react-${checkout.version}.tgz`;
  assert.deepEqual([receipt.package, receipt.version, receipt.archive], [checkout.name, checkout.version, filename]);
  assert.deepEqual(receipt.passed, ["installed-archive", "public-types", "production-build", "browser-interactions"]);
  const archive = join(dir, filename);
  const bytes = readFileSync(archive);
  const digest = createHash("sha256").update(bytes).digest("hex");
  assert.equal(digest, receipt.sha256, "The frozen archive differs from the tested archive");
  assert.equal(bytes.length, receipt.bytes, "The frozen archive size differs from the receipt");
  const packed = JSON.parse(run("tar", ["-xOzf", archive, "package/package.json"]));
  for (const key of ["name", "version", "license", "exports"]) assert.deepEqual(packed[key], checkout[key]);
  const files = run("tar", ["-tzf", archive]).split(/\r?\n/).sort();
  for (const member of ["LICENSE", "NOTICE", "dist/controls.js", "dist/controls.d.ts", "dist/styles/core.css"]) {
    assert.ok(files.includes(`package/${member}`), `Expected archive member ${member}`);
  }
  return { version, source, tags, react: { ...receipt, files } };
}

if (process.argv[1] && resolve(process.argv[1]) === fileURLToPath(import.meta.url)) {
  const [version, source, dir, flag, ...extra] = process.argv.slice(2);
  if (!version || !source || !dir || (flag && flag !== "--require-tags") || extra.length) throw Error(use);
  console.log(JSON.stringify(verifyReleaseIdentity(version, source, resolve(dir), flag === "--require-tags"), null, 2));
}
