import { isDeepStrictEqual } from 'node:util';

import { enumMember, fieldName, pascal, refuse, takenTypeNames } from './names.mjs';

const annotations = ['description', 'title', 'example', 'examples', 'default', 'deprecated', '$comment'];
const constraints = [
  'exclusiveMaximum', 'exclusiveMinimum', 'maxItems', 'maxLength', 'maxProperties', 'maximum', 'minItems', 'minLength',
  'minProperties', 'minimum', 'pattern', 'propertyNames', 'uniqueItems', 'unevaluatedProperties', 'not', 'if', 'then',
  'format', 'contentEncoding',
];
const structural = ['$ref', 'type', 'properties', 'required', 'additionalProperties', 'items', 'enum', 'const', 'allOf', 'anyOf', 'oneOf'];
const keywords = new Set([...annotations, ...constraints, ...structural]);
const shaping = new Set(['$ref', 'type', 'properties', 'additionalProperties', 'items', 'enum', 'const', 'allOf', 'anyOf', 'oneOf']);

export const any = { kind: 'any' };

export const checkKeywords = (schema, location) => {
  if (!schema || typeof schema !== 'object' || Array.isArray(schema)) refuse(location, 'schema is not an object');
  for (const key of Object.keys(schema)) {
    if (!keywords.has(key)) refuse(location, `unsupported keyword ${key}`);
  }
};

const isShapeless = (schema) => Object.keys(schema).every((key) => !shaping.has(key));
const isRefinement = (schema) => Object.keys(schema).every((key) => !shaping.has(key) && key !== 'required');
const isNullSchema = (schema) => schema.type === 'null' && Object.keys(schema).length === 1;

export class Declarations {
  constructor() {
    this.byName = new Map();
  }

  add(declaration, location) {
    const { name } = declaration;
    if (!/^[A-Z][A-Za-z0-9]*$/.test(name)) refuse(location, `type name ${JSON.stringify(name)} is not a Dart name`);
    if (takenTypeNames.has(name)) refuse(location, `type name ${name} collides with a Dart or client type`);
    if (this.byName.has(name)) refuse(location, `name collision on ${name} with ${this.byName.get(name).location}`);
    this.byName.set(name, { ...declaration, location });
    return this.byName.get(name);
  }
}

export class Source {
  constructor({ declarations, prefix, schemas, preserve, typeName = pascal, bindings = {} }) {
    Object.assign(this, { declarations, prefix, schemas, preserve, typeName, bindings });
    this.named = new Map();
    this.building = new Set();
    this.properties = new Map();
  }

  target(ref, location) {
    if (typeof ref !== 'string' || !ref.startsWith('#/')) refuse(location, `remote reference ${ref}`);
    if (!ref.startsWith(this.prefix)) refuse(location, `reference outside ${this.prefix}: ${ref}`);
    const key = ref.slice(this.prefix.length);
    if (!Object.hasOwn(this.schemas, key)) refuse(location, `missing reference ${ref}`);
    return key;
  }

  component(key) {
    if (this.bindings[key]) return this.bindings[key]();
    if (this.named.has(key)) return this.named.get(key);
    const location = `${this.prefix}${key}`;
    if (this.building.has(key)) refuse(location, 'recursive schema');
    this.building.add(key);
    const type = this.type(this.schemas[key], this.typeName(key), location);
    this.building.delete(key);
    this.named.set(key, type);
    return type;
  }

  type(schema, name, location) {
    checkKeywords(schema, location);
    if (schema.$ref !== undefined) {
      if (Object.keys(schema).some((key) => key !== '$ref' && shaping.has(key))) refuse(location, '$ref with a shaping sibling');
      return this.component(this.target(schema.$ref, location));
    }
    if (schema.anyOf) return this.anyOf(schema, name, location);
    if (schema.oneOf) {
      return schema.oneOf.some(isNullSchema) ? this.nullableBranch('oneOf', schema, name, location) : this.union(schema, name, location);
    }
    if (schema.allOf) {
      const external = this.external(schema.allOf);
      if (external) return external;
      if (schema.type === undefined || schema.type === 'object') {
        if (schema.allOf.some((member) => !isShapeless(member))) return this.object(schema, name, location);
      }
    }
    let { type } = schema;
    let nullable = false;
    if (Array.isArray(type)) {
      const rest = type.filter((item) => item !== 'null');
      if (rest.length !== 1) refuse(location, `unsupported type list ${JSON.stringify(type)}`);
      nullable = rest.length !== type.length;
      [type] = rest;
    }
    const built = this.plain(schema, type, name, location);
    return nullable || built.nullable ? { ...built, nullable: true } : built;
  }

  external(members) {
    for (const member of members) {
      const key = member?.$ref?.startsWith(this.prefix) ? member.$ref.slice(this.prefix.length) : undefined;
      if (key && this.bindings[key]?.external && members.every((other) => other === member || other.type === 'object')) {
        return this.bindings[key]();
      }
    }
    return undefined;
  }

