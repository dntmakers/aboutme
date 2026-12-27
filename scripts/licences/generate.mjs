#!/usr/bin/env node
import { mkdirSync, writeFileSync } from "node:fs";
import { dirname, join, resolve } from "node:path";
import { fileURLToPath } from "node:url";
import { parseArgs } from "node:util";

import { accountImage } from "./lib/account.mjs";
import { firstParty, publicNotice, writeBundle } from "./lib/bundle.mjs";
import { readJson, readText } from "./lib/files.mjs";
import { goComponents, goToolchain, parseGoList } from "./lib/go.mjs";
import {
  moduleRoots,
  npmComponents,
  packageRootNamed,
  tracedRoots,
} from "./lib/npm.mjs";
import { loadOverrides } from "./lib/overrides.mjs";
import { apkRepositories } from "./lib/packages.mjs";
import { readReports } from "./lib/report.mjs";
import { fontComponents, vendoredComponents } from "./lib/vendored.mjs";

export const clientReports = ["vite-client", "hydration"];
export const serverReports = [
  "vite-ssr",
  "print-worker",
  "public-render",
  "nitro",
];
const stylesheetPackages = ["tailwindcss"];

const overridesOf = (repo) => loadOverrides(join(repo, "third_party/licences"));

export function generateGo({ repo, image, list, goroot, out, version }) {
  const packages = list.flatMap((path) => parseGoList(readText(path)));
  writeBundle(out, [
    firstParty(repo, version),
    ...goComponents(packages, overridesOf(repo)),
    goToolchain(goroot),
    ...vendoredComponents(repo, image),
  ]);
}

function clientRoots(app) {
  const roots = moduleRoots(
    readReports(join(app, ".nuxt/licence-report"), clientReports),
    app,
  );
  for (const name of stylesheetPackages) {
    const root = packageRootNamed(name, app);
    if (root === undefined) throw new Error(`${name} is not installed`);
    roots.add(root);
  }
  return roots;
}

export function writeWebNotice({ repo, app, out }) {
  const overrides = overridesOf(repo);
  const components = [
    ...npmComponents(clientRoots(app), overrides),
    ...vendoredComponents(repo, "web").filter(
      (component) => component.ecosystem === "vendored",
    ),
  ];
  const target = join(out, "licenses/THIRD_PARTY_NOTICES.txt");
  mkdirSync(dirname(target), { recursive: true });
  writeFileSync(target, publicNotice(components));
}

export function generateWebImage({ repo, app, out, version }) {
  const overrides = overridesOf(repo);
  const client = clientRoots(app);
  const server = moduleRoots(
    readReports(join(app, ".nuxt/licence-report"), serverReports),
    app,
  );
  const traced = tracedRoots(
    join(app, ".output/server/node_modules"),
    join(repo, "node_modules/.pnpm"),
  );
  writeBundle(out, [
    firstParty(repo, version),
    ...npmComponents(new Set([...client, ...server, ...traced]), overrides),
    ...vendoredComponents(repo, "web"),
    ...fontComponents(repo),
  ]);
  const names = npmComponents(client, overrides).map(
    ({ name, version: v }) => `${name}@${v}`,
  );
  writeFileSync(
    join(out, "client-packages.json"),
    `${JSON.stringify(names, null, 2)}\n`,
  );
}

export function dockerfileStageImage(dockerfile, stage) {
  const stages = new Map();
  for (const [, image, name] of dockerfile.matchAll(
    /^FROM (\S+)(?: AS (\S+))?$/gmu,
  )) {
    if (name !== undefined) stages.set(name, image);
  }
  const image = stages.get(stage);
  if (image === undefined)
    throw new Error(`the Dockerfile has no stage ${stage}`);
  return stages.get(image) ?? image;
}

const architecture = () => {
  if (process.arch === "x64") return "amd64";
  if (process.arch === "arm64") return "arm64";
  throw new Error(`unsupported architecture ${process.arch}`);
};

export function account({
  repo,
  image,
  rootfs,
  baseRootfs,
  dockerfile,
  apkPolicy,
  out,
  version,
  arch = architecture(),
}) {
  const licences = join(repo, "third_party/licences");
  const config = readJson(join(licences, `components/${image}.json`));
  let baseRef;
  let inventory;
  if (dockerfile !== undefined) {
    const ref = dockerfileStageImage(readText(dockerfile), "runtime");
    if (ref !== "scratch") {
      baseRef = ref;
      const digest = ref.split("@sha256:")[1];
      if (digest === undefined)
        throw new Error(`base image ${ref} is not pinned by digest`);
      inventory = readJson(join(licences, `base/${digest.slice(0, 12)}.json`));
      if (baseRootfs === undefined)
        throw new Error("the base image filesystem is required");
    }
  }
  accountImage({
    repo,
    rootfs,
    baseRootfs,
    baseRef,
    inventory,
    config,
    arch,
    out,
    version,
    repositories:
      apkPolicy === undefined
        ? new Map()
        : apkRepositories(readText(apkPolicy)),
  });
}

const commands = {
  go: generateGo,
  "web-notice": writeWebNotice,
  "web-image": generateWebImage,
  account,
};

function main(argv) {
  const [command, ...rest] = argv;
  if (!Object.hasOwn(commands, command ?? "")) {
    throw new Error(
      `usage: generate.mjs ${Object.keys(commands).join("|")} --out <dir> [options]`,
    );
  }
  const { values } = parseArgs({
    args: rest,
    options: {
      repo: { type: "string" },
      image: { type: "string" },
      list: { type: "string", multiple: true },
      goroot: { type: "string" },
      app: { type: "string" },
      out: { type: "string" },
      rootfs: { type: "string" },
      "base-rootfs": { type: "string" },
      dockerfile: { type: "string" },
      "apk-policy": { type: "string" },
      version: { type: "string" },
    },
  });
  if (values.out === undefined) throw new Error("--out is required");
  commands[command]({
    ...values,
    repo: resolve(
      values.repo ?? join(dirname(fileURLToPath(import.meta.url)), "../.."),
    ),
    app: values.app === undefined ? undefined : resolve(values.app),
    version: values.version || "unreleased",
    baseRootfs: values["base-rootfs"],
    apkPolicy: values["apk-policy"],
  });
}

if (
  process.argv[1] &&
  resolve(process.argv[1]) === fileURLToPath(import.meta.url)
) {
  try {
    main(process.argv.slice(2));
  } catch (error) {
    process.stderr.write(`generate-licences:\n${error.message}\n`);
    process.exitCode = 1;
  }
}
