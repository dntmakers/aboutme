import assert from "node:assert/strict";
import {
  mkdirSync,
  mkdtempSync,
  rmSync,
  symlinkSync,
  writeFileSync,
} from "node:fs";
import { tmpdir } from "node:os";
import { dirname, join, resolve } from "node:path";
import test, { after } from "node:test";
import { fileURLToPath } from "node:url";

import { account, dockerfileStageImage } from "./generate.mjs";
import { issueBody, checkAll, probe } from "./check-sources.mjs";
import { publicNotice, writeBundle } from "./lib/bundle.mjs";
import { readJson, readText } from "./lib/files.mjs";
import {
  apkRepositories,
  debianExpression,
  readPackages,
} from "./lib/packages.mjs";
import { globPattern, treeHash } from "./lib/rootfs.mjs";
import { imageFailures } from "./verify-image.mjs";

const repo = resolve(dirname(fileURLToPath(import.meta.url)), "../..");
const root = mkdtempSync(join(tmpdir(), "licences-image-"));
after(() => rmSync(root, { recursive: true, force: true }));

const put = (path, text = "x") => {
  mkdirSync(dirname(join(root, path)), { recursive: true });
  writeFileSync(join(root, path), text);
  return join(root, path);
};

const ref = `docker.io/library/alpine:3@sha256:${"a".repeat(64)}`;
const installed =
  "C:Q1\nP:musl\nV:1-r0\nL:MIT\no:musl\nc:abc123\nF:lib\nR:ld-musl.so\n";

function image(
  name,
  {
    extra,
    componentHash,
    inventoryVersion = "1-r0",
    notices = ["texts/n"],
  } = {},
) {
  const at = `${name}/rootfs`;
  put(`${at}/lib/apk/db/installed`, installed);
  put(`${at}/lib/ld-musl.so`);
  put(`${at}/opt/tool/bin`, "tool");
  put(`${at}/app/main`);
  symlinkSync("/lib/ld-musl.so", join(root, at, "app/link"));
  if (extra !== undefined) put(`${at}/${extra}`);
  put(`${name}/base/lib/apk/db/installed`, installed);
  const fake = `${name}/repo`;
  put(`${fake}/third_party/licences/base/texts/n`, "notice");
  put(`${fake}/third_party/licences/texts/tool`, "tool licence");
  put(
    `${fake}/third_party/licences/base/${"a".repeat(12)}.json`,
    JSON.stringify({
      image: ref,
      packages: { musl: inventoryVersion },
      notices: { musl: notices },
    }),
  );
  put(
    `${fake}/third_party/licences/components/web.json`,
    JSON.stringify({
      buildOutput: ["/app"],
      components: [
        {
          name: "tool",
          version: "1",
          spdx: "MIT",
          paths: ["/opt/tool"],
          sha256: {
            amd64: componentHash ?? treeHash(join(root, at), ["/opt/tool"]),
          },
          repoFiles: ["third_party/licences/texts/tool"],
          source: "https://example.com/tool",
        },
      ],
      generated: ["/lib/apk/db/**"],
    }),
  );
  return {
    repo: join(root, fake),
    image: "web",
    rootfs: join(root, at),
    baseRootfs: join(root, name, "base"),
    dockerfile: put(`${name}/Dockerfile`, `FROM ${ref} AS runtime\n`),
    apkPolicy: put(
      `${name}/policy`,
      "musl policy:\n  1-r0:\n    https://dl-cdn.alpinelinux.org/alpine/v3/main\n",
    ),
    out: join(root, name, "out"),
    version: "v0.0.0",
    arch: "amd64",
  };
}

test("accounting lists the base, component and source of an image", () => {
  const options = image("good");
  account(options);
  const list = readText(join(options.out, "BASE-IMAGES.txt"));
  assert.match(list, /^base-image\t/m);
  assert.match(
    list,
    /^package\tmusl\t1-r0\tMIT\thttps:\/\/gitlab\.alpinelinux\.org\/alpine\/aports\/-\/tree\/abc123\/main\/musl$/m,
  );
  assert.match(
    list,
    /^component\ttool\t1\tMIT\thttps:\/\/example\.com\/tool$/m,
  );
  assert.match(
    readText(join(options.out, "SOURCE-OFFER.txt")),
    /three years[\s\S]*danny@aboutme\.vn/,
  );
  assert.match(
    readText(join(options.out, "INDEX.txt")),
    /^base-layer\tmusl\t1-r0\t/m,
  );
});

test("an unaccounted file fails the build", () => {
  assert.throws(
    () => account(image("loose", { extra: "opt/stray" })),
    /unaccounted file: \/opt\/stray/,
  );
});

