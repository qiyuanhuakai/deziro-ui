import assert from "node:assert/strict";
import { execFileSync, spawnSync } from "node:child_process";
import { mkdirSync, mkdtempSync, readFileSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join, resolve } from "node:path";
import { setTimeout as delay } from "node:timers/promises";
import { fileURLToPath } from "node:url";
import { candidateManifest, freezeCandidate, loadCandidate, restorePublicationEvidence } from "./release-verification.mjs";
import { expectResponse, github, githubJson, githubPages, githubRepoPath, repository, sha256 } from "./release-github.mjs";
import { verifyReleaseIdentity } from "./verify-release-identity.mjs";

const root = fileURLToPath(new URL("..", import.meta.url));
const releasesPath = githubRepoPath + "/releases";
const receiptName = "publication.json";

function releaseStamp(files) {
  const manifest = files.find(file => file.name === candidateManifest);
  return "<!-- deziro-ui-candidate: sha256:" + manifest.sha256 + " -->";
}

function assertRelease(release, candidate, files) {
  assert.ok(Number.isSafeInteger(release?.id), "Missing release identity");
  assert.deepEqual([release.tag_name, release.prerelease],
    [candidate.version, candidate.version.includes("-")], "The release belongs to another version or channel");
  const stamps = release.body?.split(/\r?\n/).filter(line => line.startsWith("<!-- deziro-ui-candidate:"));
  assert.deepEqual(stamps, [releaseStamp(files)], "The release belongs to another frozen candidate");
  assert.equal(typeof release.draft, "boolean");
}

function expectedAssets(directory, candidate) {
  return [candidate.react.archive, candidateManifest].map(name => {
    const path = join(directory, name);
    const bytes = readFileSync(path);
    return { name, path, bytes: bytes.length, sha256: sha256(bytes) };
  });
}

async function readAssets(assets, files, download, allowMissing) {
  const wanted = new Map(files.map(file => [file.name, file]));
  const verified = new Map();
  for (const asset of assets) {
    const file = wanted.get(asset.name);
    assert.ok(file && !verified.has(asset.name), "Unexpected or duplicate release asset: " + asset.name);
    assert.equal(asset.state, "uploaded", "Release asset is not fully uploaded: " + asset.name);
    assert.ok(Number.isSafeInteger(asset.id), "Missing release asset ID: " + asset.name);
    assert.equal(asset.size, file.bytes, "Release asset size mismatch: " + asset.name);
    if (asset.digest) assert.equal(asset.digest, "sha256:" + file.sha256, "Release asset digest mismatch: " + asset.name);
    const bytes = await download(asset);
    assert.equal(bytes.length, file.bytes, "Downloaded release asset size mismatch: " + asset.name);
    assert.equal(sha256(bytes), file.sha256, "Downloaded release asset digest mismatch: " + asset.name);
    verified.set(asset.name, { id: asset.id, name: asset.name, bytes: file.bytes, sha256: file.sha256 });
  }
  if (!allowMissing) assert.equal(verified.size, wanted.size, "A required release asset is missing");
  return verified;
}

export async function publishCandidate(candidate, files, io) {
  let release = await io.find();
  let existing = new Map();
  if (release) {
    assertRelease(release, candidate, files);
    existing = await readAssets(await io.list(release.id), files, io.download, release.draft);
  }
  await io.ensureTags(release === undefined || release.draft);
  await io.verifyNative();
  if (release && !release.draft) {
    return { release: release.id, assets: [...existing.values()].sort(byName) };
  }

  if (!release) {
    release = await io.create();
    assertRelease(release, candidate, files);
    assert.equal(release.draft, true, "Release creation must produce a draft");
  }
  for (const file of files.filter(asset => !existing.has(asset.name))) {
    await io.upload(release.id, file);
  }
  const verified = await readAssets(await io.list(release.id), files, io.download, false);
  const published = await io.publish(release.id);
  assertRelease(published, candidate, files);
  assert.equal(published.id, release.id);
  assert.equal(published.draft, false);
  return { release: published.id, assets: [...verified.values()].sort(byName) };
}

const byName = (a, b) => a.name.localeCompare(b.name, "en");

export async function verifyPublicCandidate(candidate, files, publication, release, download) {
  assertRelease(release, candidate, files);
  assert.equal(release.id, publication.release, "Public release ID changed");
  assert.equal(release.draft, false, "Expected a public release");
  const verified = await readAssets(release.assets, files, download, false);
  const assets = [...verified.values()].sort(byName);
  assert.deepEqual(assets, publication.assets, "Public release asset IDs or bytes changed after draft verification");
  return assets;
}

function git(...args) {
  return execFileSync("git", args, { cwd: root, encoding: "utf8", timeout: 60000 });
}

