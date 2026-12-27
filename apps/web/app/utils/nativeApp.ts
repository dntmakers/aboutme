import { validateReturnPath } from './returnPath';

export const NATIVE_AUTHORIZE_PATH = '/authorize/app';

export type NativePlatform = 'ios' | 'android';
export type NativePurpose = 'sign_in' | 'reauth';

export interface NativeAuthorizeRequest {
  readonly client_id: 'vn.aboutme.app';
  readonly redirect_uri: string;
  readonly response_type: 'code';
  readonly code_challenge: string;
  readonly code_challenge_method: 'S256';
  readonly state: string;
  readonly platform: NativePlatform;
  readonly purpose: NativePurpose;
}

const CLIENT_ID = 'vn.aboutme.app';
const CALLBACK_PATH = '/oauth/native/callback';
const DEV_REDIRECT = 'vn.aboutme.app.dev:/oauth/native/callback';
const BASE64URL_43 = /^[A-Za-z0-9_-]{43}$/u;
const PARAMETERS: ReadonlySet<string> = new Set([
  'client_id',
  'redirect_uri',
  'response_type',
  'code_challenge',
  'code_challenge_method',
  'state',
  'platform',
  'purpose',
  'lang',
]);

type Query = Readonly<Record<string, unknown>>;

export function parseNativeAuthorizeQuery(
  query: Query,
  origin: string,
): NativeAuthorizeRequest | null {
  const keys = Object.keys(query);
  if (
    keys.length !== PARAMETERS.size
    || !keys.every((key) => PARAMETERS.has(key))
    || !keys.every((key) => typeof query[key] === 'string')
  ) {
    return null;
  }
  const values = query as Readonly<Record<string, string>>;
  const {
    client_id: clientId = '',
    redirect_uri: redirectURI = '',
    response_type: responseType,
    code_challenge: codeChallenge = '',
    code_challenge_method: method,
    state = '',
    platform,
    purpose,
    lang,
  } = values;
  if (
    clientId !== CLIENT_ID
    || (redirectURI !== `${origin}${CALLBACK_PATH}`
      && redirectURI !== DEV_REDIRECT)
    || responseType !== 'code'
    || !BASE64URL_43.test(codeChallenge)
    || method !== 'S256'
    || !BASE64URL_43.test(state)
    || (platform !== 'ios' && platform !== 'android')
    || (purpose !== 'sign_in' && purpose !== 'reauth')
    || (lang !== 'vi' && lang !== 'en')
  ) {
    return null;
  }
  return {
    client_id: CLIENT_ID,
    redirect_uri: redirectURI,
    response_type: 'code',
    code_challenge: codeChallenge,
    code_challenge_method: 'S256',
    state,
    platform,
    purpose,
  };
}

function isIosAuthorizePath(value: unknown): boolean {
  const path = validateReturnPath(value);
  if (path === null) return false;
  const [pathname, search = ''] = path.split('?');
  return pathname === NATIVE_AUTHORIZE_PATH
    && new URLSearchParams(search).get('platform') === 'ios';
}

export function isIosAppFlow(query: Query): boolean {
  return query.app === 'ios' || isIosAuthorizePath(query.next);
}

export function authPath(
  base: string,
  next: string | null,
  iosApp: boolean,
): string {
  const parts: string[] = [];
  if (iosApp) parts.push('app=ios');
  if (next !== null) parts.push(`next=${encodeURIComponent(next)}`);
  return parts.length === 0 ? base : `${base}?${parts.join('&')}`;
}

interface UserAgentData {
  readonly platform?: string;
  getHighEntropyValues(
    hints: readonly string[],
  ): Promise<{ readonly platformVersion?: string }>;
}

const MIN_ANDROID_MAJOR = 12;

export async function isAndroidTooOld(): Promise<boolean> {
  const data = (navigator as { userAgentData?: UserAgentData }).userAgentData;
  if (data?.platform !== 'Android') return false;
  try {
    const { platformVersion } = await data.getHighEntropyValues(
      ['platformVersion'],
    );
    const major = Number.parseInt(platformVersion ?? '', 10);
    return major > 0 && major < MIN_ANDROID_MAJOR;
  } catch {
    return false;
  }
}