test("changed component content fails until its entry changes", () => {
  assert.throws(
    () => account(image("changed", { componentHash: "0".repeat(64) })),
    /component tool 1: content sha256 is/,
  );
});

test("a base package list that left its inventory fails", () => {
  assert.throws(
    () => account(image("drift", { inventoryVersion: "2-r0" })),
    /base package musl: inventory has 2-r0, image has 1-r0/,
  );
});

test("a package without any notice fails", () => {
  const options = image("unnoticed", { notices: null });
  assert.throws(() => account(options), /musl 1-r0: no licence file/);
});

test("a generated pattern keeps to one path segment unless it says otherwise", () => {
  assert.ok(globPattern("/var/cache/**").test("/var/cache/a/b"));
  assert.ok(!globPattern("/etc/pam.d/common-*").test("/etc/pam.d/common-x/y"));
});

test("package databases and repositories are read", () => {
  put(
    "dpkg/var/lib/dpkg/status",
    "Package: libc6\nStatus: install ok installed\nSource: glibc (2.0)\nVersion: 2.0-1\n",
  );
  put("dpkg/var/lib/dpkg/info/libc6:amd64.list", "/usr/lib/libc.so\n");
  put(
    "dpkg/usr/share/doc/libc6/copyright",
    "Format: https://www.debian.org/doc/packaging-manuals/copyright-format/1.0/\n\nLicense: LGPL-2.1+\n",
  );
  const [pkg] = readPackages(join(root, "dpkg"));
  assert.deepEqual(
    [pkg.source, pkg.sourceVersion, pkg.spdx],
    ["glibc", "2.0", "LGPL-2.1-or-later"],
  );
  assert.equal(debianExpression("Free to use."), "NOASSERTION");
  assert.equal(
    apkRepositories("zlib policy:\n  1:\n    https://x/v3/community\n").get(
      "zlib",
    ),
    "community",
  );
});

test("each runtime base image has a committed inventory", () => {
  for (const file of [
    "deploy/server.Dockerfile",
    "deploy/web.Dockerfile",
    "deploy/caddy/production/Dockerfile",
  ]) {
    const base = dockerfileStageImage(readText(join(repo, file)), "runtime");
    const inventory = readJson(
      join(
        repo,
        `third_party/licences/base/${base.split("@sha256:")[1].slice(0, 12)}.json`,
      ),
    );
    assert.equal(inventory.image, base, file);
  }
});

test("the image check needs every indexed path and client package", () => {
  const at = join(root, "verify");
  const licences = join(at, "licenses");
  const license = put("verify-src/LICENSE", "text");
  writeBundle(licences, [
    {
      kind: "first-party",
      ecosystem: "first-party",
      name: "aboutme",
      version: "1",
      spdx: "AGPL-3.0-only",
      files: [{ source: license, rel: "LICENSE" }],
    },
  ]);
  assert.deepEqual(imageFailures(at, "server"), [
    "/licenses/BASE-IMAGES.txt is missing",
    "/licenses/SOURCE-OFFER.txt is missing",
  ]);
  put("verify/licenses/BASE-IMAGES.txt");
  put("verify/licenses/SOURCE-OFFER.txt");
  assert.deepEqual(imageFailures(at, "server"), []);
  put("verify/licenses/client-packages.json", '["vue@3.0.0","@x/y@1.0.0"]');
  put(
    "verify/app/.output/public/licenses/THIRD_PARTY_NOTICES.txt",
    publicNotice([
      {
        name: "vue",
        version: "3.0.0",
        spdx: "MIT",
        files: [{ text: "mit", rel: "LICENSE" }],
      },
    ]),
  );
  assert.deepEqual(imageFailures(at, "web"), [
    "@x/y@1.0.0 is not in the public notice",
  ]);
  rmSync(join(licences, "components"), { recursive: true });
  assert.match(
    imageFailures(at, "server")[0],
    /aboutme: \/licenses\/components\/.* is missing/,
  );
});

test("the weekly check reports gone URLs and leaves outages undecided", async () => {
  const answer = (status) => async () => ({ ok: status === 200, status });
  const pause = async () => {};
  assert.equal((await probe("u", answer(200), pause)).state, "present");
  assert.equal((await probe("u", answer(404), pause)).state, "missing");
  assert.equal((await probe("u", answer(503), pause)).state, "unknown");
  const result = await checkAll(
    [{ tag: "v1", text: "package\ta\t1\tMIT\thttps://gone\nbase-image\tx\n" }],
    async (url) => ({ url, state: "missing" }),
  );
  assert.match(issueBody(result.missing), /- https:\/\/gone \(v1\)/);
});
