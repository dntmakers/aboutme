import { existsSync, mkdirSync, readdirSync, readFileSync, rmSync, writeFileSync } from 'node:fs';
import { join, resolve } from 'node:path';
import { fileURLToPath } from 'node:url';
import { parse } from 'yaml';
import { generate, header } from './generate.mjs';

const root = fileURLToPath(new URL('../../../../', import.meta.url));
const read = (path) => readFileSync(join(root, path), 'utf8');
const json = (path) => JSON.parse(read(path));

export const loadInputs = () => ({
  contract: parse(read('docs/api/openapi.yaml'), { maxAliasCount: -1 }),
  unauthenticated: json('apps/mobile/scripts/openapi-dart/operations.json'),
  schema: json('packages/schema/resume.schema.json'),
  allowlist: json('packages/schema/validation/sanitizer-allowlist.v1.json'),
  version: json('packages/schema/released-versions.json').currentVersion,
  sample: json('packages/schema/fixtures/minimal.json'),
});

export const write = (directory, files) => {
  mkdirSync(directory, { recursive: true });
  for (const name of readdirSync(directory)) {
    const path = join(directory, name);
    if (name.endsWith('.dart') && !files.has(name) && existsSync(path) && readFileSync(path, 'utf8').startsWith(header)) rmSync(path);
  }
  for (const [name, content] of files) writeFileSync(join(directory, name), content);
};

if (process.argv[1] && resolve(process.argv[1]) === fileURLToPath(import.meta.url)) {
  const [directory, ...rest] = process.argv.slice(2);
  if (!directory || rest.length) {
    process.stderr.write('usage: main.mjs <output-directory>\n');
    process.exit(2);
  }
  try {
    write(resolve(directory), generate(loadInputs()));
  } catch (error) {
    process.stderr.write(`openapi-dart: ${error.message}\n`);
    process.exit(1);
  }
}
