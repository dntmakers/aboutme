import { readdirSync } from "node:fs";
import { posix } from "node:path";

import { existsIn, onDisk, readIn, resolveIn } from "./rootfs.mjs";
import { isNoticeFile } from "./files.mjs";

export function parseApk(text) {
  return text
    .split(/\n\n+/u)
    .filter(
      (block) =>
        block.startsWith("C:") ||
        block.includes("\nP:") ||
        block.startsWith("P:"),
    )
    .map((block) => {
      const pkg = { manager: "apk", files: [] };
      let directory = "/";
      for (const line of block.split("\n")) {
        const value = line.slice(2);
        if (line.startsWith("P:")) pkg.name = value;
        else if (line.startsWith("V:")) pkg.version = value;
        else if (line.startsWith("L:")) pkg.spdx = value;
        else if (line.startsWith("o:")) pkg.origin = value;
        else if (line.startsWith("c:")) pkg.commit = value;
        else if (line.startsWith("F:")) directory = `/${value}`;
        else if (line.startsWith("R:"))
          pkg.files.push(posix.join(directory, value));
      }
      return pkg;
    });
}

const debianLicences = new Map(
  Object.entries({
    "gpl-1+": "GPL-1.0-or-later",
    "gpl-2": "GPL-2.0-only",
    "gpl-2+": "GPL-2.0-or-later",
    "gpl-3": "GPL-3.0-only",
    "gpl-3+": "GPL-3.0-or-later",
    "lgpl-2": "LGPL-2.0-only",
    "lgpl-2+": "LGPL-2.0-or-later",
    "lgpl-2.1": "LGPL-2.1-only",
    "lgpl-2.1+": "LGPL-2.1-or-later",
    "lgpl-3": "LGPL-3.0-only",
    "lgpl-3+": "LGPL-3.0-or-later",
    expat: "MIT",
    mit: "MIT",
    isc: "ISC",
    "bsd-2-clause": "BSD-2-Clause",
    "bsd-3-clause": "BSD-3-Clause",
    "apache-2.0": "Apache-2.0",
    "apache-2": "Apache-2.0",
    "mpl-1.1": "MPL-1.1",
    "mpl-2.0": "MPL-2.0",
    zlib: "Zlib",
    "ofl-1.1": "OFL-1.1",
    "cc0-1.0": "CC0-1.0",
    "public-domain": "LicenseRef-public-domain",
  }),
);

export function debianExpression(copyright) {
  if (!/^Format:.*copyright-format/imu.test(copyright)) return "NOASSERTION";
  const names = new Set();
  for (const [, value] of copyright.matchAll(/^License:[ \t]*(\S.*)$/gmu)) {
    for (const part of value.split(/\s+(?:or|and)\s+|,/iu)) {
      const short = part
        .trim()
        .split(/\s+with\s+/iu)[0]
        .trim();
      if (short === "") continue;
      names.add(
        debianLicences.get(short.toLowerCase()) ??
          `LicenseRef-${short.replace(/[^A-Za-z0-9.-]+/gu, "-")}`,
      );
    }
  }
  return names.size === 0 ? "NOASSERTION" : [...names].sort().join(" AND ");
}

export function parseDpkg(status) {
  return status
    .split(/\n\n+/u)
    .map((block) => {
      const field = (name) =>
        new RegExp(`^${name}: (.*)$`, "mu").exec(block)?.[1];
      const source = /^(\S+)(?: \((.+)\))?$/u.exec(field("Source") ?? "");
      return {
        manager: "dpkg",
        name: field("Package"),
        version: field("Version"),
        installed: / installed$/u.test(field("Status") ?? ""),
        source: source?.[1] ?? field("Package"),
        sourceVersion: source?.[2] ?? field("Version"),
      };
    })
    .filter((pkg) => pkg.name !== undefined && pkg.installed);
}

const apkDatabase = "/lib/apk/db/installed";
const dpkgDatabase = "/var/lib/dpkg/status";
const dpkgInfo = "/var/lib/dpkg/info";

export function readPackages(rootfs) {
  if (existsIn(rootfs, apkDatabase)) {
    return parseApk(readIn(rootfs, apkDatabase).toString()).map((pkg) => ({
      ...pkg,
      notices: pkg.files.filter(
        (path) =>
          path.startsWith("/usr/share/") && isNoticeFile(posix.basename(path)),
      ),
    }));
  }
  if (!existsIn(rootfs, dpkgDatabase)) return [];
  const lists = readdirSync(onDisk(rootfs, resolveIn(rootfs, dpkgInfo))).filter(
    (name) => name.endsWith(".list"),
  );
  return parseDpkg(readIn(rootfs, dpkgDatabase).toString()).map((pkg) => {
    const files = lists
      .filter(
        (name) =>
          name === `${pkg.name}.list` || name.startsWith(`${pkg.name}:`),
      )
      .flatMap((name) =>
        readIn(rootfs, `${dpkgInfo}/${name}`)
          .toString()
          .split("\n")
          .filter(Boolean),
      );
    const copyright = `/usr/share/doc/${pkg.name}/copyright`;
    const has = existsIn(rootfs, copyright);
    return {
      ...pkg,
      files,
      notices: has ? [copyright] : [],
      spdx: has
        ? debianExpression(readIn(rootfs, copyright).toString())
        : "NOASSERTION",
    };
  });
}

export function diversionTargets(rootfs) {
  const path = "/var/lib/dpkg/diversions";
  if (!existsIn(rootfs, path)) return [];
  const lines = readIn(rootfs, path).toString().split("\n").filter(Boolean);
  return lines.filter((_, index) => index % 3 === 1);
}

export function apkRepositories(policy) {
  const repositories = new Map();
  let name;
  for (const line of policy.split("\n")) {
    const header = /^(\S+) policy:$/u.exec(line);
    if (header) name = header[1];
    const repository = /\/(main|community)\/?$/u.exec(line.trim());
    if (repository && name !== undefined && !repositories.has(name))
      repositories.set(name, repository[1]);
  }
  return repositories;
}

export function sourceUrl(pkg, repositories) {
  if (pkg.manager === "dpkg") {
    return `https://launchpad.net/ubuntu/+source/${pkg.source}/${pkg.sourceVersion}`;
  }
  const repository = repositories.get(pkg.name);
  if (repository === undefined)
    throw new Error(`${pkg.name}: apk policy names no repository`);
  if (!pkg.commit || !pkg.origin)
    throw new Error(`${pkg.name}: the apk database has no source commit`);
  return `https://gitlab.alpinelinux.org/alpine/aports/-/tree/${pkg.commit}/${repository}/${pkg.origin}`;
}
