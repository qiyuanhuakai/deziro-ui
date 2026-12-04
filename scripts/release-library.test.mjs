import assert from "node:assert/strict";
import { test } from "node:test";
import { publishCandidate, verifyPublicCandidate } from "./release-library.mjs";
import { candidateManifest, verificationEvidence } from "./release-verification.mjs";
import { github, repository, sha256 } from "./release-github.mjs";

const version = "v0.4.2-alpha.1";
const source = "a".repeat(40);
const candidate = { source, version };
const archive = "deziro-ui-react-0.4.2-alpha.1.tgz";
const inputFiles = new Map([[archive, Buffer.from("example archive bytes")],
  [candidateManifest, Buffer.from(JSON.stringify(candidate))]]);
const files = Array.from(inputFiles, ([name, bytes]) => ({ name, bytes: bytes.length, sha256: sha256(bytes) }));
const body = "<!-- deziro-ui-candidate: sha256:" + files[1].sha256 + " -->";

function fixture() {
  let release;
  const calls = [];
  const assets = [];
  const bytes = new Map();
  const io = {
    find: () => release,
    list: () => [...assets],
    download: ({ id }) => bytes.get(id),
    ensureTags: async create => calls.push(create ? "ensure-tags" : "check-tags"),
    verifyNative: async () => calls.push("verify-native"),
    create: async () => {
      calls.push("create");
      release = { id: 19, draft: true, prerelease: true, tag_name: version, body };
      return release;
    },
    upload: async (_id, file) => {
      calls.push("upload-" + file.name);
      const id = assets.length + 20;
      assets.push({ id, name: file.name, size: file.bytes, digest: "sha256:" + file.sha256, state: "uploaded" });
      bytes.set(id, inputFiles.get(file.name));
    },
    publish: async () => {
      calls.push("publish");
      release.draft = false;
      return release;
    },
  };
  return { io, calls, assets, bytes };
}

test("uses the correct download media types and keeps credentials off signed redirects", async t => {
  const requests = [];
  t.mock.method(globalThis, "fetch", async (url, options) => {
    requests.push({ url: String(url), options });
    if (requests.length === 1 || requests.length === 3) {
      return new Response(null, { status: 302, headers: { location: "https://signed.example.invalid/download" } });
    }
    return new Response("verified bytes");
  });

  const archive = await github("/repos/" + repository + "/actions/artifacts/10/zip", { followDownload: true });
  assert.equal(await archive.text(), "verified bytes");
  const asset = await github("/repos/" + repository + "/releases/assets/11",
    { accept: "application/octet-stream", followDownload: true });
  assert.equal(await asset.text(), "verified bytes");
  assert.equal(requests[0].options.headers.Accept, "application/vnd.github+json");
  assert.equal(requests[2].options.headers.Accept, "application/octet-stream");
  assert.equal(requests[1].options.headers, undefined);
  assert.equal(requests[3].options.headers, undefined);
});

test("publishes a checked draft after both module versions have been exercised", async () => {
  const f = fixture();
  const record = await publishCandidate(candidate, files, f.io);
  assert.deepEqual(f.calls, ["ensure-tags", "verify-native", "create",
    "upload-" + archive, "upload-" + candidateManifest, "publish"]);
  const release = { ...f.io.find(), assets: f.assets };
  assert.equal(record.release, 19);
  assert.equal(release.draft, false);
  assert.deepEqual(await verifyPublicCandidate(candidate, files, record, release, f.io.download), record.assets);

  f.calls.length = 0;
  assert.deepEqual(await publishCandidate(candidate, files, f.io), record);
  assert.deepEqual(f.calls, ["check-tags", "verify-native"]);
});

test("reuses uploaded bytes after interruption and refuses a different verification attempt", async () => {
  const f = fixture();
  const upload = f.io.upload;
  f.io.upload = async (id, file) => {
    if (file.name === candidateManifest) throw Error("upload interrupted");
    await upload(id, file);
  };
  await assert.rejects(publishCandidate(candidate, files, f.io), /upload interrupted/);
  assert.equal(f.io.find().draft, true);
  assert.equal(f.assets.length, 1);
  const firstID = f.assets[0].id;

  f.calls.length = 0;
  const reverified = [files[0], { ...files[1], sha256: "f".repeat(64) }];
  await assert.rejects(publishCandidate(candidate, reverified, f.io), /another frozen candidate/);
  assert.deepEqual(f.calls, []);

  f.io.upload = upload;
  await publishCandidate(candidate, files, f.io);
  assert.deepEqual(f.calls, ["ensure-tags", "verify-native", "upload-" + candidateManifest, "publish"]);
  assert.equal(f.assets[0].id, firstID);
});

