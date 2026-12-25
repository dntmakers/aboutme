import { createHash } from 'node:crypto';
import { readFileSync, realpathSync, writeFileSync } from 'node:fs';
import { fileURLToPath } from 'node:url';
import { nativeMode } from './native-catalogue.mjs';

const MAX_BYTES = 4096;
const SHA256 = /^[0-9a-f]{64}$/;
const REVISION = /^[0-9]{3,6}$/;

function reportedTests(report) {
  if (!Array.isArray(report?.errors) || report.errors.length !== 0) {
    throw new Error('the run reported an error outside its tests');
  }
  const found = [];
  const walk = (suite) => {
    for (const spec of suite.specs ?? []) {
      for (const test of spec.tests) found.push({ status: test.status, title: spec.title });
    }
    for (const child of suite.suites ?? []) walk(child);
  };
  for (const suite of report.suites ?? []) walk(suite);
  return found;
}

export function nativeEvidence({ mode, report, totpShards = '', passkeyShards = '', meta }) {
  const selected = nativeMode(mode, totpShards);
  const results = {};
  const skips = {};
  const found = selected.tests.length === 0 ? [] : reportedTests(report);
  const known = new Set(selected.tests.map(({ title }) => title));
  for (const { status, title } of found) {
    if (known.has(title)) continue;
    if (selected.inactive.includes(title) && status === 'skipped') continue;
    throw new Error('the run reported an unexpected test or skip');
  }
  for (const { id, title } of selected.tests) {
    const matches = found.filter((test) => test.title === title);
    if (matches.length !== 1 || matches[0].status !== 'expected') {
      throw new Error(`${id} did not pass exactly once`);
    }
    results[id] = 'passed';
  }
  for (const { id, reason } of selected.skips) {
    results[id] = 'skipped';
    skips[id] = reason;
  }
  for (const key of ['source', 'manifest', 'dependencies']) {
    if (!SHA256.test(meta[key] ?? '')) throw new Error(`invalid ${key} hash`);
  }
  for (const key of ['chromium', 'webkit']) {
    if (!REVISION.test(meta[key] ?? '')) throw new Error(`invalid ${key} revision`);
  }
  const shards = mode === 'totp' ? totpShards : mode === 'second-factor' ? passkeyShards : '';
  if (!/^[a-z,-]*$/.test(shards)) throw new Error('invalid shard list');
  return {
    schemaVersion: 1,
    mode: 'native-macos',
    coverage: 'partial',
    proof: mode,
    shards: shards === '' ? [] : shards.split(','),
    results,
    skips,
    trust: selected.tests.length === 0 ? 'not-used' : 'chromium-profile-roots',
    isolation: 'owner-account',
    os: 'darwin',
    arch: 'arm64',
    browsers: { chromium: meta.chromium, webkit: meta.webkit },
    hashes: {
      source: meta.source,
      manifest: meta.manifest,
      dependencies: meta.dependencies,
    },
  };
}

export function fileSha256(path) {
  return createHash('sha256').update(readFileSync(path)).digest('hex');
}

if (process.argv[1] !== undefined
  && realpathSync(process.argv[1]) === fileURLToPath(import.meta.url)) {
  const [mode, reportPath, outputPath] = process.argv.slice(2);
  const env = process.env;
  const evidence = nativeEvidence({
    mode,
    report: reportPath === '-' ? null : JSON.parse(readFileSync(reportPath, 'utf8')),
    totpShards: env.ABOUTME_TOTP_SHARD ?? '',
    passkeyShards: env.ABOUTME_PASSKEY_SHARD ?? '',
    meta: {
      source: env.PROOF_SOURCE_SHA256,
      manifest: env.PROOF_MANIFEST_SHA256,
      dependencies: env.PROOF_DEPENDENCIES_SHA256,
      chromium: env.PROOF_CHROMIUM_REVISION,
      webkit: env.PROOF_WEBKIT_REVISION,
    },
  });
  const serialized = `${JSON.stringify(evidence)}\n`;
  if (Buffer.byteLength(serialized) > MAX_BYTES) throw new Error('native evidence exceeds its bound');
  writeFileSync(outputPath, serialized, { flag: 'wx', mode: 0o600 });
}
