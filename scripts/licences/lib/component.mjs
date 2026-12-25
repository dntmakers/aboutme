import { basename } from "node:path";

import { classify } from "./classify.mjs";
import { isLicenceText, readText, relativeTo } from "./files.mjs";
import { overrideFor } from "./overrides.mjs";
import { resolveExpression } from "./policy.mjs";

export function buildComponent({
  overrides,
  ecosystem,
  name,
  version,
  root,
  files,
  declared,
}) {
  const id = `${name}@${version}`;
  const override = overrideFor(overrides, ecosystem, name, version);
  const shipped = files.map((path) => ({
    source: path,
    rel: relativeTo(root, path),
  }));
  const base = { kind: "third-party", ecosystem, name, version };
  if (override !== undefined) {
    return {
      ...base,
      spdx: resolveExpression(id, override.spdx),
      files: [...shipped, { source: override.path, rel: `LICENSE.override` }],
    };
  }
  const licenceFiles = files.filter((path) => isLicenceText(basename(path)));
  if (licenceFiles.length === 0) {
    throw new Error(
      `${id}: no licence file; add an override in third_party/licences/overrides.json`,
    );
  }
  if (declared !== undefined) {
    return { ...base, spdx: resolveExpression(id, declared), files: shipped };
  }
  const identified = licenceFiles.flatMap((path) => {
    const ids = classify(readText(path));
    if (ids.length === 0) {
      throw new Error(
        `${id}: unrecognised licence text in ${relativeTo(root, path)}`,
      );
    }
    return ids;
  });
  return {
    ...base,
    spdx: resolveExpression(id, [...new Set(identified)].sort().join(" AND ")),
    files: shipped,
  };
}

export function collectAll(makers) {
  const components = [];
  const failures = [];
  for (const make of makers) {
    try {
      components.push(make());
    } catch (error) {
      failures.push(error.message);
    }
  }
  if (failures.length > 0) throw new Error(failures.sort().join("\n"));
  return components;
}
