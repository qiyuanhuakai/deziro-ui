import assert from "node:assert/strict";
import { execFileSync } from "node:child_process";
import { mkdirSync, readFileSync, writeFileSync } from "node:fs";
import { join } from "node:path";
import { expectResponse, github, githubJson, githubPages, githubRepoPath, repository, sha256 } from "./release-github.mjs";
import { revisionPattern, verifyFixtureIntegrity, verifyReleaseIdentity, versionPattern } from "./verify-release-identity.mjs";

export const candidateManifest = "release-candidate.json";
const workflow = ".github/workflows/verify.yml";
const releaseWorkflow = ".github/workflows/release.yml";
const requiredSteps = ["Verify legacy consumers", "Launch Native Explorer", "Verify independent consumers", "Preserve the tested React package"];
const publicationSteps = ["Freeze the package from the selected Verify attempt",
  "Verify remote modules and publish the checked draft", "Preserve publication evidence"];
const targets = [
  ["Linux", "Legacy consumers (ubuntu-24.04)"],
  ["Windows", "Legacy consumers (windows-latest)"],
];
const macTargets = ["macos-26", "macos-26-intel"].map(os => ["Native macOS (" + os + ")",
  ["Test Native and presets", "Launch Native Explorer", "Preserve Native evidence"]]);
const narratorJob = "Native Windows Narrator Speech Recap";

export function verificationEvidence(expected, run, jobs, artifacts) {
  const { source, branch, runId, attempt } = expected;
  assert.deepEqual(
    [run.head_sha, run.head_branch, run.event, run.path, run.head_repository?.full_name,
      String(run.id), String(run.run_attempt), run.status, run.conclusion],
    [source, branch, "push", workflow, repository, runId, attempt, "completed", "success"],
    "Expected a completed Verify attempt on the exact default-branch source",
  );
  const optional = jobs.filter(job => job.name === narratorJob);
  assert.ok(optional.length <= 1, "Duplicate on-demand Narrator job");
  for (const job of optional) {
    assert.deepEqual(
      [job.head_sha, String(job.run_attempt), job.status, job.conclusion],
      [source, attempt, "completed", "skipped"],
      "The on-demand Narrator job must be skipped for default-branch Verify",
    );
    assert.ok(job.steps.every(step => step.conclusion === "skipped"),
      "Unexpected executed step in the skipped Narrator job");
  }
  assert.equal(jobs.length - optional.length, targets.length + macTargets.length,
    "Expected both verification jobs and both macOS jobs in this attempt");
  function validatedJob(name, stepsToCheck) {
    const matches = jobs.filter(job => job.name === name);
    assert.equal(matches.length, 1, "Missing or duplicate verification job: " + name);
    const [job] = matches;
    assert.deepEqual(
      [job.head_sha, String(job.run_attempt), job.status, job.conclusion],
      [source, attempt, "completed", "success"],
      "Verification job did not pass on the selected source and attempt: " + name,
    );
    for (const stepName of stepsToCheck) {
      const steps = job.steps.filter(step => step.name === stepName);
      assert.equal(steps.length, 1, "Missing or duplicate required step: " + stepName);
      assert.deepEqual([steps[0].status, steps[0].conclusion], ["completed", "success"],
        "Required verification step did not pass: " + stepName);
    }
    return job;
  }
  for (const [name, steps] of macTargets) validatedJob(name, steps);
  return targets.map(([os, name]) => {
    const job = validatedJob(name, requiredSteps);
    const artifactName = "tested-react-" + os + "-" + attempt;
    const files = artifacts.filter(artifact => artifact.name === artifactName);
    assert.equal(files.length, 1, "Missing or duplicate artifact: " + artifactName);
    const [artifact] = files;
    assert.equal(artifact.expired, false, "Verification artifact has expired: " + artifactName);
    assert.match(artifact.digest ?? "", /^sha256:[0-9a-f]{64}$/, "Missing artifact digest: " + artifactName);
    assert.ok(Number.isSafeInteger(artifact.id) && Number.isSafeInteger(job.id), "Invalid verification ID");
    return { os, job: job.id, artifact: artifact.id, artifactDigest: artifact.digest };
  });
}

async function downloadEvidence(proof, archive) {
  const response = await expectResponse(await github(githubRepoPath + "/actions/artifacts/" + proof.artifact + "/zip",
    { followDownload: true }), "Download evidence artifact " + proof.artifact);
  const zip = Buffer.from(await response.arrayBuffer());
  assert.equal("sha256:" + sha256(zip), proof.artifactDigest, "The evidence ZIP differs from GitHub's digest");
  writeFileSync(archive, zip);
  return execFileSync("unzip", ["-Z", "-1", archive], { encoding: "utf8" }).trim().split(/\r?\n/).sort();
}

function extractEvidence(archive, dir, filenames) {
  for (const filename of filenames) {
    const bytes = execFileSync("unzip", ["-p", archive, filename], { maxBuffer: 8 * 1024 * 1024 });
    writeFileSync(join(dir, filename), bytes, { flag: "wx" });
  }
}

async function readVerifiedPackage(location, version, source, attempt, runId, proof) {
  const dir = join(location, proof.os);
  mkdirSync(dir);
  const archive = join(dir, "verified.zip");
  const members = await downloadEvidence(proof, archive);
  const filenames = ["deziro-ui-react-" + version.slice(1) + ".tgz", "react-consumer.json"];
  assert.deepEqual(members, filenames, "Unexpected Verify artifact members");
  extractEvidence(archive, dir, filenames);
  if (proof.os === "Linux") verifyFixtureIntegrity(readFileSync(join(dir, filenames[0])));
  const verified = verifyReleaseIdentity(version, source, dir);
  assert.deepEqual(verified.react.verification, { run: runId, attempt, os: proof.os },
    "Package receipt names a different verification job");
  return verified;
}

