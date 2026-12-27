import { spawnSync } from 'node:child_process';
import { mkdirSync, rmSync, writeFileSync } from 'node:fs';
import { resolve } from 'node:path';

export const licenceReportDir = resolve('.nuxt/licence-report');
export const licencePublicDir = resolve('.nuxt/licence-public');
const generator = resolve('../../scripts/licences/generate.mjs');

interface OutputItem {
  type: string;
  modules?: Record<string, unknown>;
  moduleIds?: readonly string[];
}

export const resetLicenceReports = (): void => {
  rmSync(licenceReportDir, { recursive: true, force: true });
  rmSync(licencePublicDir, { recursive: true, force: true });
  mkdirSync(licencePublicDir, { recursive: true });
};

export const licenceReportPlugin = (name?: string) => {
  const collected = new Map<string, Set<string>>();
  return {
    name: 'licence-report',
    generateBundle(
      this: { environment?: { name: string } },
      _options: unknown,
      bundle: Record<string, OutputItem>,
    ) {
      const report = name ?? `vite-${this.environment?.name ?? 'unknown'}`;
      const modules = collected.get(report) ?? new Set<string>();
      for (const item of Object.values(bundle)) {
        if (item.type !== 'chunk') continue;
        const ids = item.moduleIds ?? Object.keys(item.modules ?? {});
        for (const id of ids) modules.add(id);
      }
      collected.set(report, modules);
      mkdirSync(licenceReportDir, { recursive: true });
      writeFileSync(
        resolve(licenceReportDir, `${report}.json`),
        `${JSON.stringify({ modules: [...modules].sort() })}\n`,
      );
    },
  };
};

export const writeLicenceNotice = (): void => {
  const result = spawnSync(
    process.execPath,
    [generator, 'web-notice', '--app', resolve('.'), '--out', licencePublicDir],
    { stdio: 'inherit' },
  );
  if (result.status !== 0) {
    throw new Error('Third-party licence notice generation failed.');
  }
};
