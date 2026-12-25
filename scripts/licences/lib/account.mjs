import { mkdirSync, writeFileSync } from "node:fs";
import { dirname, join, posix } from "node:path";

import { appendIndex, writeBundle } from "./bundle.mjs";
import { creditsFrom } from "./chromium.mjs";
import { diversionTargets, readPackages, sourceUrl } from "./packages.mjs";
import {
  canonical,
  existsIn,
  globPattern,
  readIn,
  treeHash,
  walk,
} from "./rootfs.mjs";

export function baseInventoryFailures(basePackages, inventory, ref) {
  if (inventory.image !== ref) {
    return [
      `base inventory is for ${inventory.image}, the Dockerfile uses ${ref}`,
    ];
  }
  const actual = new Map(basePackages.map((pkg) => [pkg.name, pkg.version]));
  const failures = [];
  for (const [name, version] of Object.entries(inventory.packages)) {
    if (actual.get(name) !== version) {
      failures.push(
        `base package ${name}: inventory has ${version}, image has ${actual.get(name) ?? "nothing"}`,
      );
    }
  }
  for (const [name, version] of actual) {
    if (!(name in inventory.packages))
      failures.push(`base package ${name} ${version} is not in the inventory`);
  }
  return failures;
}

export const pathsFor = (component, arch) =>
  Array.isArray(component.paths)
    ? component.paths
    : (component.paths[arch] ?? []);

function componentFailures(rootfs, component, arch) {
  const expected = component.sha256[arch];
  if (expected === undefined)
    return [`component ${component.name}: no sha256 for ${arch}`];
  let actual;
  try {
    actual = treeHash(rootfs, pathsFor(component, arch));
  } catch (error) {
    return [`component ${component.name}: ${error.message}`];
  }
  return actual === expected
    ? []
    : [
        `component ${component.name} ${component.version}: content sha256 is ${actual}, its entry says ${expected}`,
      ];
}

export function unaccounted(rootfs, packages, config, arch) {
  const owned = new Set();
  for (const path of [
    ...packages.flatMap((pkg) => pkg.files),
    ...diversionTargets(rootfs),
  ]) {
    owned.add(canonical(rootfs, path));
  }
  const prefixes = [
    ...(config.buildOutput ?? []),
    ...(config.components ?? []).flatMap((component) =>
      pathsFor(component, arch),
    ),
  ].map((path) => canonical(rootfs, path));
  const generated = (config.generated ?? []).map(globPattern);
  const loose = [];
  for (const { path, link, size } of walk(rootfs)) {
    if (link || size === 0 || owned.has(path)) continue;
    if (
      prefixes.some(
        (prefix) => path === prefix || path.startsWith(`${prefix}/`),
      )
    )
      continue;
    if (generated.some((pattern) => pattern.test(path))) continue;
    loose.push(path);
  }
  return loose;
}

const sourceOffer = (version) => `Written offer for corresponding source

The base layers of this image contain software under the GNU General Public
License and the GNU Lesser General Public License. BASE-IMAGES.txt lists each
package with its exact version and where to get its source.

For three years from the release of this image (${version}), aboutme also
provides the complete corresponding source of every GPL or LGPL component in
this image to anyone who asks, on a medium customarily used for software
interchange, for no more than the cost of providing it. Write to
danny@aboutme.vn and name the image and its version.
`;

function componentEntry(rootfs, repo, component) {
  const files = [
    ...(component.imageFiles ?? []).map((path) => ({
      text: readIn(rootfs, path),
      rel: posix.basename(path),
    })),
    ...(component.repoFiles ?? []).map((path) => ({
      source: join(repo, path),
      rel: posix.basename(path),
    })),
  ];
  if (component.chromiumCredits !== undefined) {
    const paks = component.chromiumCredits.filter((path) =>
      existsIn(rootfs, path),
    );
    if (paks.length !== 1)
      throw new Error(
        `component ${component.name}: expected one resources.pak`,
      );
    files.push({
      text: creditsFrom(readIn(rootfs, paks[0])),
      rel: "credits.html",
    });
  }
  if (files.length === 0)
    throw new Error(`component ${component.name}: no licence files`);
  return {
    kind: "base-layer",
    ecosystem: "base",
    name: component.name,
    version: component.version,
    spdx: component.spdx,
    files,
  };
}

const row = (...fields) => fields.join("\t");

export function accountImage({
  repo,
  rootfs,
  baseRootfs,
  baseRef,
  inventory,
  config,
  arch,
  out,
  version,
  repositories,
}) {
  const failures = [];
  const packages =
    rootfs === undefined
      ? []
      : readPackages(rootfs).sort((a, b) => a.name.localeCompare(b.name));
  if (baseRootfs !== undefined) {
    failures.push(
      ...baseInventoryFailures(readPackages(baseRootfs), inventory, baseRef),
    );
  }
  const entries = [];
  const rows = [];
  for (const pkg of packages) {
    try {
      rows.push(
        row(
          "package",
          pkg.name,
          pkg.version,
          pkg.spdx,
          sourceUrl(pkg, repositories),
        ),
      );
    } catch (error) {
      failures.push(error.message);
    }
    if (pkg.notices.some((path) => existsIn(rootfs, path))) continue;
    const notices = inventory?.notices?.[pkg.name];
    if (!notices) {
      failures.push(
        `base package ${pkg.name} ${pkg.version}: no licence file in the image or third_party/licences/base`,
      );
      continue;
    }
    entries.push({
      kind: "base-layer",
      ecosystem: "base",
      name: pkg.name,
      version: pkg.version,
      spdx: pkg.spdx,
      files: notices.map((path) => ({
        source: join(repo, "third_party/licences/base", path),
        rel: posix.basename(path),
      })),
    });
  }
  for (const component of config.components ?? []) {
    failures.push(...componentFailures(rootfs, component, arch));
    try {
      entries.push(componentEntry(rootfs, repo, component));
      rows.push(
        row(
          "component",
          component.name,
          component.version,
          component.spdx,
          component.source,
        ),
      );
    } catch (error) {
      failures.push(error.message);
    }
  }
  if (rootfs !== undefined) {
    failures.push(
      ...unaccounted(rootfs, packages, config, arch).map(
        (path) => `unaccounted file: ${path}`,
      ),
    );
  }
  if (failures.length > 0) throw new Error(failures.join("\n"));

  writeBundle(out, entries);
  const header = [
    `Base images and installed software of this aboutme image (${version}, linux/${arch}).`,
    "Each line: kind, name, version, SPDX licence, source URL; separated by tabs.",
    "Alpine source files are mirrored at https://distfiles.alpinelinux.org/distfiles/",
    "",
    ...(baseRef === undefined ? [] : [row("base-image", baseRef)]),
  ];
  const target = join(out, "BASE-IMAGES.txt");
  mkdirSync(dirname(target), { recursive: true });
  writeFileSync(target, `${[...header, ...rows].join("\n")}\n`);
  writeFileSync(join(out, "SOURCE-OFFER.txt"), sourceOffer(version));
  if (baseRef !== undefined) {
    const [name, digest] = baseRef.split("@");
    appendIndex(out, [
      row("base-layer", name, digest, "NOASSERTION", "BASE-IMAGES.txt"),
    ]);
  }
}
