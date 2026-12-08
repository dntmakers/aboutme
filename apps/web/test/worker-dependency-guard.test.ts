// @vitest-environment node

import { describe, expect, it } from 'vitest';

import {
  extractNodeModulesPackage,
  WORKER_ALLOWED_PACKAGES,
  workerDependencyGuardPlugin,
} from '../server/utils/workerDependencyGuard';

describe('workerDependencyGuard', () => {
  it('extracts packages across direct, scoped, and pnpm store paths', () => {
    expect(
      extractNodeModulesPackage('/repo/apps/web/app/components/App.vue'),
    ).toBeUndefined();
    expect(extractNodeModulesPackage('node:worker_threads')).toBeUndefined();
    expect(
      extractNodeModulesPackage('\0vite/preload-helper.js'),
    ).toBeUndefined();
    expect(
      extractNodeModulesPackage(
        '/repo/apps/web/node_modules/vue/dist/vue.runtime.esm-bundler.js',
      ),
    ).toBe('vue');
    expect(
      extractNodeModulesPackage(
        '/repo/apps/web/node_modules/@vue/runtime-core/dist/index.js',
      ),
    ).toBe('@vue/runtime-core');
    expect(
      extractNodeModulesPackage(
        '/repo/node_modules/.pnpm/ajv@8.20.0/node_modules/ajv/'
        + 'dist/runtime/ucs2length.js',
      ),
    ).toBe('ajv');
    expect(
      extractNodeModulesPackage(
        '/repo/node_modules/.pnpm/@lucide+vue@1.88.0_vue@3.5.47/'
        + 'node_modules/@lucide/vue/dist/esm/Icon.mjs',
      ),
    ).toBe('@lucide/vue');
    expect(
      extractNodeModulesPackage(
        '\0/repo/node_modules/.pnpm/tar@7.0.0/node_modules/tar/index.js'
        + '?commonjs-exports',
      ),
    ).toBe('tar');
    expect(
      extractNodeModulesPackage(
        'C:\\repo\\node_modules\\.pnpm\\@scope+pkg@1.0.0\\'
        + 'node_modules\\@scope\\pkg\\index.js',
      ),
    ).toBe('@scope/pkg');
  });

  it('passes when every bundled node_modules package is allowed', () => {
    const plugin = workerDependencyGuardPlugin(
      'public-render worker',
      WORKER_ALLOWED_PACKAGES,
    );
    const ids = [
      '/repo/apps/web/server/workers/public-render/worker-entry.ts',
      '/repo/node_modules/.pnpm/vue@3.5.47/node_modules/vue/dist/'
      + 'vue.runtime.esm-bundler.js',
      '/repo/node_modules/.pnpm/@vue+shared@3.5.47/node_modules/@vue/shared/'
      + 'dist/shared.esm-bundler.js',
      '/repo/node_modules/.pnpm/ajv@8.20.0/node_modules/ajv/dist/runtime/'
      + 'ucs2length.js',
    ];
    plugin.buildStart();
    for (const id of ids) {
      plugin.moduleParsed({ id, importers: [ids[0]!] });
    }
    expect(() =>
      plugin.buildEnd.call({
        getModuleIds: () => ids,
        getModuleInfo: (id) => ({ id, importers: [ids[0]!] }),
      }),
    ).not.toThrow();
    expect(() =>
      plugin.generateBundle.call(
        { getModuleInfo: (id) => ({ id, importers: [ids[0]!] }) },
        {},
        { 'public-render.mjs': { type: 'chunk', moduleIds: ids } },
      ),
    ).not.toThrow();
  });

  it('fails closed naming package and importer for unlisted packages', () => {
    const plugin = workerDependencyGuardPlugin(
      'print worker',
      WORKER_ALLOWED_PACKAGES,
    );
    const importer = '/repo/apps/web/app/utils/sanitizeRichText.ts';
    const disallowed
      = '/repo/node_modules/.pnpm/dompurify@3.5.1/node_modules/dompurify/'
        + 'dist/purify.es.mjs';
    plugin.buildStart();
    plugin.moduleParsed({ id: disallowed, importers: [importer] });
    expect(() =>
      plugin.buildEnd.call({
        getModuleIds: () => [importer, disallowed],
        getModuleInfo: (id) => ({ id, importers: [importer] }),
      }),
    ).toThrow(
      `print worker bundled disallowed package "dompurify" `
      + `(imported by ${importer})`,
    );
  });

  it('rejects unlisted scoped packages and tar in generateBundle', () => {
    const plugin = workerDependencyGuardPlugin(
      'print worker',
      WORKER_ALLOWED_PACKAGES,
    );
    const importer = '/repo/apps/web/server/workers/print/render.ts';
    const scopedDisallowed
      = '/repo/node_modules/.pnpm/@mapbox+node-pre-gyp@1.0.0/'
        + 'node_modules/@mapbox/node-pre-gyp/lib/main.js';
    plugin.buildStart();
    expect(() =>
      plugin.generateBundle.call(
        { getModuleInfo: (id) => ({ id, dynamicImporters: [importer] }) },
        {},
        { 'print.mjs': { type: 'chunk', moduleIds: [scopedDisallowed] } },
      ),
    ).toThrow(
      `print worker bundled disallowed package "@mapbox/node-pre-gyp" `
      + `(imported by ${importer})`,
    );

    const tarId
      = '/repo/node_modules/.pnpm/tar@7.0.0/node_modules/tar/index.js';
    plugin.buildStart();
    plugin.moduleParsed({ id: tarId, importers: [importer] });
    expect(() => plugin.buildEnd.call({})).toThrow(
      `print worker bundled disallowed package "tar" (imported by ${importer})`,
    );
  });
});
