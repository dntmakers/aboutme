import { lstatSync, readdirSync, readFileSync, readlinkSync } from "node:fs";
import { join, posix } from "node:path";

import { sha256 } from "./files.mjs";

const skipped = new Set(["/dev", "/proc", "/sys"]);

const statOf = (path) => {
  try {
    return lstatSync(path);
  } catch {
    return undefined;
  }
};

export const onDisk = (rootfs, path) => join(rootfs, path);

export function resolveIn(rootfs, path, depth = 0) {
  if (depth > 40) throw new Error(`symlink loop at ${path}`);
  let current = "/";
  const parts = path.split("/").filter(Boolean);
  for (let i = 0; i < parts.length; i += 1) {
    const next = posix.join(current, parts[i]);
    if (statOf(onDisk(rootfs, next))?.isSymbolicLink()) {
      const target = readlinkSync(onDisk(rootfs, next));
      const resolved = posix.resolve(current, target);
      return resolveIn(
        rootfs,
        posix.join(resolved, ...parts.slice(i + 1)),
        depth + 1,
      );
    }
    current = next;
  }
  return current;
}

export const canonical = (rootfs, path) =>
  posix.join(resolveIn(rootfs, posix.dirname(path)), posix.basename(path));

export const existsIn = (rootfs, path) =>
  statOf(onDisk(rootfs, resolveIn(rootfs, path))) !== undefined;

export const readIn = (rootfs, path) =>
  readFileSync(onDisk(rootfs, resolveIn(rootfs, path)));

export function* walk(rootfs, path = "/") {
  const stat = statOf(onDisk(rootfs, path));
  if (stat === undefined) return;
  if (stat.isDirectory()) {
    for (const name of readdirSync(onDisk(rootfs, path)).sort()) {
      const child = posix.join(path, name);
      if (!skipped.has(child)) yield* walk(rootfs, child);
    }
    return;
  }
  yield { path, link: stat.isSymbolicLink(), size: stat.size };
}

export function treeHash(rootfs, paths) {
  const lines = [];
  for (const path of paths) {
    const start = canonical(rootfs, path);
    if (statOf(onDisk(rootfs, start)) === undefined)
      throw new Error(`${path} does not exist`);
    for (const entry of walk(rootfs, start)) {
      const value = entry.link
        ? `l:${readlinkSync(onDisk(rootfs, entry.path))}`
        : `f:${sha256(readFileSync(onDisk(rootfs, entry.path)))}`;
      lines.push(`${entry.path}\0${value}`);
    }
  }
  return sha256(`${lines.sort().join("\n")}\n`);
}

export function globPattern(glob) {
  const source = glob
    .split(/(\*\*|\*)/u)
    .map((part) => {
      if (part === "**") return ".*";
      if (part === "*") return "[^/]*";
      return part.replace(/[.+?^${}()|[\]\\]/gu, "\\$&");
    })
    .join("");
  return new RegExp(`^${source}$`, "u");
}
