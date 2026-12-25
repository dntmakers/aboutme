import { existsSync, readdirSync, realpathSync } from "node:fs";
import { createRequire } from "node:module";
import { join } from "node:path";

import { buildComponent, collectAll } from "./component.mjs";
import { noticeFilesUnder, readJson, toPosix } from "./files.mjs";

const virtualModules = [
  [/(^|\0)vite\/(preload-helper|modulepreload-polyfill)/u, ["vite"]],
  [/plugin-vue:export-helper/u, ["@vitejs/plugin-vue"]],
  [/(^|\0)rolldown[:/]runtime/u, ["vite", "rolldown"]],
  [/commonjsHelpers/u, ["nitropack", "@rollup/plugin-commonjs"]],
];

const manifestAt = (dir) => {
  const path = join(dir, "package.json");
  if (!existsSync(path)) return undefined;
  const manifest = readJson(path);
  return manifest.name && manifest.version ? manifest : undefined;
};

export function packageRootOf(file) {
  const path = toPosix(file);
  const marker = path.lastIndexOf("/node_modules/");
  if (marker === -1) return undefined;
  const parts = path.slice(marker + "/node_modules/".length).split("/");
  const depth = parts[0].startsWith("@") ? 2 : 1;
  const root = `${path.slice(0, marker)}/node_modules/${parts.slice(0, depth).join("/")}`;
  return manifestAt(root) === undefined ? undefined : root;
}

function resolvePackage(chain, fromDir) {
  let dir = fromDir;
  for (const name of chain) {
    const require = createRequire(join(dir, "package.json"));
    const paths = require.resolve.paths(name) ?? [];
    const found = paths
      .map((base) => join(base, name))
      .find((path) => existsSync(join(path, "package.json")));
    if (found === undefined) return undefined;
    dir = realpathSync(found);
  }
  return dir;
}

export function moduleRoots(ids, appDir) {
  const roots = new Set();
  const unknown = [];
  for (const id of ids) {
    const virtual = virtualModules.find(([pattern]) => pattern.test(id));
    if (virtual !== undefined) {
      const root = resolvePackage(virtual[1], appDir);
      if (root === undefined) unknown.push(id);
      else roots.add(root);
      continue;
    }
    const file = id.replace(/^\0+/u, "").replace(/[?#].*$/u, "");
    if (!file.includes("/node_modules/")) continue;
    const root = packageRootOf(file);
    if (root === undefined) unknown.push(id);
    else roots.add(realpathSync(root));
  }
  if (unknown.length > 0) {
    throw new Error(
      `bundled modules without a package:\n${unknown.join("\n")}`,
    );
  }
  return roots;
}

export const packageRootNamed = (name, appDir) =>
  resolvePackage([name], appDir);

export function installedRoot(store, name, version) {
  const prefix = `${name.replace("/", "+")}@${version}`;
  const found = readdirSync(store).find(
    (entry) => entry === prefix || entry.startsWith(`${prefix}_`),
  );
  if (found === undefined)
    throw new Error(`${name}@${version}: not in the pnpm store at ${store}`);
  return join(store, found, "node_modules", name);
}

export function tracedRoots(nodeModules, store) {
  if (!existsSync(nodeModules)) return new Set();
  const roots = new Set();
  const visit = (dir) => {
    for (const entry of readdirSync(dir, { withFileTypes: true })) {
      if (!entry.isDirectory()) continue;
      const path = join(dir, entry.name);
      if (entry.name.startsWith("@") || entry.name.startsWith(".")) {
        visit(path);
        continue;
      }
      const manifest = manifestAt(path);
      if (manifest !== undefined)
        roots.add(installedRoot(store, manifest.name, manifest.version));
      if (existsSync(join(path, "node_modules")))
        visit(join(path, "node_modules"));
    }
  };
  visit(nodeModules);
  return roots;
}

export function declaredLicence(manifest) {
  if (typeof manifest.license === "string") return manifest.license;
  if (manifest.license?.type) return manifest.license.type;
  if (Array.isArray(manifest.licenses))
    return manifest.licenses.map((entry) => entry.type).join(" OR ");
  return "";
}

export function npmComponents(roots, overrides) {
  const unique = new Map();
  for (const root of [...roots].sort()) {
    const manifest = manifestAt(root);
    const key = `${manifest.name}@${manifest.version}`;
    if (!unique.has(key)) unique.set(key, { root, manifest });
  }
  return collectAll(
    [...unique.keys()].sort().map((key) => () => {
      const { root, manifest } = unique.get(key);
      return buildComponent({
        overrides,
        ecosystem: "npm",
        name: manifest.name,
        version: manifest.version,
        root,
        files: noticeFilesUnder(root),
        declared: declaredLicence(manifest),
      });
    }),
  );
}
