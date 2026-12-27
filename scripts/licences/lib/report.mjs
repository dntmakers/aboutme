import { existsSync, readdirSync } from "node:fs";
import { join } from "node:path";

import { readJson } from "./files.mjs";

export function readReports(dir, names) {
  if (!existsSync(dir))
    throw new Error(`no bundler report directory at ${dir}`);
  const present = new Map(
    readdirSync(dir)
      .filter((file) => file.endsWith(".json"))
      .map((file) => [
        file.slice(0, -".json".length),
        readJson(join(dir, file)).modules,
      ]),
  );
  const missing = names.filter((name) => !present.has(name));
  if (missing.length > 0)
    throw new Error(`bundler reports are missing: ${missing.join(", ")}`);
  return names.flatMap((name) => present.get(name));
}
