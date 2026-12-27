import { existsSync, readFileSync, realpathSync } from 'node:fs';
import { createRequire } from 'node:module';
import { dirname, join, relative, sep } from 'node:path';
import { fileURLToPath } from 'node:url';

export function pinnedNode(toolVersions) {
  const match = /^nodejs ([0-9]+\.[0-9]+\.[0-9]+)$/m.exec(toolVersions);
  if (match === null) throw new Error('.tool-versions has no nodejs pin');
  return match[1];
}

export function checkRuntime({ platform, arch, version }, toolVersions) {
  if (platform !== 'darwin' || arch !== 'arm64') {
    throw new Error('native browsers require an arm64 Node on macOS');
  }
  const pin = pinnedNode(toolVersions);
  if (version !== `v${pin}`) throw new Error(`Node ${version} is not the pinned v${pin}`);
}

export function revisionDirectory(root, executable, name, revisions) {
  const path = relative(root, executable);
  const directory = path.split(sep)[0];
  const allowed = revisions.some((revision) => (
    directory === `${name}-${revision}`
      || (directory.startsWith(`${name}_`) && directory.endsWith(`-${revision}`))
  ));
  if (path.startsWith('..') || !allowed) {
    throw new Error(`${name} is not the pinned private build`);
  }
  if (!existsSync(executable) || !existsSync(join(root, directory, 'INSTALLATION_COMPLETE'))) {
    throw new Error(`${name} is missing; run make dev-https-browser-install`);
  }
  return directory.slice(directory.lastIndexOf('-') + 1);
}

function installed(packageDir, browsersPath) {
  const require = createRequire(join(packageDir, 'package.json'));
  const pinned = require('./package.json').devDependencies['@playwright/test'];
  const testPackage = require.resolve('@playwright/test/package.json');
  if (require(testPackage).version !== pinned
    || !readFileSync(join(packageDir, 'pnpm-lock.yaml'), 'utf8')
      .includes(`'@playwright/test@${pinned}':`)) {
    throw new Error('installed Playwright differs from its pin');
  }
  const playwright = createRequire(testPackage).resolve('playwright/package.json');
  const coreRequire = createRequire(playwright);
  const coreDir = dirname(coreRequire.resolve('playwright-core/package.json'));
  const manifest = JSON.parse(readFileSync(join(coreDir, 'browsers.json'), 'utf8'));
  const core = coreRequire('playwright-core');
  const root = realpathSync(browsersPath);
  const revisions = {};
  for (const name of ['chromium', 'webkit']) {
    const entry = manifest.browsers.find((browser) => browser.name === name);
    revisions[name] = revisionDirectory(root, core[name].executablePath(), name, [
      entry.revision, ...Object.values(entry.revisionOverrides ?? {}),
    ]);
  }
  return revisions;
}

if (process.argv[1] !== undefined
  && realpathSync(process.argv[1]) === fileURLToPath(import.meta.url)) {
  const [command, toolVersions] = process.argv.slice(2);
  try {
    checkRuntime(process, readFileSync(toolVersions, 'utf8'));
    if (command === 'check') {
      const browsersPath = process.env.PLAYWRIGHT_BROWSERS_PATH;
      if (!browsersPath) throw new Error('PLAYWRIGHT_BROWSERS_PATH is required');
      const found = installed(dirname(fileURLToPath(import.meta.url)), browsersPath);
      process.stdout.write(`${found.chromium}\n${found.webkit}\n`);
    } else if (command !== 'runtime') {
      throw new Error('usage: native-browsers.mjs runtime|check <tool-versions>');
    }
  } catch (error) {
    process.stderr.write(`dev-https-browser: ${error.message}\n`);
    process.exit(1);
  }
}
