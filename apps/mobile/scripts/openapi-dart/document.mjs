import { pascal, camel, refuse, dartString } from './names.mjs';
import { Source, checkKeywords } from './shape.mjs';

const rootKeys = ['$schema', '$id', '$defs'];
const limitKeywords = ['minLength', 'maxLength', 'minItems', 'maxItems', 'maxProperties', 'minimum', 'maximum', 'exclusiveMinimum'];

export function documentSource({ declarations, schema }) {
  const root = Object.fromEntries(Object.entries(schema).filter(([key]) => !rootKeys.includes(key)));
  const source = new Source({ declarations, prefix: '#/$defs/', schemas: schema.$defs ?? {}, preserve: true });
  let built;
  source.root = () => {
    built ??= source.object(root, 'ResumeDocument', '#', {});
    return built;
  };
  return source;
}

export function limits(schema) {
  const out = new Map();
  const visit = (node, name, location) => {
    if (!node || typeof node !== 'object') return;
    for (const keyword of limitKeywords) {
      if (typeof node[keyword] !== 'number') continue;
      const key = camel(`${name} ${keyword}`);
      if (out.has(key) && out.get(key) !== node[keyword]) refuse(location, `name collision on limit ${key}`);
      out.set(key, node[keyword]);
    }
    for (const [key, property] of Object.entries(node.properties ?? {})) visit(property, `${name} ${key}`, `${location}/properties/${key}`);
    if (node.items) visit(node.items, `${name} item`, `${location}/items`);
    for (const [i, member] of (node.allOf ?? []).entries()) visit(member, name, `${location}/allOf/${i}`);
    for (const [i, branch] of (node.oneOf ?? []).entries()) {
      const tag = Object.values(branch.properties ?? {}).find((property) => typeof property.const === 'string')?.const;
      visit(branch, `${name} ${tag ?? i}`, `${location}/oneOf/${i}`);
    }
  };
  for (const [key, property] of Object.entries(schema.properties ?? {})) visit(property, key, `#/properties/${key}`);
  for (const [key, def] of Object.entries(schema.$defs ?? {})) {
    checkKeywords(def, `#/$defs/${key}`);
    visit(def, pascal(key), `#/$defs/${key}`);
  }
  return out;
}

export function constants({ schema, allowlist, version }) {
  if (schema.$defs?.schemaVersion?.const !== version) refuse('#/$defs/schemaVersion', `is not the current version ${version}`);
  if (schema.$defs?.sanitizerAllowlistVersion?.const !== allowlist.version) {
    refuse('#/$defs/sanitizerAllowlistVersion', `does not match allowlist version ${allowlist.version}`);
  }
  const strings = (list) => `[${list.map(dartString).join(', ')}]`;
  const attributes = Object.entries(allowlist.attributes)
    .map(([tag, list]) => `${dartString(tag)}: ${strings(list)}`)
    .join(', ');
  const bounds = [...limits(schema)].map(([name, value]) => `  static const ${name} = ${value};`);
  return `const resumeSchemaVersion = ${version};

abstract final class SanitizerAllowlist {
  static const version = ${allowlist.version};
  static const tags = ${strings(allowlist.tags)};
  static const attributes = <String, List<String>>{${attributes}};
  static const globalAttributes = <String>${strings(allowlist.globalAttributes)};
  static const urlSchemes = ${strings(allowlist.urlSchemes)};
  static const externalRel = ${dartString(allowlist.linkHardening.externalRel)};
}

abstract final class ResumeLimits {
${bounds.join('\n')}
}
`;
}
