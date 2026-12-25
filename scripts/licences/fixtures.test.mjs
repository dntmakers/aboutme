import assert from "node:assert/strict";
import { mkdirSync, mkdtempSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { dirname, join } from "node:path";
import test, { after } from "node:test";

import { goComponents, parseGoList } from "./lib/go.mjs";
import { npmComponents } from "./lib/npm.mjs";
import { loadOverrides } from "./lib/overrides.mjs";
import { resolveExpression } from "./lib/policy.mjs";

const root = mkdtempSync(join(tmpdir(), "licences-"));
after(() => rmSync(root, { recursive: true, force: true }));

const put = (path, text) => {
  mkdirSync(dirname(join(root, path)), { recursive: true });
  writeFileSync(join(root, path), text);
  return join(root, path);
};

const mit = `MIT License\nCopyright (c) 2026 Someone\nPermission is hereby granted, free of charge, to any person obtaining a copy of this software. The above copyright notice and this permission notice shall be included.\n`;
const apache = "Apache License\nVersion 2.0, January 2004\n";
const mpl = "Mozilla Public License, version 2.0\n";

put("policy/overrides.json", JSON.stringify({ overrides: [] }));
const none = loadOverrides(join(root, "policy"));

const npmPackage = (name, manifest, files = { LICENSE: mit }) => {
  const dir = `npm/${name}`;
  put(
    `${dir}/package.json`,
    JSON.stringify({ name, version: "1.0.0", ...manifest }),
  );
  for (const [file, text] of Object.entries(files)) put(`${dir}/${file}`, text);
  return join(root, dir);
};

test("a component without a licence file fails and is named", () => {
  const bare = npmPackage("bare", { license: "MIT" }, {});
  assert.throws(
    () => npmComponents(new Set([bare]), none),
    /bare@1\.0\.0: no licence file/,
  );
});

test("a licence outside the list fails", () => {
  const gpl = npmPackage("copyleft", { license: "GPL-3.0-only" });
  assert.throws(
    () => npmComponents(new Set([gpl]), none),
    /copyleft@1\.0\.0: licence "GPL-3\.0-only" is not on the allowed list/,
  );
});

test("every failing component is reported together", () => {
  const a = npmPackage("first-bad", { license: "MPL-2.0" });
  const b = npmPackage("second-bad", { license: "SSPL-1.0" });
  assert.throws(
    () => npmComponents(new Set([a, b]), none),
    /first-bad[\s\S]*second-bad/,
  );
});

test("an OR expression records the allowed choice", () => {
  const dompurify = npmPackage("dual", { license: "(MPL-2.0 OR Apache-2.0)" });
  assert.equal(npmComponents(new Set([dompurify]), none)[0].spdx, "Apache-2.0");
});

test("MPL-2.0 alone is refused", () => {
  assert.throws(
    () => resolveExpression("x@1", "MPL-2.0"),
    /not on the allowed list/,
  );
  assert.throws(
    () => resolveExpression("x@1", "MIT AND MPL-2.0"),
    /not on the allowed list/,
  );
});

test("a NOTICE file travels with the component", () => {
  const noticed = npmPackage(
    "noticed",
    { license: "Apache-2.0" },
    { LICENSE: apache, NOTICE: "notice\n", "sub/COPYING": mit },
  );
  const [component] = npmComponents(new Set([noticed]), none);
  assert.deepEqual(component.files.map((file) => file.rel).sort(), [
    "LICENSE",
    "NOTICE",
    "sub/COPYING",
  ]);
});

const goPackage = (module, dir) => ({
  ImportPath: `${module.Path}/x`,
  Dir: dir,
  Module: module,
});

test("a replace directive resolves to the replacement source", () => {
  put("mod/replacement/LICENSE", mit);
  put("mod/replacement/p/p.go", "");
  const module = {
    Path: "example.com/original",
    Version: "v1.0.0",
    Dir: join(root, "mod/replacement"),
    Replace: {
      Path: "example.com/fork",
      Version: "v1.0.1",
      Dir: join(root, "mod/replacement"),
    },
  };
  const [component] = goComponents(
    [goPackage(module, join(root, "mod/replacement/p"))],
    none,
  );
  assert.equal(component.name, "example.com/original");
  assert.equal(component.version, "v1.0.1");
  assert.equal(component.spdx, "MIT");
});

test("a licence file in a package subdirectory is collected", () => {
  put("mod/vendoring/LICENSE", apache);
  put("mod/vendoring/internal/copied/LICENSE", mit);
  put("mod/vendoring/internal/copied/deep/code.go", "");
  const module = {
    Path: "example.com/vendoring",
    Version: "v1.0.0",
    Dir: join(root, "mod/vendoring"),
  };
  const [component] = goComponents(
    [goPackage(module, join(root, "mod/vendoring/internal/copied/deep"))],
    none,
  );
  assert.equal(component.spdx, "Apache-2.0 AND MIT");
  assert.deepEqual(component.files.map((file) => file.rel).sort(), [
    "LICENSE",
    "internal/copied/LICENSE",
  ]);
});

test("an override applies to its version only", () => {
  put("mod/nolicence/code.go", "");
  put("override/go/nolicence-LICENSE", mit);
  put(
    "override/overrides.json",
    JSON.stringify({
      overrides: [
        {
          ecosystem: "go",
          name: "example.com/nolicence",
          version: "v1.0.0",
          spdx: "MIT",
          url: "https://example.com/LICENSE",
          file: "go/nolicence-LICENSE",
        },
      ],
    }),
  );
  const overrides = loadOverrides(join(root, "override"));
  const at = (version) =>
    goPackage(
      {
        Path: "example.com/nolicence",
        Version: version,
        Dir: join(root, "mod/nolicence"),
      },
      join(root, "mod/nolicence"),
    );
  assert.equal(goComponents([at("v1.0.0")], overrides)[0].spdx, "MIT");
  assert.throws(
    () => goComponents([at("v1.1.0")], overrides),
    /override was checked for v1\.0\.0/,
  );
});

test("go list output is read as a stream of objects", () => {
  assert.deepEqual(parseGoList('{"a":"}{"}\n{"b":{"c":1}}\n'), [
    { a: "}{" },
    { b: { c: 1 } },
  ]);
});
