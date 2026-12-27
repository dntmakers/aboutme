import { existsSync, readdirSync } from "node:fs";
import { join } from "node:path";

import { readJson, readText } from "./files.mjs";
import { resolveExpression } from "./policy.mjs";

export function markdownSection(text, heading) {
  const lines = text.split("\n");
  const start = lines.indexOf(`## ${heading}`);
  if (start === -1)
    throw new Error(`THIRD_PARTY_NOTICES.md has no "${heading}" section`);
  const rest = lines.slice(start + 1);
  const end = rest.findIndex((line) => line.startsWith("## "));
  return [lines[start], ...(end === -1 ? rest : rest.slice(0, end))]
    .join("\n")
    .trimEnd();
}

export function vendoredComponents(repo, image) {
  const licencesDir = join(repo, "third_party/licences");
  const { assets } = readJson(join(licencesDir, "vendored.json"));
  const notices = readText(join(repo, "THIRD_PARTY_NOTICES.md"));
  return assets
    .filter((asset) => asset.images.includes(image))
    .map((asset) => {
      const section = markdownSection(notices, asset.section);
      if (!section.includes(asset.version)) {
        throw new Error(
          `${asset.name}: vendored.json says ${asset.version}, the notice does not`,
        );
      }
      const files = (asset.files ?? []).map((path) => {
        if (!existsSync(join(repo, path)))
          throw new Error(`${asset.name}: ${path} is missing`);
        return { source: join(repo, path), rel: path.split("/").pop() };
      });
      return {
        kind: "vendored-asset",
        ecosystem: "vendored",
        name: asset.name,
        version: asset.version,
        spdx: resolveExpression(asset.name, asset.spdx),
        files: [{ text: `${section}\n`, rel: "NOTICE.md" }, ...files],
      };
    });
}

export function fontComponents(repo) {
  const root = join(repo, "apps/web/public");
  const text = readText(join(root, "font-licenses/THIRD_PARTY_NOTICES.txt"));
  const blocks = text
    .split(/\n\n+/u)
    .filter((block) => block.includes("SPDX license identifier:"));
  if (blocks.length === 0) throw new Error("font notices list no family");
  return blocks.map((block) => {
    const id = block.split(" ")[0];
    const spdx = /SPDX license identifier: (\S+)/u.exec(block)[1];
    const directory = join(root, "font-licenses", id);
    return {
      kind: "vendored-asset",
      ecosystem: "font",
      name: id,
      version: "vendored",
      spdx: resolveExpression(id, spdx),
      files: [
        { text: `${block}\n`, rel: "NOTICE.txt" },
        ...readdirSync(directory)
          .sort()
          .map((name) => ({ source: join(directory, name), rel: name })),
      ],
    };
  });
}
