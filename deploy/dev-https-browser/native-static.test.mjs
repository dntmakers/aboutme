import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { dirname, join } from 'node:path';
import test from 'node:test';
import { fileURLToPath } from 'node:url';
import { grepInvert, NATIVE_MODES, nativeMode } from './native-catalogue.mjs';
import { checkRuntime, revisionDirectory } from './native-browsers.mjs';
import { nativeEvidence } from './native-evidence.mjs';

const here = dirname(fileURLToPath(import.meta.url));
const read = (name) => readFileSync(join(here, name), 'utf8');
const sources = read('spec-sources.txt').split('\n').filter((name) => name !== '');

function titleExpressions(source) {
  return [...source.matchAll(/^ *test\(\s*([\s\S]*?),\s*async /gm)].map((match) => match[1]);
}

function constantText(source, name) {
  const match = new RegExp(`^const ${name} =\\s*(['"])(.*?)\\1;`, 'm').exec(source);
  assert.ok(match, `missing constant ${name}`);
  return match[2];
}

function titles(spec) {
  const source = read(`${spec}.spec.ts`);
  return titleExpressions(source).flatMap((expression) => {
    if (/^['"]/.test(expression)) {
      return [[...expression.matchAll(/(['"])((?:(?!\1).)*)\1/g)].map((part) => part[2]).join('')];
    }
    if (expression.startsWith('`')) {
      const template = expression.slice(1, -1);
      if (template.includes('${viewport.name}')) {
        return ['phone', 'desktop'].map((name) => template.replace('${viewport.name}', name));
      }
      return ['chromium', 'webkit'].map((engine) => template.replace('${engine}', engine));
    }
    if (expression.startsWith('shard === null')) return [constantText(source, 'ENABLED_TITLE')];
    return [constantText(source, expression)];
  });
}

test('the catalogue names every test of every spec a native mode runs', () => {
  for (const [name, mode] of Object.entries(NATIVE_MODES)) {
    const listed = [...mode.tests, ...mode.skips].map(({ title }) => title);
    assert.deepEqual([...listed, ...mode.inactive].sort(), titles(mode.spec).sort(), name);
  }
});

test('every local container mode has a native entry and unique IDs', () => {
  const declared = /const browserModes = \[([\s\S]*?)\] as const;/.exec(read('playwright.config.ts'));
  const modes = [...declared[1].matchAll(/'([^']+)'/g)].map((match) => match[1]);
  assert.deepEqual(Object.keys(NATIVE_MODES).sort(), modes.sort());
  const ids = Object.values(NATIVE_MODES).flatMap((mode) => [...mode.tests, ...mode.skips])
    .map(({ id }) => id);
  assert.equal(new Set(ids).size, ids.length);
});

test('only the recorded journeys skip', () => {
  const skipped = Object.values(NATIVE_MODES).flatMap((mode) => mode.skips)
    .map(({ id, reason }) => `${id} ${reason}`);
  assert.deepEqual(skipped.sort(), [
    'exports.gates linux-server-rendering',
    'linkedin-import.limits-webkit native-webkit-ca',
    'privacy.journey linux-server-rendering',
    'public.hydration linux-server-rendering',
    'public.view-gate linux-server-rendering',
    'publish.entry-points linux-server-rendering',
  ]);
  assert.match(grepInvert(NATIVE_MODES['linkedin-import'].skips), /\\\(webkit\\\)\$$/);
});

const meta = {
  source: 'a'.repeat(64), manifest: 'b'.repeat(64), dependencies: 'c'.repeat(64),
  chromium: '1248', webkit: '2370',
};
const report = (...entries) => ({
  errors: [],
  suites: [{
    specs: [],
    suites: [{
      specs: entries.map(([title, status]) => ({ title, tests: [{ status }] })),
    }],
  }],
});

test('evidence records passes and fixed skips only', () => {
  const [passed] = NATIVE_MODES.auth.tests;
  const auth = nativeEvidence({ mode: 'auth', meta, report: report([passed.title, 'expected']) });
  assert.equal(auth.coverage, 'partial');
  assert.deepEqual(auth.results, { 'auth.google': 'passed' });
  const exports_ = nativeEvidence({ mode: 'exports', meta, report: null });
  assert.deepEqual(exports_.results, { 'exports.gates': 'skipped' });
  assert.deepEqual(exports_.skips, { 'exports.gates': 'linux-server-rendering' });
  assert.equal(exports_.trust, 'not-used');
});

test('evidence refuses missing, extra, repeated, skipped and failed results', () => {
  const { title } = NATIVE_MODES.auth.tests[0];
  const reports = [
    report(),
    report([title, 'skipped']),
    report([title, 'flaky']),
    report([title, 'unexpected']),
    report([title, 'expected'], [title, 'expected']),
    report([title, 'expected'], ['another test', 'expected']),
    { ...report([title, 'expected']), errors: [{ message: 'x' }] },
  ];
  for (const bad of reports) {
    assert.throws(() => nativeEvidence({ mode: 'auth', meta, report: bad }));
  }
  assert.throws(() => nativeEvidence({
    mode: 'auth', meta: { ...meta, source: 'short' }, report: report([title, 'expected']),
  }));
  assert.throws(() => nativeEvidence({ mode: 'totp-prod-cleanup', meta, report: report() }));
});

test('each selected TOTP shard must pass', () => {
  const selected = nativeMode('totp', 'primary,skew').tests;
  assert.equal(selected.length, 2);
  const run = (tests) => nativeEvidence({
    mode: 'totp', meta, totpShards: 'primary,skew',
    report: report(...tests.map(({ title }) => [title, 'expected'])),
  });
  assert.deepEqual(run(selected).shards, ['primary', 'skew']);
  assert.throws(() => run(selected.slice(1)));
});

test('the installation check refuses drift and foreign browsers', () => {
  const pins = 'nodejs 24.0.0\n';
  const good = { arch: 'arm64', platform: 'darwin', version: 'v24.0.0' };
  checkRuntime(good, pins);
  assert.throws(() => checkRuntime({ ...good, version: 'v24.0.1' }, pins), /pinned/);
  assert.throws(() => checkRuntime({ ...good, arch: 'x64' }, pins), /arm64/);
  assert.throws(() => checkRuntime({ ...good, platform: 'linux' }, pins), /macOS/);
  assert.throws(() => revisionDirectory('/private/b', '/Applications/Chrome', 'chromium', ['1248']),
    /pinned private build/);
  assert.throws(() => revisionDirectory('/private/b', '/private/b/chromium-1/x', 'chromium', ['1248']),
    /pinned private build/);
});

test('specs take run directories from one adapter', () => {
  const linuxOnly = new Set([
    'host-operations-channel.ts', 'production.config.ts', 'proof-paths.ts', 'totp-production.spec.ts',
  ]);
  for (const name of sources.filter((source) => !linuxOnly.has(source))) {
    assert.doesNotMatch(read(name), /['"`]\/(evidence|uat-input|mcp-browser|mcp-credentials|tmp)\b/, name);
  }
  for (const [name, mode] of Object.entries(NATIVE_MODES)) {
    assert.match(read(`${mode.spec}.spec.ts`), /import \{[^}]*\btest \} from ['"]\.\/proof-runtime['"];/, name);
  }
  for (const [variable, fallback] of [
    ['INPUT', '/uat-input'], ['EVIDENCE', '/evidence'], ['TEMP', '/tmp'],
  ]) {
    assert.match(read('proof-paths.ts'),
      new RegExp(`'ABOUTME_PROOF_${variable}_DIR', '${fallback}'`));
  }
});

test('the SDK spec checks the handoff paths the workflow runner sends', () => {
  const runner = read('../../apps/server/cmd/mcp-workflow/browser.go');
  const sent = (field) => new RegExp(`${field}:\\s+"([^"]+)"`).exec(runner)?.[1];
  const spec = read('mcp-sdk.spec.ts');
  const exported = (name) => new RegExp(`^export const ${name} = '([^']+)';`, 'm')
    .exec(read('proof-paths.ts'))?.[1];
  assert.equal(exported('REQUEST_CREDENTIAL_FILE'), sent('CredentialFile'));
  assert.equal(exported('REQUEST_RESULT_FILE'), sent('ResultFile'));
  assert.match(spec, /request\.credential_file !== REQUEST_CREDENTIAL_FILE/);
  assert.match(spec, /request\.result_file !== REQUEST_RESULT_FILE/);
});
