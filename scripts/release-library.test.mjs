import assert from "node:assert/strict";
import { test } from "node:test";
import { publishCandidate, readPublicRelease, verifyPublicCandidate } from "./release-library.mjs";
import { candidateManifest, publicationEvidence, verificationEvidence } from "./release-verification.mjs";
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
      assets.push({ id, name: file.name, size: file.bytes, digest: "sha256:" + file.sha256, state: "uploaded",
        browser_download_url: "https://github.com/" + repository + "/releases/download/" + version + "/" + file.name });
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

test("a restricted anonymous GitHub API request falls back to authenticated metadata only", async t => {
  const f = fixture();
  const publication = await publishCandidate(candidate, files, f.io);
  const release = { ...f.io.find(), assets: f.assets };
  const publicCandidate = { ...candidate, react: { archive } };
  const token = process.env.GH_TOKEN;
  process.env.GH_TOKEN = "test-metadata-token";
  t.after(() => {
    if (token === undefined) delete process.env.GH_TOKEN;
    else process.env.GH_TOKEN = token;
  });
  const metadata = "https://api.github.com/repos/" + repository + "/releases/tags/" + version;
  const download = "https://github.com/" + repository + "/releases/download/" + version + "/";
  for (const status of [200, 403, 429]) {
    const requests = [];
    const fetch = t.mock.method(globalThis, "fetch", async (url, options) => {
      const request = { url: String(url), token: options.headers?.Authorization };
      requests.push(request);
      if (request.url === metadata) {
        if (status !== 200 && !request.token) return new Response("Restricted", { status });
        return Response.json(release);
      }
      assert.ok(request.url.startsWith(download));
      return new Response(inputFiles.get(request.url.slice(download.length)));
    });
    const result = await readPublicRelease(publicCandidate, files, publication);
    assert.equal(result.metadataAccess, status === 200 ? "anonymous" : "authenticated");
    assert.deepEqual(result.archive, inputFiles.get(archive));
    assert.deepEqual(result.assets, publication.assets);
    assert.deepEqual(requests, [
      { url: metadata, token: undefined },
      ...(status === 200 ? [] : [{ url: metadata, token: "Bearer test-metadata-token" }]),
      ...files.map(({ name }) => ({ url: download + name, token: undefined })),
    ]);
    fetch.mock.restore();
  }

  t.mock.method(globalThis, "fetch", async url =>
    String(url) === metadata ? Response.json(release) : new Response("Forbidden", { status: 403 }));
  await assert.rejects(readPublicRelease(publicCandidate, files, publication), /Public download returned HTTP 403/);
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
    steps: ["Verify legacy consumers", "Launch Native Explorer", "Verify independent consumers", "Preserve the tested React package"]
      .map(name => ({ name, ...passed })),
  }));
  for (const runner of ["macos-26", "macos-26-intel"]) {
    jobs.push({ id: jobs.length + 12, name: "Native macOS (" + runner + ")", head_sha: source, run_attempt: 2, ...passed,
      steps: ["Test Native and presets", "Launch Native Explorer", "Preserve Native evidence"].map(name => ({ name, ...passed })) });
  }
  const artifacts = ["Linux", "Windows"].map((os, index) => ({
    name: "tested-react-" + os + "-2", id: index + 30, expired: false, digest: "sha256:" + "b".repeat(64),
  }));
  return { expected, run, jobs, artifacts };
}

