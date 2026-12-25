import { createHash } from "node:crypto";
import {
  copyFileSync,
  lstatSync,
  mkdirSync,
  readdirSync,
  readFileSync,
} from "node:fs";
import { dirname, join, relative, sep } from "node:path";

const noticeName =
  /^(licen[cs]e|copying|copyright|notice|unlicense|mit-license)/iu;
const sourceCode =
  /\.(c|cc|cpp|cjs|css|go|h|java|js|jsx|mjs|py|rs|ts|tsx|vue)$/iu;
const licenceText = /^(licen[cs]e|copying|unlicense|mit-license)/iu;

export const isNoticeFile = (name) =>
  noticeName.test(name) && !sourceCode.test(name);

export const isLicenceText = (name) =>
  licenceText.test(name) && !/\.docs$/iu.test(name);

export const sha256 = (bytes) =>
  createHash("sha256").update(bytes).digest("hex");

export const toPosix = (path) => path.split(sep).join("/");

export function noticeFilesIn(dir) {
  return readdirSync(dir, { withFileTypes: true })
    .filter((entry) => isNoticeFile(entry.name))
    .map((entry) => join(dir, entry.name))
    .filter((path) => {
      const stat = lstatSync(path);
      return stat.isFile() || stat.isSymbolicLink();
    });
}

export function noticeFilesUnder(root) {
  const found = [];
  const visit = (dir) => {
    found.push(...noticeFilesIn(dir));
    for (const entry of readdirSync(dir, { withFileTypes: true })) {
      if (entry.isDirectory() && entry.name !== "node_modules")
        visit(join(dir, entry.name));
    }
  };
  visit(root);
  return found;
}

export function copyInto(source, target) {
  mkdirSync(dirname(target), { recursive: true });
  copyFileSync(source, target);
}

export const relativeTo = (root, path) => toPosix(relative(root, path));

export const readText = (path) => readFileSync(path, "utf8");
export const readJson = (path) => JSON.parse(readText(path));
