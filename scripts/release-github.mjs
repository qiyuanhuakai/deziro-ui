import assert from "node:assert/strict";
import { createHash } from "node:crypto";

export const repository = "qiyuanhuakai/deziro-ui";
export const githubRepoPath = "/repos/" + repository;
const api = "https://api.github.com";

export const sha256 = bytes => createHash("sha256").update(bytes).digest("hex");

export async function github(path, { method = "GET", accept = "application/vnd.github+json",
  body, contentType = "application/json", hostname = api, followDownload = false } = {}) {
  const headers = {
    Accept: accept,
    "X-GitHub-Api-Version": "2022-11-28",
    "User-Agent": "deziro-ui-release",
    // Release steps can spend minutes verifying Go modules between API requests.
    Connection: "close",
  };
  if (process.env.GH_TOKEN) headers.Authorization = "Bearer " + process.env.GH_TOKEN;
  if (body !== undefined) headers["Content-Type"] = contentType;
  const response = await fetch(hostname + path, {
    method, headers, body, redirect: "manual", signal: AbortSignal.timeout(30000),
  });
  if (method === "GET" && [302, 307].includes(response.status) && followDownload) {
    const location = new URL(response.headers.get("location"));
    assert.equal(location.protocol, "https:");
    return fetch(location, { signal: AbortSignal.timeout(30000) });
  }
  return response;
}

export async function expectResponse(response, label) {
  assert.ok(response.ok, label + " returned HTTP " + response.status);
  return response;
}

export async function githubJson(path, options) {
  return (await expectResponse(await github(path, options), path)).json();
}

export async function githubPages(path, property) {
  const all = [];
  for (let page = 1; page <= 25; page++) {
    const separator = path.includes("?") ? "&" : "?";
    const data = await githubJson(path + separator + "per_page=100&page=" + page);
    const entries = property ? data[property] : data;
    assert.ok(Array.isArray(entries), "Unexpected paginated response: " + path);
    all.push(...entries);
    if (entries.length < 100) return all;
  }
  throw Error("Too many pages to verify " + path);
}
