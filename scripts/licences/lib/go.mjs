import { existsSync } from "node:fs";
import { dirname, join } from "node:path";

import { buildComponent, collectAll } from "./component.mjs";
import { noticeFilesIn, readText } from "./files.mjs";

export function parseGoList(text) {
  const values = [];
  let depth = 0;
  let start = 0;
  let inString = false;
  for (let i = 0; i < text.length; i += 1) {
    const char = text[i];
    if (inString) {
      if (char === "\\") i += 1;
      else if (char === '"') inString = false;
    } else if (char === '"') inString = true;
    else if (char === "{") {
      if (depth === 0) start = i;
      depth += 1;
    } else if (char === "}") {
      depth -= 1;
      if (depth === 0) values.push(JSON.parse(text.slice(start, i + 1)));
    }
  }
  return values;
}

export function goModules(packages) {
  const modules = new Map();
  for (const pkg of packages) {
    const module = pkg.Module;
    if (module === undefined || module.Main === true) continue;
    const effective = module.Replace ?? module;
    const root = effective.Dir ?? module.Dir;
    const version = effective.Version ?? `replaced-by ${effective.Path}`;
    const key = `${module.Path}@${version}`;
    if (!root || !pkg.Dir)
      throw new Error(`${key}: go list gave no source directory`);
    const entry = modules.get(key) ?? {
      name: module.Path,
      version,
      root,
      dirs: new Set([root]),
    };
    for (let dir = pkg.Dir; dir.startsWith(`${root}/`); dir = dirname(dir)) {
      entry.dirs.add(dir);
    }
    modules.set(key, entry);
  }
  return [...modules.values()].sort((a, b) =>
    `${a.name}@${a.version}`.localeCompare(`${b.name}@${b.version}`),
  );
}

export function goComponents(packages, overrides) {
  return collectAll(
    goModules(packages).map(
      (module) => () =>
        buildComponent({
          overrides,
          ecosystem: "go",
          name: module.name,
          version: module.version,
          root: module.root,
          files: [...module.dirs].sort().flatMap(noticeFilesIn),
        }),
    ),
  );
}

export function goToolchain(goroot) {
  const files = ["LICENSE", "PATENTS"].map((name) => ({
    source: join(goroot, name),
    rel: name,
  }));
  for (const file of files) {
    if (!existsSync(file.source))
      throw new Error(`Go toolchain: ${file.source} is missing`);
  }
  const version = readText(join(goroot, "VERSION")).split("\n")[0].trim();
  return {
    kind: "third-party",
    ecosystem: "go-toolchain",
    name: "go",
    version,
    spdx: "BSD-3-Clause",
    files,
  };
}
