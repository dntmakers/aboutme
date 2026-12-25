#!/usr/bin/env node
import { execFileSync } from "node:child_process";
import { resolve } from "node:path";
import { setTimeout as wait } from "node:timers/promises";
import { fileURLToPath } from "node:url";

const title = "A source URL of a published image is missing";
const maxBytes = 64 * 1024 * 1024;

export function sourceUrls(text) {
  return text
    .split("\n")
    .map((line) => line.split("\t"))
    .filter(([kind]) => kind === "package" || kind === "component")
    .map((fields) => fields[4]);
}

export async function probe(url, request = fetch, pause = wait) {
  let status = "no answer";
  for (let attempt = 1; attempt <= 4; attempt += 1) {
    try {
      const response = await request(url, {
        method: "HEAD",
        redirect: "follow",
        signal: AbortSignal.timeout(30_000),
      });
      if (response.ok) return { url, state: "present" };
      if (response.status === 404 || response.status === 410)
        return { url, state: "missing" };
      status = `status ${response.status}`;
    } catch (error) {
      status = error.name;
    }
    if (attempt < 4) await pause(attempt * 5_000);
  }
  return { url, state: "unknown", status };
}

export async function checkAll(releases, check = probe) {
  const users = new Map();
  for (const { tag, text } of releases) {
    for (const url of sourceUrls(text))
      users.set(url, new Set([...(users.get(url) ?? []), tag]));
  }
  const missing = [];
  const unknown = [];
  for (const [url, tags] of users) {
    const result = await check(url);
    if (result.state === "missing") missing.push({ url, tags: [...tags] });
    if (result.state === "unknown")
      unknown.push({ url, status: result.status });
  }
  return { count: users.size, missing, unknown };
}

export const issueBody = (missing) =>
  [
    "The weekly source check found source URLs that no longer answer.",
    "Within seven days, upload that source version to the affected releases as an asset and",
    "update their base-images files, or make the affected images unavailable from the registry.",
    "See docs/design/third-party-licences.md.",
    "",
    ...missing.map(({ url, tags }) => `- ${url} (${tags.join(", ")})`),
    "",
  ].join("\n");

const gh = (...args) =>
  execFileSync("gh", args, { encoding: "utf8", maxBuffer: maxBytes });

function publishedReleases(repository) {
  const assets = JSON.parse(
    gh(
      "api",
      "--paginate",
      "--slurp",
      `repos/${repository}/releases?per_page=100`,
    ),
  )
    .flat()
    .filter((release) => !release.draft)
    .flatMap((release) =>
      release.assets
        .filter((asset) => /^base-images-.*\.txt$/u.test(asset.name))
        .map((asset) => ({ tag: release.tag_name, id: asset.id })),
    );
  return assets.map(({ tag, id }) => ({
    tag,
    text: gh(
      "api",
      "-H",
      "Accept: application/octet-stream",
      `repos/${repository}/releases/assets/${id}`,
    ),
  }));
}

async function main() {
  const repository = process.env.GH_REPO;
  if (!repository) throw new Error("GH_REPO is required");
  const { count, missing, unknown } = await checkAll(
    publishedReleases(repository),
  );
  process.stdout.write(`checked ${count} source URLs\n`);
  if (missing.length > 0) {
    const open = JSON.parse(
      gh(
        "issue",
        "list",
        "--state",
        "open",
        "--search",
        `"${title}" in:title`,
        "--json",
        "number",
      ),
    );
    if (open.length === 0)
      gh("issue", "create", "--title", title, "--body", issueBody(missing));
    else
      gh(
        "issue",
        "comment",
        String(open[0].number),
        "--body",
        issueBody(missing),
      );
    process.stderr.write(`${issueBody(missing)}\n`);
  }
  for (const { url, status } of unknown)
    process.stderr.write(`could not check ${url}: ${status}\n`);
  if (missing.length > 0 || unknown.length > 0) process.exitCode = 1;
}

if (
  process.argv[1] &&
  resolve(process.argv[1]) === fileURLToPath(import.meta.url)
) {
  main().catch((error) => {
    process.stderr.write(`check-sources: ${error.message}\n`);
    process.exitCode = 1;
  });
}