export async function freezeCandidate(version, source, location, branch, runId, attempt) {
  assert.match(version, versionPattern);
  assert.match(source, revisionPattern);
  assert.match(runId, /^[1-9][0-9]*$/, "Expected a Verify run ID");
  assert.match(attempt, /^[1-9][0-9]*$/, "Expected a Verify attempt");
  const runPath = githubRepoPath + "/actions/runs/" + runId;
  const attemptPath = runPath + "/attempts/" + attempt;
  const [run, jobs, artifacts] = await Promise.all([
    githubJson(attemptPath), githubPages(attemptPath + "/jobs", "jobs"),
    githubPages(runPath + "/artifacts", "artifacts"),
  ]);
  const proofs = verificationEvidence({ source, branch, runId, attempt }, run, jobs, artifacts);
  mkdirSync(location);
  const verified = await Promise.all(proofs.map(proof =>
    readVerifiedPackage(location, version, source, attempt, runId, proof)));
  const [linux, windows] = verified;
  assert.deepEqual(windows.react.files, linux.react.files, "Windows and Linux package file lists differ");
  const frozen = {
    schema: 1,
    source,
    version,
    tags: linux.tags.map(tag => tag.name),
    verification: { run: runId, attempt, targets: proofs.map((proof, index) => ({
      ...proof, packageSha256: verified[index].react.sha256,
    })) },
    react: linux.react,
  };
  const dir = join(location, "Linux");
  writeFileSync(join(dir, candidateManifest), JSON.stringify(frozen, null, 2) + "\n", { flag: "wx" });
  return frozen;
}

export function publicationEvidence({ branch, runId, attempt }, run, jobs, artifacts) {
  assert.deepEqual(
    [run.head_branch, run.event, run.path, run.head_repository?.full_name,
      String(run.id), String(run.run_attempt), run.status],
    [branch, "workflow_dispatch", releaseWorkflow, repository, runId, attempt, "completed"],
    "Expected a completed Release library attempt on the default branch",
  );
  assert.match(run.head_sha ?? "", revisionPattern);
  const matchingJobs = jobs.filter(job => job.name === "Publish verified library assets");
  assert.equal(matchingJobs.length, 1, "Missing or duplicate publication job");
  const [job] = matchingJobs;
  assert.deepEqual([job.head_sha, String(job.run_attempt), job.status],
    [run.head_sha, attempt, "completed"], "Publication job names a different source or attempt");
  for (const name of publicationSteps) {
    const matchingSteps = job.steps.filter(step => step.name === name);
    assert.equal(matchingSteps.length, 1, "Missing or duplicate publication step: " + name);
    const [step] = matchingSteps;
    assert.deepEqual([step.status, step.conclusion], ["completed", "success"],
      "Required publication step did not pass: " + name);
  }
  const matchingArtifacts = artifacts.filter(artifact => artifact.name === "library-release-evidence-" + attempt);
  assert.equal(matchingArtifacts.length, 1, "Missing or duplicate publication evidence artifact");
  const [artifact] = matchingArtifacts;
  assert.equal(artifact.expired, false, "Publication evidence artifact has expired");
  assert.ok(Number.isSafeInteger(artifact.id) && artifact.id > 0, "Invalid publication evidence artifact ID");
  assert.match(artifact.digest ?? "", /^sha256:[0-9a-f]{64}$/, "Missing publication evidence artifact digest");
  return { run: runId, attempt, artifact: artifact.id, artifactDigest: artifact.digest };
}

export async function restorePublicationEvidence(version, location, branch, runId, attempt) {
  assert.match(version, versionPattern);
  assert.match(runId, /^[1-9][0-9]*$/, "Expected a publication run ID");
  assert.match(attempt, /^[1-9][0-9]*$/, "Expected a publication attempt");
  const runPath = githubRepoPath + "/actions/runs/" + runId;
  const attemptPath = runPath + "/attempts/" + attempt;
  const [run, jobs, artifacts] = await Promise.all([
    githubJson(attemptPath), githubPages(attemptPath + "/jobs", "jobs"),
    githubPages(runPath + "/artifacts", "artifacts"),
  ]);
  const proof = publicationEvidence({ branch, runId, attempt }, run, jobs, artifacts);
  mkdirSync(location);
  mkdirSync(join(location, "Linux"));
  const archive = join(location, "publication-evidence.zip");
  const members = await downloadEvidence(proof, archive);
  const required = ["Linux/deziro-ui-react-" + version.slice(1) + ".tgz", "Linux/react-consumer.json",
    "Linux/" + candidateManifest, "publication.json"].sort();
  assert.deepEqual(members.filter(name => name !== "public-verification.json"), required,
    "Unexpected publication evidence artifact members");
  assert.ok(members.length <= required.length + 1, "Duplicate public verification receipt");
  extractEvidence(archive, location, required);
  return proof;
}

export function loadCandidate(version, source, location, { requireTags = false, checkoutRoot } = {}) {
  const dir = join(location, "Linux");
  const verified = verifyReleaseIdentity(version, source, dir, requireTags, checkoutRoot);
  const candidate = JSON.parse(readFileSync(join(dir, candidateManifest), "utf8"));
  assert.deepEqual([candidate.schema, candidate.version, candidate.source], [1, version, source]);
  assert.deepEqual(candidate.tags, verified.tags.map(tag => tag.name));
  assert.deepEqual(candidate.react, verified.react);
  return { dir, candidate, tags: verified.tags };
}
