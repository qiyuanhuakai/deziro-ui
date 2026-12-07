import assert from "node:assert/strict";
import { execFileSync } from "node:child_process";
import { mkdirSync, readFileSync, writeFileSync } from "node:fs";
import { join } from "node:path";
import { expectResponse, github, githubJson, githubPages, githubRepoPath, repository, sha256 } from "./release-github.mjs";
import { revisionPattern, verifyReleaseIdentity, versionPattern } from "./verify-release-identity.mjs";

export const candidateManifest = "release-candidate.json";
const workflow = ".github/workflows/verify.yml";
const requiredSteps = ["Verify legacy consumers", "Verify independent consumers", "Preserve the tested React package"];
const targets = [
  ["Linux", "Legacy consumers (ubuntu-24.04)"],
  ["Windows", "Legacy consumers (windows-latest)"],
];

export function verificationEvidence(expected, run, jobs, artifacts) {
  const { source, branch, runId, attempt } = expected;
  assert.deepEqual(
    [run.head_sha, run.head_branch, run.event, run.path, run.head_repository?.full_name,
      String(run.id), String(run.run_attempt), run.status, run.conclusion],
    [source, branch, "push", workflow, repository, runId, attempt, "completed", "success"],
    "Expected a completed Verify attempt on the exact default-branch source",
  );
  assert.equal(jobs.length, targets.length, "Expected both verification jobs in this attempt");
  return targets.map(([os, name]) => {
    const matches = jobs.filter(job => job.name === name);
    assert.equal(matches.length, 1, "Missing or duplicate verification job: " + name);
    const [job] = matches;
    assert.deepEqual(
      [job.head_sha, String(job.run_attempt), job.status, job.conclusion],
      [source, attempt, "completed", "success"],
      "Verification job did not pass on the selected source and attempt: " + name,
    );
    for (const stepName of requiredSteps) {
      const steps = job.steps.filter(step => step.name === stepName);
      assert.equal(steps.length, 1, "Missing or duplicate required step: " + stepName);
      assert.deepEqual([steps[0].status, steps[0].conclusion], ["completed", "success"],
        "Required verification step did not pass: " + stepName);
    }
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

async function readVerifiedPackage(location, version, source, attempt, runId, proof) {
  const dir = join(location, proof.os);
  mkdirSync(dir);
  const archive = join(dir, "verified.zip");
  const response = await expectResponse(await github(githubRepoPath + "/actions/artifacts/" + proof.artifact + "/zip",
    { followDownload: true }), "Download Verify artifact " + proof.artifact);
  const zip = Buffer.from(await response.arrayBuffer());
  assert.equal("sha256:" + sha256(zip), proof.artifactDigest, "The Verify artifact ZIP differs from GitHub's digest");
  writeFileSync(archive, zip);
  const filenames = ["deziro-ui-react-" + version.slice(1) + ".tgz", "react-consumer.json"];
  const members = execFileSync("unzip", ["-Z", "-1", archive], { encoding: "utf8" }).trim().split("\n").sort();
  assert.deepEqual(members, filenames, "Unexpected Verify artifact members");
  for (const filename of filenames) {
    const bytes = execFileSync("unzip", ["-p", archive, filename], { maxBuffer: 8 * 1024 * 1024 });
    writeFileSync(join(dir, filename), bytes);
  }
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

export function loadCandidate(version, source, location) {
  const dir = join(location, "Linux");
  const verified = verifyReleaseIdentity(version, source, dir);
  const candidate = JSON.parse(readFileSync(join(dir, candidateManifest), "utf8"));
  assert.deepEqual([candidate.schema, candidate.version, candidate.source], [1, version, source]);
  assert.deepEqual(candidate.tags, verified.tags.map(tag => tag.name));
  assert.deepEqual(candidate.react, verified.react);
  return { dir, candidate, tags: verified.tags };
}