  plain(schema, type, name, location) {
    if (schema.enum) return this.enumeration(schema, type, name, location);
    if (type === undefined) {
      if (schema.properties) return this.object(schema, name, location);
      if (schema.const !== undefined) return this.constant(schema.const, location);
      if (isShapeless(schema)) return any;
      refuse(location, 'schema has no type');
    }
    if (schema.const !== undefined && !['string', 'integer', 'boolean'].includes(type)) refuse(location, `const on ${type}`);
    switch (type) {
      case 'string':
        return { kind: schema.format === 'binary' ? 'bytes' : 'string' };
      case 'integer':
        return { kind: 'int' };
      case 'number':
        return { kind: 'num' };
      case 'boolean':
        return { kind: 'bool' };
      case 'array':
        if (!schema.items) refuse(location, 'array without items');
        return { kind: 'list', item: this.type(schema.items, `${name}Item`, `${location}/items`) };
      case 'object':
        if (schema.properties) return this.object(schema, name, location);
        if (schema.additionalProperties && typeof schema.additionalProperties === 'object') {
          const value = this.type(schema.additionalProperties, `${name}Value`, `${location}/additionalProperties`);
          return { kind: 'map', value };
        }
        return { kind: 'map', value: any };
      default:
        return refuse(location, `unsupported type ${type}`);
    }
  }

  constant(value, location) {
    if (typeof value === 'string') return { kind: 'string' };
    if (typeof value === 'boolean') return { kind: 'bool' };
    if (Number.isInteger(value)) return { kind: 'int' };
    return refuse(location, `unsupported const ${JSON.stringify(value)}`);
  }

  enumeration(schema, type, name, location) {
    const nullable = schema.enum.includes(null);
    const values = schema.enum.filter((value) => value !== null);
    if (type === 'integer') {
      if (!values.every(Number.isInteger)) refuse(location, 'integer enum with a non-integer value');
      return { kind: 'int', nullable };
    }
    if ((type !== undefined && type !== 'string') || !values.every((value) => typeof value === 'string')) {
      refuse(location, 'enum is not a string enum');
    }
    const cases = values.map((wire) => ({ wire, dart: enumMember(wire, location) }));
    if (new Set(cases.map((item) => item.dart)).size !== cases.length) refuse(location, 'name collision between enum values');
    this.declarations.add({ kind: 'enum', name, values: cases, preserve: this.preserve }, location);
    return { kind: 'ref', name, nullable };
  }

  nullableBranch(keyword, schema, name, location) {
    const branches = schema[keyword];
    branches.forEach((branch, i) => checkKeywords(branch, `${location}/${keyword}/${i}`));
    const rest = branches.filter((branch) => !isNullSchema(branch));
    if (rest.length !== 1 || branches.length !== 2) refuse(location, `unsupported ${keyword}`);
    return { ...this.type(rest[0], name, `${location}/${keyword}`), nullable: true };
  }

  anyOf(schema, name, location) {
    const branches = schema.anyOf;
    branches.forEach((branch, i) => checkKeywords(branch, `${location}/anyOf/${i}`));
    if (branches.some(isNullSchema)) return this.nullableBranch('anyOf', schema, name, location);
    const onlyConstrains = branches.every((branch) => Object.keys(branch).every((key) => key === 'const' || key === 'format' || key === 'pattern'));
    if (schema.type && onlyConstrains) {
      const { anyOf: _, ...base } = schema;
      return this.type(base, name, location);
    }
    return refuse(location, 'unsupported anyOf');
  }

  union(schema, name, location) {
    const branches = schema.oneOf;
    branches.forEach((branch, i) => checkKeywords(branch, `${location}/oneOf/${i}`));
    const tags = branches.map((branch) =>
      Object.entries(branch.properties ?? {})
        .filter(([, property]) => typeof property.const === 'string')
        .map(([key]) => key),
    );
    const tag = tags[0].find((key) => tags.every((list) => list.includes(key)) && branches.every((branch) => branch.required?.includes(key)));
    if (!tag) refuse(location, 'oneOf without a required constant tag');
    const variants = branches.map((branch) => ({ wire: branch.properties[tag].const, name: `${pascal(branch.properties[tag].const)}${name}` }));
    if (new Set(variants.map((variant) => variant.wire)).size !== variants.length) refuse(location, 'name collision between oneOf tags');
    this.declarations.add({ kind: 'union', name, tag: { wire: tag, dart: fieldName(tag, location) }, variants, preserve: this.preserve }, location);
    branches.forEach((branch, i) => {
      const { [tag]: _, ...properties } = branch.properties;
      const required = (branch.required ?? []).filter((key) => key !== tag);
      this.object({ ...branch, properties, required }, variants[i].name, `${location}/oneOf/${i}`, { union: name });
    });
    return { kind: 'ref', name };
  }