test("a failing Go consumer leaves publication untouched", async () => {
  const f = fixture();
  f.io.verifyNative = async () => { throw Error("module did not work"); };
  await assert.rejects(publishCandidate(candidate, files, f.io), /module did not work/);
  assert.equal(f.io.find(), undefined);
  assert.deepEqual(f.calls, ["ensure-tags"]);
});

test("rejects a conflicting draft asset, public content drift and replacement asset IDs", async () => {
  const f = fixture();
  await f.io.create();
  await f.io.upload(19, files[0]);
  f.bytes.set(20, Buffer.from(inputFiles.get(archive).map(byte => byte ^ 1)));
  f.calls.length = 0;
  await assert.rejects(publishCandidate(candidate, files, f.io), /Downloaded release asset digest mismatch/);
  assert.deepEqual(f.calls, []);
  assert.equal(f.io.find().draft, true);

  f.bytes.set(20, inputFiles.get(archive));
  const record = await publishCandidate(candidate, files, f.io);
  const release = { ...f.io.find(), assets: f.assets.map(asset => ({ ...asset, id: asset.id + 100 })) };
  const changedID = asset => f.io.download({ id: asset.id - 100 });
  await assert.rejects(verifyPublicCandidate(candidate, files, record, release, changedID), /asset IDs or bytes changed/);
  await assert.rejects(verifyPublicCandidate(candidate, files, record, { ...release, draft: true }, changedID),
    /Expected a public release/);
});

function verifyFixture() {
  const expected = { source, branch: "main", runId: "10", attempt: "2" };
  const run = {
    id: 10, run_attempt: 2, head_sha: source, head_branch: "main", event: "push", path: ".github/workflows/verify.yml",
    head_repository: { full_name: repository }, status: "completed", conclusion: "success",
  };
  const passed = { status: "completed", conclusion: "success" };
  const jobs = ["ubuntu-24.04", "windows-latest"].map((runner, index) => ({
    id: index + 12, name: "Legacy consumers (" + runner + ")", head_sha: source, run_attempt: 2, ...passed,
    steps: ["Verify legacy consumers", "Verify independent consumers", "Preserve the tested React package"]
      .map(name => ({ name, ...passed })),
  }));
  const artifacts = ["Linux", "Windows"].map((os, index) => ({
    name: "tested-react-" + os + "-2", id: index + 30, expired: false, digest: "sha256:" + "b".repeat(64),
  }));
  return { expected, run, jobs, artifacts };
}

test("selects exactly the two default-branch Verify artifacts from the pinned attempt", () => {
  const { expected, run, jobs, artifacts } = verifyFixture();
  const selected = verificationEvidence(expected, run, jobs, artifacts);
  assert.deepEqual(selected.map(entry => [entry.os, entry.job, entry.artifact]), [["Linux", 12, 30], ["Windows", 13, 31]]);
  assert.throws(() => verificationEvidence(expected, { ...run, event: "pull_request" }, jobs, artifacts),
    /exact default-branch source/);
  assert.throws(() => verificationEvidence(expected, run, [{ ...jobs[0], run_attempt: 1 }, jobs[1]], artifacts),
    /selected source and attempt/);
  assert.throws(() => verificationEvidence(expected, run, jobs.slice(1), artifacts), /Expected both verification jobs/);
  assert.throws(() => verificationEvidence(expected, run, jobs, artifacts.slice(1)), /Missing or duplicate artifact/);
  assert.throws(() => verificationEvidence(expected, run, jobs, [{ ...artifacts[0], expired: true }, artifacts[1]]),
    /artifact has expired/);
  const step = jobs[0].steps[0];
  step.conclusion = "skipped";
  assert.throws(() => verificationEvidence(expected, run, jobs, artifacts), /Required verification step did not pass/);
  jobs[0].steps.pop();
  step.conclusion = "success";
  assert.throws(() => verificationEvidence(expected, run, jobs, artifacts), /Missing or duplicate required step/);
});
