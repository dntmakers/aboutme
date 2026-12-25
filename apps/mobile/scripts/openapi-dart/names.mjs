export class GenerationError extends Error {
  constructor(location, message) {
    super(`${location}: ${message}`);
    this.name = 'GenerationError';
  }
}

export const refuse = (location, message) => {
  throw new GenerationError(location, message);
};

const words = (value) =>
  value
    .replace(/([a-z0-9])([A-Z])/g, '$1 $2')
    .split(/[^A-Za-z0-9]+/)
    .filter(Boolean);

const capitalize = (word) => word.charAt(0).toUpperCase() + word.slice(1);

const lowerWhenAllCaps = (word) => (/^[A-Z0-9]+$/.test(word) ? word.toLowerCase() : word);

export const pascal = (value) => words(value).map(lowerWhenAllCaps).map(capitalize).join('');

export const camel = (value) => {
  const name = pascal(value);
  return name.charAt(0).toLowerCase() + name.slice(1);
};

export const snake = (value) =>
  words(value)
    .map((word) => word.toLowerCase())
    .join('_');

const reserved = new Set(
  ('assert break case catch class const continue default do else enum extends false final finally for if in is new null ' +
    'rethrow return super switch this throw true try var void when while with await yield').split(' '),
);

const members = new Set(['extra', 'fromJson', 'hashCode', 'index', 'name', 'noSuchMethod', 'raw', 'runtimeType', 'toJson', 'toString', 'unknown', 'values']);

export const enumMember = (wire, location) => {
  const name = camel(wire);
  if (!/^[a-z][A-Za-z0-9]*$/.test(name)) refuse(location, `enum value ${JSON.stringify(wire)} has no Dart name`);
  return reserved.has(name) || members.has(name) ? `${name}Value` : name;
};

export const fieldName = (wire, location) => {
  const name = camel(wire);
  if (!/^[a-z][A-Za-z0-9]*$/.test(name)) refuse(location, `property ${JSON.stringify(wire)} has no Dart name`);
  if (reserved.has(name) || ['extra', 'raw', 'fromJson', 'toJson', 'hashCode', 'runtimeType', 'toString', 'noSuchMethod'].includes(name)) {
    refuse(location, `property ${JSON.stringify(wire)} collides with a Dart name`);
  }
  return name;
};

export const takenTypeNames = new Set(
  ('ApiAuth ApiMethod ApiParameter ApiParameterLocation BigInt Comparable DateTime Deprecated Duration Enum Error Exception ' +
    'Function Future Iterable Iterator List Map Match Never Null Object Operation Pattern Present Record RegExp ResumeLimits ' +
    'SanitizerAllowlist Set Sink StackTrace Stopwatch Stream String StringBuffer Symbol Type Uri').split(' '),
);

export const dartString = (value) =>
  `'${value
    .replaceAll('\\', '\\\\')
    .replaceAll("'", "\\'")
    .replaceAll('$', '\\$')
    .replaceAll('\n', '\\n')
    .replaceAll('\r', '\\r')
    .replaceAll('\t', '\\t')}'`;
