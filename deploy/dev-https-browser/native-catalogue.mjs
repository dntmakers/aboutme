export const SKIP_MESSAGES = Object.freeze({
  'linux-server-rendering': 'SKIP: server PDF/PNG rendering requires Linux; covered by CI',
  'native-webkit-ca': 'SKIP: native WebKit CA trust unavailable; covered by CI',
});

const run = (id, title) => ({ id, title });
const linux = (id, title) => ({ id, reason: 'linux-server-rendering', title });
const webkit = (id, title) => ({ id, reason: 'native-webkit-ca', title });
const mode = (spec, tests, skips = [], inactive = []) => ({ inactive, skips, spec, tests });

const LINKEDIN_LIMITS = 'not-LinkedIn, not-English, the time limit, and the cap';
const PASSKEY_ENABLED = 'proves the passkey second factor over native HTTPS';
const PASSKEY_DISABLED = 'proves disabled passkey enrollment answers as an unregistered route';
const TOTP_ENABLED = 'proves the authenticator-app second factor over native HTTPS';
const TOTP_DISABLED = 'proves disabled TOTP enrollment answers as an unregistered route';

export const NATIVE_MODES = Object.freeze({
  auth: mode('auth', [
    run('auth.google', 'proves trusted local Google authentication and CSRF boundaries'),
  ]),
  transport: mode('transport', [
    run('transport.cache', 'proves authenticated transport preserves cache and precondition bytes'),
  ]),
  editor: mode('editor', [
    run('editor.behavior', 'proves authenticated editor behavior over trusted HTTPS'),
    run('editor.date-locale', 'keeps a date draft focused when the interface locale changes'),
  ]),
  entry: mode('entry', [
    run('entry.shell', 'landing, sign-in, and the signed-in shell'),
    run('entry.locale-phone', 'workspace locale defaults, keyboard selection, and persists on phone'),
    run('entry.locale-desktop', 'workspace locale defaults, keyboard selection, and persists on desktop'),
  ]),
  public: mode('public', [
    run('public.guide-locales', 'the MCP guide page renders through Caddy in both languages'),
    run('public.guide-missing', 'the guides index is served in both languages and an unknown article is not found'),
    run('public.mcp-challenge', 'POST /mcp without a token returns 401 with the metadata challenge'),
  ], [
    linux('public.view-gate', 'proves sign in to view gates a resume, admits a pass holder, and opens again when switched off'),
    linux('public.hydration', 'proves a published resume hydrates in a real browser'),
  ]),
  'password-auth': mode('password-auth', [
    run('password.authentication', 'proves password authentication over native HTTPS'),
  ]),
  mcp: mode('mcp', [run('mcp.access', 'proves MCP agent access over trusted HTTPS')]),
  'mcp-ts-sdk': mode('mcp-ts-sdk', [
    run('mcp-ts-sdk.client', 'proves the official TypeScript MCP SDK client over trusted HTTPS'),
  ]),
  'mcp-sdk': mode('mcp-sdk', [run('mcp-sdk.handoff', 'MCP owner workflow browser helper')]),
  publish: mode('publish', [
    run('publish.project-pages', 'proves the public project pages, their gate, and their revocations'),
    run('publish.revocation', 'proves native HTTPS publish, discovery, and revocation'),
    run('publish.showcase', 'proves the showcase opt-in, its revocations, and delivery rules'),
    run('publish.deletion', 'proves deleting a published resume ends its owner and public reads'),
  ], [
    linux('publish.entry-points', 'proves the project entry points on the resume page and in its PDF'),
  ]),
  'shared-review': mode('shared-review', [
    run('shared-review.feedback', 'proves feedback on a published resume'),
  ]),
  exports: mode('exports', [], [
    linux('exports.gates', 'proves owner and public export gates through native HTTPS'),
  ]),
  privacy: mode('privacy', [], [
    linux('privacy.journey', 'proves account export, reauthentication, and deletion'),
  ]),
  'sample-start': mode('sample-start', [
    run('sample-start.create', 'proves register-to-create from a gallery sample'),
  ]),
  linkedin: mode('linkedin', [
    run('linkedin.sign-in', 'proves LinkedIn sign-in, linking, and cancellation over native HTTPS'),
  ]),
  'linkedin-import': mode('linkedin-import', [
    run('linkedin-import.create', 'entry link, review, and create land the imported content in the editor'),
    run('linkedin-import.limits-chromium', `${LINKEDIN_LIMITS} (chromium)`),
  ], [webkit('linkedin-import.limits-webkit', `${LINKEDIN_LIMITS} (webkit)`)]),
  'second-factor': mode('second-factor',
    [run('passkey.enabled', PASSKEY_ENABLED)], [], [PASSKEY_DISABLED]),
  'second-factor-disabled': mode('second-factor',
    [run('passkey.disabled', PASSKEY_DISABLED)], [], [PASSKEY_ENABLED]),
  totp: mode('totp', [run('totp.enabled', TOTP_ENABLED)], [], [TOTP_DISABLED]),
  'totp-disabled': mode('totp',
    [run('totp.disabled', TOTP_DISABLED)], [], [TOTP_ENABLED]),
});

export function nativeMode(name, totpShards = '') {
  if (!Object.hasOwn(NATIVE_MODES, name)) throw new Error('mode has no native proof');
  const selected = NATIVE_MODES[name];
  if (name !== 'totp' || totpShards === '') return selected;
  return {
    ...selected,
    tests: totpShards.split(',').map(
      (shard) => run(`totp.enabled.${shard}`, `${TOTP_ENABLED} (${shard})`),
    ),
  };
}

export function grepInvert(skips) {
  return skips.map(
    ({ title }) => `${title.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')}$`,
  ).join('|');
}

if (process.argv[2] === '--plan') {
  const selected = nativeMode(process.argv[3], process.argv[4] ?? '');
  const reasons = [...new Set(selected.skips.map((skip) => skip.reason))];
  process.stdout.write(`${selected.spec}\n${selected.tests.length}\n`);
  process.stdout.write(`${grepInvert(selected.skips)}\n`);
  for (const reason of reasons) process.stdout.write(`${SKIP_MESSAGES[reason]}\n`);
}