function ensureTags(version, source, dir, allowCreation) {
  const current = verifyReleaseIdentity(version, source, dir, !allowCreation);
  const missing = current.tags.filter(tag => tag.state === "missing");
  if (missing.length) {
    git("-c", "credential.helper=", "-c", "credential.helper=!gh auth git-credential",
      "push", "--atomic", "origin", ...missing.map(tag => source + ":refs/tags/" + tag.name));
  }
  verifyReleaseIdentity(version, source, dir, true);
}

async function verifyRemoteNative(version) {
  const env = { ...process.env, GOWORK: "off", GOFLAGS: "", GOPROXY: "https://proxy.golang.org,direct",
    GOPRIVATE: "", GONOPROXY: "none", GONOSUMDB: "none", GOSUMDB: "sum.golang.org",
    GOMODCACHE: mkdtempSync(join(tmpdir(), "deziro-released-modules-")), GIT_TERMINAL_PROMPT: "0" };
  delete env.GH_TOKEN;
  delete env.GITHUB_TOKEN;
  const go = env.DEZIRO_GO ?? "go";
  const modules = ["ui-native", "ui-presets"].map(name => "github.com/" + repository + "/packages/" + name + "@" + version);
  for (const wait of [0, 8000, 20000, 40000]) {
    if (wait) await delay(wait);
    const downloaded = spawnSync(go, ["mod", "download", "-json", ...modules],
      { cwd: env.GOMODCACHE, env, encoding: "utf8", timeout: 90000 });
    if (downloaded.status === 0) {
      execFileSync(process.execPath, [join(root, "scripts/verify-native-consumers.mjs"), "--published", version],
        { cwd: root, env, stdio: "inherit", timeout: 300000 });
      return;
    }
    console.error(downloaded.stdout || downloaded.stderr || downloaded.error?.message || "Go download failed");
  }
  throw Error("The selected Go versions could not be downloaded after the tags were verified");
}

function publishingIO(version, source, dir, files) {
  const prerelease = version.includes("-");
  const create = {
    tag_name: version, target_commitish: source, name: "Deziro UI " + version,
    draft: true, prerelease, make_latest: "false",
    body: "Verified React archive and separately versioned Native and preset modules. See release-candidate.json for the exact source and verification run.\n\n" +
      "The standalone FlatWhite, Liquid Glass and Sci-Fi recipes are MIT and available from `ui-native/themes`. " +
      "Retro, Mica, Acrylic, React components, CSS and shared desktop catalogs remain GPL. " +
      `[License details](https://github.com/qiyuanhuakai/deziro-ui/blob/${source}/LICENSE.md)\n\n` +
      (version === "v0.7.0" ? "Breaking changes in v0.7.0\n\nThe React root export, product pages, global CSS loader and Native uikit façade have been removed. Use scoped controls, patterns and recipes. Existing imported theme data remains supported. [Migration guide](https://github.com/qiyuanhuakai/deziro-ui/blob/v0.7.0/docs/migration-0.7.md)\n\n" : "") +
      (version === "v0.7.3" ? "Native desktop cards, dialogs and primary buttons now follow component recipes. The default React ComboBox follows the local theme and density. Desktop styling remains available by explicit opt-in.\n\n[Component contracts](https://github.com/qiyuanhuakai/deziro-ui/blob/v0.7.3/docs/components.md) · [Theme authoring](https://github.com/qiyuanhuakai/deziro-ui/blob/v0.7.3/docs/authoring.md) · [Reading list starters](https://github.com/qiyuanhuakai/deziro-ui/tree/v0.7.3/examples)\n\n" : "") +
      (version === "v0.7.2" ? "Readable status badge pairs for all built-in themes and typed Native desktop patterns for portable recipes. The opt-in legacy desktop stylesheet remains supported.\n\n" : "") +
      (version === "v0.7.1" ? "Improved dark shortcut contrast in Mica and Acrylic, restored disabled command opacity and aligned metadata spacing in Native forms. [Upgrade from 0.6](https://github.com/qiyuanhuakai/deziro-ui/blob/v0.7.1/docs/migration-0.7.md)\n\n" : "") +
      releaseStamp(files),
  };
  return {
    async find() {
      const releases = (await githubPages(releasesPath)).filter(release => release.tag_name === version);
      assert.ok(releases.length <= 1, "Multiple Releases exist for " + version);
      return releases[0];
    },
    list: id => githubPages(releasesPath + "/" + id + "/assets"),
    async download(asset) {
      const response = await expectResponse(await github(releasesPath + "/assets/" + asset.id,
        { accept: "application/octet-stream", followDownload: true }), "Read release asset " + asset.id);
      return Buffer.from(await response.arrayBuffer());
    },
    ensureTags: allowCreation => ensureTags(version, source, dir, allowCreation),
    verifyNative: () => verifyRemoteNative(version),
    create: () => githubJson(releasesPath, { method: "POST", body: JSON.stringify(create) }),
    upload: (id, file) => githubJson(releasesPath + "/" + id + "/assets?name=" + encodeURIComponent(file.name),
      { method: "POST", hostname: "https://uploads.github.com", body: readFileSync(file.path),
        contentType: "application/octet-stream" }),
    publish: id => githubJson(releasesPath + "/" + id, {
      method: "PATCH", body: JSON.stringify({ draft: false, make_latest: prerelease ? "false" : "legacy" }),
    }),
  };
}

