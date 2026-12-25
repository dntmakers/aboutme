import { existsSync, mkdirSync, writeFileSync } from "node:fs";
import { dirname, join } from "node:path";

import { copyInto, readText } from "./files.mjs";

const directoryOf = (component) => {
  const safe = `${component.name}@${component.version}`.replace(
    /[^A-Za-z0-9._@+-]+/gu,
    "_",
  );
  return `components/${component.ecosystem}/${safe}`;
};

const indexLine = ({ kind, name, version, spdx }, paths) =>
  [kind, name, version, spdx, paths.join(",")].join("\t");

export function firstParty(repo, version) {
  return {
    kind: "first-party",
    ecosystem: "first-party",
    name: "aboutme",
    version,
    spdx: "AGPL-3.0-only",
    files: [{ source: join(repo, "LICENSE"), rel: "LICENSE" }],
  };
}

export function writeBundle(out, components) {
  mkdirSync(out, { recursive: true });
  const lines = components.map((component) => {
    const directory = directoryOf(component);
    const paths = component.files.map((file) => {
      const path = `${directory}/${file.rel}`;
      const target = join(out, path);
      if (file.text === undefined) copyInto(file.source, target);
      else {
        mkdirSync(dirname(target), { recursive: true });
        writeFileSync(target, file.text);
      }
      return path;
    });
    return indexLine(component, paths);
  });
  appendIndex(out, lines);
}

export function appendIndex(out, lines) {
  const index = join(out, "INDEX.txt");
  const present = existsSync(index)
    ? readText(index).split("\n").filter(Boolean)
    : [];
  writeFileSync(index, `${[...new Set([...present, ...lines])].join("\n")}\n`);
}

export function readIndex(out) {
  return readText(join(out, "INDEX.txt"))
    .split("\n")
    .filter(Boolean)
    .map((line) => {
      const [kind, name, version, spdx, paths] = line.split("\t");
      return { kind, name, version, spdx, paths: paths.split(",") };
    });
}

export const noticeHeading = (component) =>
  `== ${component.name} ${component.version} (${component.spdx})`;

export function publicNotice(components) {
  const head = [
    "Third-party notices for the aboutme web application.",
    "aboutme is free software under AGPL-3.0: https://github.com/dntmakers/aboutme",
    "Font licences: /font-licenses/THIRD_PARTY_NOTICES.txt",
    "",
  ].join("\n");
  const body = components.map((component) => {
    const texts = component.files.map(
      (file) =>
        `-- ${file.rel}\n${(file.text ?? readText(file.source)).trimEnd()}\n`,
    );
    return `${noticeHeading(component)}\n\n${texts.join("\n")}`;
  });
  return `${head}\n${body.join("\n")}`;
}
