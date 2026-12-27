import assert from "node:assert/strict";
import { test } from "node:test";
import { createHash } from "node:crypto";
import { releaseTags, verifyFixtureIntegrity } from "./verify-release-identity.mjs";

test("WebView2 fixture accepts only the verified archive bytes", () => {
  const expected = Buffer.from("tested tarball");
  const integrity = "sha512-" + createHash("sha512").update(expected).digest("base64");
  const lock = { packages: { "node_modules/@deziro/ui-react": { integrity } } };
  verifyFixtureIntegrity(expected, lock);
  assert.throws(() => verifyFixtureIntegrity(Buffer.from("different archive"), lock), /WebView2 lock/);
});

const version = "v0.4.2-alpha.1";
const source = "a".repeat(40);
const object = "c".repeat(40);
const previous = "f".repeat(40);
const names = [version, `packages/ui-native/${version}`, `packages/ui-presets/${version}`];
const line = (sha, tag) => `${sha}\trefs/tags/${tag}`;
const annotated = [line(object, names[1]), line(source, `${names[1]}^{}`)];
const partial = [line(source, names[0]), ...annotated].join("\n");

test("identifies missing references and compares the peeled annotated tag", () => {
  assert.deepEqual(
    releaseTags(version, source, partial).map(tag => [tag.name, tag.state, tag.commit]),
    [[names[0], "matched", source], [names[1], "matched", source], [names[2], "missing", null]],
  );
  assert.throws(() => releaseTags(version, source, partial, true), /Release tag .* is missing/);
  const complete = [partial, line(source, names[2])].join("\n");
  assert.equal(releaseTags(version, source, complete, true).filter(tag => tag.state === "matched").length, 3);
});

test("rejects a mismatched target, even when the raw annotation object matches", () => {
  const wrong = [line(source, names[1]), line(previous, `${names[1]}^{}`)].join("\n");
  assert.throws(() => releaseTags(version, source, wrong), /belongs to another source revision/);
  assert.throws(() => releaseTags(version, source, line(previous, names[2])), /belongs to another source revision/);
});

test("requires a complete source identity and a valid version", () => {
  assert.throws(() => releaseTags("0.4.2", source, ""));
  assert.throws(() => releaseTags(version, source.slice(0, 7), ""));
});
