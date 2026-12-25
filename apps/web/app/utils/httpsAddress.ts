export type AddressProblem = 'scheme' | 'address';

const SCHEME = /^https:\/\//iu;
const BROKEN_ESCAPE = /%(?![\dA-F]{2})/iu;
const USER = /^[\w.~!$&'()*+,;=:%@-]*$/u;
const HOST
  = /^(?:[\w.~!$&'()*+,;=\]<>"-]|\P{ASCII}|%(?:25|[89A-F][\dA-F]))+$/iu;
const PORT = /^(?::\d*)?$/u;
const ZONE = /%25[\w.~-]+$/u;

function validIPv6(value: string): boolean {
  try {
    return new URL(`https://[${value.replace(ZONE, '')}]`).hostname !== '';
  } catch {
    return false;
  }
}

function validHost(value: string): boolean {
  if (value.startsWith('[')) {
    const end = value.lastIndexOf(']');
    return end > 0
      && PORT.test(value.slice(end + 1))
      && validIPv6(value.slice(1, end));
  }
  const colon = value.indexOf(':');
  const name = colon === -1 ? value : value.slice(0, colon);
  return HOST.test(name) && PORT.test(value.slice(name.length));
}

export function normalizeHttpsScheme(value: string): string {
  return value.replace(SCHEME, 'https://');
}

export function httpsAddressProblem(value: string): AddressProblem | null {
  if (!SCHEME.test(value)) return 'scheme';
  const rest = value.replace(SCHEME, '');
  const hash = rest.indexOf('#');
  const fragment = hash === -1 ? '' : rest.slice(hash + 1);
  const [location = ''] = (hash === -1 ? rest : rest.slice(0, hash))
    .split('?', 1);
  const slash = location.indexOf('/');
  const authority = slash === -1 ? location : location.slice(0, slash);
  const path = slash === -1 ? '' : location.slice(slash);
  const at = authority.lastIndexOf('@');
  const user = at === -1 ? '' : authority.slice(0, at);
  const valid = USER.test(user)
    && !BROKEN_ESCAPE.test(user)
    && validHost(authority.slice(at + 1))
    && !BROKEN_ESCAPE.test(path)
    && !BROKEN_ESCAPE.test(fragment);
  return valid ? null : 'address';
}
