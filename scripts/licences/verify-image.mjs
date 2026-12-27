#!/usr/bin/env node
import { existsSync } from "node:fs";
import { join, resolve } from "node:path";
import { fileURLToPath } from "node:url";

import { readIndex } from "./lib/bundle.mjs";
import { readJson, readText } from "./lib/files.mjs";

const publicNoticePath = "app/.output/public/licenses/THIRD_PARTY_NOTICES.txt";

export function imageFailures(root, name) {
  const licences = join(root, "licenses");
  const failures = [];
  for (const file of ["INDEX.txt", "BASE-IMAGES.txt", "SOURCE-OFFER.txt"]) {
    if (!existsSync(join(licences, file)))
      failures.push(`/licenses/${file} is missing`);
  }
  if (failures.length > 0) return failures;
  const index = readIndex(licences);
  if (
    !index.some(
      (line) => line.kind === "first-party" && line.name === "aboutme",
    )
  ) {
    failures.push("INDEX.txt has no first-party aboutme entry");
  }
  for (const line of index) {
    for (const path of line.paths) {
      if (!existsSync(join(licences, path)))
        failures.push(`${line.name}: /licenses/${path} is missing`);
    }
  }
  if (name !== "web") return failures;
  const report = join(licences, "client-packages.json");
  const notice = join(root, publicNoticePath);
  if (!existsSync(report))
    return [...failures, "/licenses/client-packages.json is missing"];
  if (!existsSync(notice))
    return [...failures, `/${publicNoticePath} is missing`];
  const text = readText(notice);
  const packages = readJson(report);
  if (packages.length === 0) failures.push("the client chunk report is empty");
  for (const entry of packages) {
    const at = entry.lastIndexOf("@");
    if (!text.includes(`\n== ${entry.slice(0, at)} ${entry.slice(at + 1)} (`)) {
      failures.push(`${entry} is not in the public notice`);
    }
  }
  return failures;
}

if (
  process.argv[1] &&
  resolve(process.argv[1]) === fileURLToPath(import.meta.url)
) {
  const [root, name] = process.argv.slice(2);
  if (!root || !name) {
    process.stderr.write("usage: verify-image.mjs <image-root> <image-name>\n");
    process.exitCode = 2;
  } else {
    const failures = imageFailures(root, name);
    if (failures.length > 0) {
      process.stderr.write(`verify-image:\n${failures.join("\n")}\n`);
      process.exitCode = 1;
    }
  }
}