test("selects exactly the two default-branch Verify artifacts from the pinned attempt", () => {
  const { expected, run, jobs, artifacts } = verifyFixture();
  const selected = verificationEvidence(expected, run, jobs, artifacts);
  assert.deepEqual(selected.map(entry => [entry.os, entry.job, entry.artifact]), [["Linux", 12, 30], ["Windows", 13, 31]]);
  const narrator = {
    id: 20, head_sha: source, run_attempt: 2, name: "Native Windows Narrator Speech Recap",
    status: "completed", conclusion: "skipped", steps: [],
  };
  assert.deepEqual(verificationEvidence(expected, run, [...jobs, narrator], artifacts), selected);
  assert.throws(() => verificationEvidence(expected, run, [...jobs, { ...narrator, conclusion: "success" }], artifacts),
    /on-demand Narrator job must be skipped/);
  assert.throws(() => verificationEvidence(expected, run, [...jobs, { ...narrator, run_attempt: 1 }], artifacts),
    /on-demand Narrator job must be skipped/);
  assert.throws(() => verificationEvidence(expected, run, [jobs[0], narrator], artifacts),
    /Expected both verification jobs/);
  assert.throws(() => verificationEvidence(expected, run, [...jobs, { ...narrator, name: "Unexpected job" }], artifacts),
    /Expected both verification jobs/);
  assert.throws(() => verificationEvidence(expected, { ...run, event: "pull_request" }, jobs, artifacts),
    /exact default-branch source/);
  assert.throws(() => verificationEvidence(expected, run, [{ ...jobs[0], run_attempt: 1 }, ...jobs.slice(1)], artifacts),
    /selected source and attempt/);
  assert.throws(() => verificationEvidence(expected, run, jobs.slice(1), artifacts), /Expected both verification jobs/);
  assert.throws(() => verificationEvidence(expected, run, jobs, artifacts.slice(1)), /Missing or duplicate artifact/);
  assert.throws(() => verificationEvidence(expected, run, jobs, [{ ...artifacts[0], expired: true }, artifacts[1]]),
    /artifact has expired/);
  assert.throws(() => verificationEvidence(expected, run, jobs.slice(0, 3), artifacts), /macOS jobs/);
  assert.throws(() => verificationEvidence(expected, run, [...jobs.slice(0, 3), { ...jobs[3], conclusion: "failure" }], artifacts),
    /selected source and attempt/);
  const step = jobs[0].steps[0];
  step.conclusion = "skipped";
  assert.throws(() => verificationEvidence(expected, run, jobs, artifacts), /Required verification step did not pass/);
  jobs[0].steps.pop();
  step.conclusion = "success";
  assert.throws(() => verificationEvidence(expected, run, jobs, artifacts), /Missing or duplicate required step/);
});

test("recovers only the exact publication attempt with all freeze and publish evidence", () => {
  const { expected, run } = verifyFixture();
  Object.assign(run, { event: "workflow_dispatch", path: ".github/workflows/release.yml", conclusion: "failure" });
  const job = {
    name: "Publish verified library assets",
    head_sha: source,
    run_attempt: 2,
    status: "completed",
    steps: [
      ["Freeze the package from the selected Verify attempt", "success"],
      ["Verify remote modules and publish the checked draft", "success"],
      ["Verify the public downloads and run the React consumer", "failure"],
      ["Preserve publication evidence", "success"],
    ].map(([name, conclusion]) => ({ name, status: "completed", conclusion })),
  };
  const artifact = {
    name: "library-release-evidence-2", id: 36, expired: false, digest: "sha256:" + "e".repeat(64),
  };
  assert.deepEqual(publicationEvidence(expected, run, [job], [artifact]), {
    run: "10", attempt: "2", artifact: 36, artifactDigest: artifact.digest,
  });
  assert.throws(() => publicationEvidence(expected, { ...run, run_attempt: 3 }, [job], [artifact]),
    /Expected a completed Release library attempt/);
  assert.throws(() => publicationEvidence(expected, run, [{ ...job, head_sha: "b".repeat(40) }], [artifact]),
    /Publication job names a different source/);
  assert.throws(() => publicationEvidence(expected, run, [job], [{ ...artifact, expired: true }]),
    /Publication evidence artifact has expired/);
  assert.throws(() => publicationEvidence(expected, run, [job], [{ ...artifact, digest: undefined }]),
    /Missing publication evidence artifact digest/);
  job.steps[1].conclusion = "failure";
  assert.throws(() => publicationEvidence(expected, run, [job], [artifact]), /Required publication step did not pass/);
});