  property(schema, name, location) {
    if (!this.properties.has(location)) this.properties.set(location, this.type(schema, name, location));
    return this.properties.get(location);
  }

  mergeBranches(branches, location) {
    const names = new Set();
    branches.forEach((branch, i) => {
      checkKeywords(branch, `${location}/${i}`);
      if (branch.type !== 'object' || !branch.properties || branch.allOf || branch.anyOf || branch.oneOf || branch.$ref !== undefined || branch.additionalProperties) {
        refuse(`${location}/${i}`, 'a composed oneOf branch is not a plain object');
      }
      for (const [key, property] of Object.entries(branch.properties)) {
        checkKeywords(property, `${location}/${i}/properties/${key}`);
        names.add(key);
      }
    });
    const properties = Object.fromEntries([...names].map((key) => {
      const declared = branches.map((branch) => branch.properties[key]).filter(Boolean);
      if (declared.every((property) => isDeepStrictEqual(property, declared[0]))) return [key, declared[0]];
      const words = declared.flatMap((property) => property.enum ?? [property.const]);
      return [key, words.every((word) => typeof word === 'string') ? { type: 'string', enum: [...new Set(words)] } : {}];
    }));
    const required = [...names].filter((key) => branches.every((branch) => branch.required?.includes(key)));
    return { type: 'object', properties, required };
  }

  flatten(schema, location, merged) {
    checkKeywords(schema, location);
    if (schema.$ref !== undefined) {
      const key = this.target(schema.$ref, location);
      const type = this.component(key);
      const declaration = type.kind === 'ref' && this.declarations.byName.get(type.name);
      if (declaration && declaration.kind === 'object' && !declaration.envelope) merged.implements.add(type.name);
      this.flatten(this.schemas[key], `${this.prefix}${key}`, merged);
    }
    if (schema.anyOf) refuse(location, 'anyOf inside an object composition');
    if (schema.oneOf) {
      if (Object.keys(schema).some((key) => key !== 'oneOf' && shaping.has(key))) refuse(location, 'oneOf with a shaping sibling');
      return this.flatten(this.mergeBranches(schema.oneOf, `${location}/oneOf`), location, merged);
    }
    const types = [schema.type ?? 'object'].flat().filter((type) => type !== 'null');
    if (types.join() !== 'object') refuse(location, `composition of type ${schema.type}`);
    if (schema.additionalProperties && schema.properties) refuse(location, 'open object with properties');
    (schema.allOf ?? []).forEach((member, i) => {
      if (isRefinement(member)) return checkKeywords(member, `${location}/allOf/${i}`);
      return this.flatten(member, `${location}/allOf/${i}`, merged);
    });
    for (const [key, property] of Object.entries(schema.properties ?? {})) {
      const earlier = merged.properties.get(key);
      if (!earlier || Object.keys(earlier.schema).length === 0) {
        merged.properties.set(key, { schema: property, location: `${location}/properties/${key}` });
      } else if (Object.keys(property).length !== 0) {
        refuse(`${location}/properties/${key}`, 'property declared twice');
      }
    }
    for (const key of schema.required ?? []) merged.required.add(key);
  }

  object(schema, name, location, { union } = {}) {
    const merged = { properties: new Map(), required: new Set(), implements: new Set() };
    this.flatten(schema, location, merged);
    const envelope = !this.preserve && merged.properties.size === 1 && merged.properties.has('data') && merged.required.has('data');
    if (envelope) {
      const { schema: data, location: at } = merged.properties.get('data');
      const inner = name.endsWith('Data') ? name : `${name}Data`;
      return { kind: 'envelope', data: this.type(data, inner, at) };
    }
    const fields = [...merged.properties].map(([wire, property]) => ({
      wire,
      dart: fieldName(wire, property.location),
      required: merged.required.has(wire),
      type: this.property(property.schema, `${name}${pascal(wire)}`, property.location),
    }));
    if (new Set(fields.map((field) => field.dart)).size !== fields.length) refuse(location, 'name collision between properties');
    for (const key of merged.required) {
      if (!merged.properties.has(key)) refuse(location, `required property ${key} is not declared`);
    }
    this.declarations.add({ kind: 'object', name, fields, implements: [...merged.implements], union, preserve: this.preserve }, location);
    return { kind: 'ref', name };
  }
}

export const bytesOnly = (declaration) => declaration.fields.length > 0 && declaration.fields.every((field) => field.type.kind === 'bytes');
export const typeRefs = (type, out = []) => {
  if (type.kind === 'ref') out.push(type.name);
  if (type.kind === 'list') typeRefs(type.item, out);
  if (type.kind === 'map') typeRefs(type.value, out);
  if (type.kind === 'envelope') typeRefs(type.data, out);
  return out;
};
