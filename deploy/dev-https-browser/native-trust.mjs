import { chromium } from '@playwright/test';
import { readFileSync } from 'node:fs';
import { createServer } from 'node:https';

const LAUNCH = { channel: 'chromium', chromiumSandbox: true };
const ADMISSION_MS = 30_000;

async function bootstrap(profile, roots) {
  const context = await chromium.launchPersistentContext(profile, {
    ...LAUNCH, headless: false,
  });
  const page = context.pages()[0] ?? await context.newPage();
  await page.goto('chrome://certificate-manager');
  process.stdout.write([
    'Attended step: in the open window choose Local certificates, Custom,',
    'Installed by you, Trusted Certificates, Import. Import these two files',
    '(Cmd+Shift+G opens a path), then quit the window:',
    ...roots.map((root) => `  ${root}`),
    '',
  ].join('\n'));
  await new Promise((done) => context.once('close', done));
}

async function probeServer(directory, name) {
  const server = createServer({
    cert: readFileSync(`${directory}/${name}.crt`),
    key: readFileSync(`${directory}/${name}.key`),
  }, (_request, response) => response.end('probe'));
  await new Promise((done) => server.listen(0, '127.0.0.1', done));
  return server;
}

async function expectNavigation(context, url, error) {
  const page = await context.newPage();
  try {
    let failure = null;
    try {
      await page.goto(url, { timeout: ADMISSION_MS });
    } catch (caught) {
      failure = String(caught);
    }
    if (error === null ? failure !== null : !failure?.includes(error)) {
      throw new Error('admission navigation differs');
    }
  } finally {
    await page.close();
  }
}

async function admit(profile, emptyProfile, probes, origin) {
  const servers = [];
  const contexts = [];
  try {
    const rejected = [];
    for (const [name, error] of [
      ['wrong-root', 'ERR_CERT_AUTHORITY_INVALID'],
      ['wrong-host', 'ERR_CERT_COMMON_NAME_INVALID'],
      ['expired', 'ERR_CERT_DATE_INVALID'],
    ]) {
      const server = await probeServer(probes, name);
      servers.push(server);
      rejected.push([`https://localhost:${server.address().port}/`, error]);
    }
    const trusted = await chromium.launchPersistentContext(profile, {
      ...LAUNCH, headless: true,
    });
    contexts.push(trusted);
    for (const context of [trusted, await trusted.browser().newContext()]) {
      await expectNavigation(context, origin, null);
      for (const [url, error] of rejected) await expectNavigation(context, url, error);
    }
    const empty = await chromium.launchPersistentContext(emptyProfile, {
      ...LAUNCH, headless: true,
    });
    contexts.push(empty);
    for (const context of [empty, await empty.browser().newContext()]) {
      await expectNavigation(context, origin, 'ERR_CERT_AUTHORITY_INVALID');
    }
  } finally {
    for (const context of contexts) await context.close();
    for (const server of servers) server.close();
  }
}

const [command, ...args] = process.argv.slice(2);
try {
  if (command === 'bootstrap') {
    await bootstrap(args[0], args.slice(1));
  } else if (command === 'admit') {
    await admit(...args);
  } else {
    throw new Error('usage: native-trust.mjs bootstrap|admit');
  }
} catch {
  process.stderr.write('Native browser CA trust unavailable\n');
  process.exit(1);
}