async function fetchPublic(url, readRestrictedMetadata) {
  for (const wait of [0, 3000, 8000, 15000]) {
    if (wait) await delay(wait);
    const response = await fetch(url, { signal: AbortSignal.timeout(30000) });
    if (response.ok) return response;
    await response.body?.cancel();
    if ([403, 429].includes(response.status) && readRestrictedMetadata) {
      return readRestrictedMetadata();
    }
    if (![404, 429, 500, 502, 503, 504].includes(response.status)) {
      throw Error("Public download returned HTTP " + response.status + " from " + url);
    }
  }
  throw Error("Public download could not be read after bounded retries: " + url);
}

export async function readPublicRelease(candidate, files, publication) {
  const { version } = candidate;
  const metadataPath = releasesPath + "/tags/" + encodeURIComponent(version);
  let metadataAccess = "anonymous";
  const readRestrictedMetadata = process.env.GH_TOKEN ? async () => {
    metadataAccess = "authenticated";
    return expectResponse(await github(metadataPath), "Read release metadata " + version);
  } : undefined;
  const response = await fetchPublic("https://api.github.com" + metadataPath, readRestrictedMetadata);
  const release = await response.json();
  let archive;
  const assets = await verifyPublicCandidate(candidate, files, publication, release, async asset => {
    const url = "https://github.com/" + repository + "/releases/download/" + version + "/" + asset.name;
    assert.equal(asset.browser_download_url, url);
    const file = await fetchPublic(url);
    const bytes = Buffer.from(await file.arrayBuffer());
    if (asset.name === candidate.react.archive) archive = bytes;
    return bytes;
  });
  return { release: release.id, assets, archive, metadataAccess };
}

async function publicVerification(candidate, files, publication, location, checkoutRoot = root) {
  const { release, assets, archive, metadataAccess } = await readPublicRelease(candidate, files, publication);
  const dir = join(location, "public");
  mkdirSync(dir, { recursive: true });
  const path = join(dir, candidate.react.archive);
  writeFileSync(path, archive);
  const env = { ...process.env };
  delete env.GH_TOKEN;
  delete env.GITHUB_TOKEN;
  execFileSync(process.execPath, [join(checkoutRoot, "scripts/verify-react-consumer.mjs"), "--archive", path],
    { cwd: checkoutRoot, env, stdio: "inherit", timeout: 300000 });
  return { version: candidate.version, source: candidate.source, release, assets, metadataAccess, reactConsumer: "passed" };
}

if (process.argv[1] && resolve(process.argv[1]) === fileURLToPath(import.meta.url)) {
  const [mode, version, source, destination, branch, run, attempt, candidateRoot, ...extra] = process.argv.slice(2);
  assert.ok(["freeze", "publish", "verify-public", "recover-public"].includes(mode) && version && source && destination && !extra.length,
    "Usage: node scripts/release-library.mjs <freeze|publish|verify-public|recover-public> <version> <source> <dir> [<branch> <run> <attempt> [<candidate checkout>]]");
  assert.equal(process.env.GITHUB_REPOSITORY, repository, "Library release must run in its source repository");
  const location = resolve(destination);
  if (mode === "freeze") {
    assert.ok(branch && run && attempt && !candidateRoot, "Expected branch, Verify run ID and attempt");
    const frozen = await freezeCandidate(version, source, location, branch, run, attempt);
    console.log("Frozen React package " + frozen.react.archive + " sha256:" + frozen.react.sha256);
  } else {
    let origin;
    let checkoutRoot;
    if (mode === "recover-public") {
      assert.ok(branch && run && attempt && candidateRoot, "Expected branch, publication run ID, attempt and candidate checkout");
      checkoutRoot = resolve(candidateRoot);
      origin = await restorePublicationEvidence(version, location, branch, run, attempt);
    } else {
      assert.ok(!branch && !run && !attempt && !candidateRoot, "Use the selected candidate receipt");
    }
    const { dir, candidate } = loadCandidate(version, source, location, {
      requireTags: mode !== "publish", checkoutRoot,
    });
    const files = expectedAssets(dir, candidate);
    const receipt = join(location, receiptName);
    if (mode === "publish") {
      const record = await publishCandidate(candidate, files, publishingIO(version, source, dir, files));
      writeFileSync(receipt, JSON.stringify({ version, source, ...record }, null, 2) + "\n");
    } else {
      const record = JSON.parse(readFileSync(receipt, "utf8"));
      assert.deepEqual([record.version, record.source], [version, source], "Wrong publication receipt");
      const result = await publicVerification(candidate, files, record, location, checkoutRoot);
      if (origin) result.publicationEvidence = origin;
      writeFileSync(join(location, "public-verification.json"), JSON.stringify(result, null, 2) + "\n");
    }
  }
}
