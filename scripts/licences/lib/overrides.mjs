import { existsSync } from "node:fs";
import { join } from "node:path";

import { readJson } from "./files.mjs";

export function loadOverrides(licencesDir) {
  const { overrides } = readJson(join(licencesDir, "overrides.json"));
  const byName = new Map();
  for (const entry of overrides) {
    for (const key of ["ecosystem", "name", "version", "spdx", "url", "file"]) {
      if (typeof entry[key] !== "string" || entry[key] === "") {
        throw new Error(`overrides.json: ${entry.name ?? "?"} misses ${key}`);
      }
    }
    const path = join(licencesDir, entry.file);
    if (!existsSync(path))
      throw new Error(`overrides.json: ${entry.file} does not exist`);
    byName.set(`${entry.ecosystem}:${entry.name}`, { ...entry, path });
  }
  return byName;
}

export function overrideFor(overrides, ecosystem, name, version) {
  const entry = overrides.get(`${ecosystem}:${name}`);
  if (entry === undefined) return undefined;
  if (entry.version !== version) {
    throw new Error(
      `${name}@${version}: override was checked for ${entry.version}; check it again`,
    );
  }
  return entry;
}
