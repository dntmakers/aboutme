import assert from 'node:assert/strict';
import { mkdtempSync, readdirSync, readFileSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import test from 'node:test';
import { generate, header } from '../generate.mjs';
import { loadInputs, write } from '../main.mjs';

const schema = () => ({
  $schema: 'https://json-schema.org/draft/2020-12/schema',
  type: 'object',
  additionalProperties: false,
  required: ['schemaVersion', 'personalDetails', 'content', 'customization'],
  properties: {
    schemaVersion: { $ref: '#/$defs/schemaVersion' },
    personalDetails: { type: 'object', properties: { fullName: { type: 'string', maxLength: 9 } } },
    content: { type: 'object', additionalProperties: { $ref: '#/$defs/section' } },
    customization: { type: 'object', properties: { pageFormat: { type: 'string', enum: ['a4', 'letter'] } } },
  },
  $defs: {
    schemaVersion: { type: 'integer', const: 2 },
    sanitizerAllowlistVersion: { const: 1 },
    entryBase: { type: 'object', required: ['id'], properties: { id: { type: 'string', format: 'uuid' } } },
    noteEntry: {
      type: 'object',
      allOf: [{ $ref: '#/$defs/entryBase' }, { type: 'object', properties: { text: { type: 'string', maxLength: 5 } } }],
      unevaluatedProperties: false,
    },
    section: {
      oneOf: [
        {
          type: 'object',
          required: ['sectionType', 'entries'],
          properties: { sectionType: { const: 'note' }, entries: { type: 'array', maxItems: 3, items: { $ref: '#/$defs/noteEntry' } } },
        },
      ],
    },
  },
});

const allowlist = {
  version: 1,
  tags: ['p'],
  attributes: { a: ['href'] },
  globalAttributes: [],
  urlSchemes: ['https'],
  linkHardening: { externalRel: 'noopener' },
};

const bearer = [{ sessionCookie: [] }, { nativeBearer: [] }];
const response = (ref) => ({ description: 'ok', content: { 'application/json': { schema: { $ref: ref } } } });

const contract = (schemas = {}, operation = {}) => ({
  openapi: '3.1.0',
  paths: {
    '/things/{id}': {
      parameters: [{ name: 'id', in: 'path', required: true, schema: { type: 'string' } }],
      post: {
        operationId: 'writeThing',
        tags: ['things'],
        security: bearer,
        requestBody: { required: true, content: { 'application/json': { schema: { $ref: '#/components/schemas/Write' } } } },
        responses: { 200: response('#/components/schemas/Thing') },
        ...operation,
      },
    },
  },
  components: {
    schemas: {
      ResumeDocument: { type: 'object' },
      ResumeCheckpointDocument: {
        type: 'object',
        required: ['personalDetails', 'content', 'customization'],
        properties: { personalDetails: { type: 'object' }, content: { type: 'object' }, customization: { type: 'object' } },
      },
      Write: { type: 'object', required: ['name'], properties: { name: { type: 'string' } } },
      Thing: { type: 'object', required: ['name'], properties: { name: { type: 'string' } } },
      ...schemas,
    },
  },
});

const run = (source = contract(), unauthenticated = [], overrides = {}) =>
  generate({ contract: source, unauthenticated, schema: schema(), allowlist, version: 2, sample: {}, ...overrides });

const thing = (properties, required = [], more = {}) => run(contract({ Thing: { type: 'object', properties, required, ...more.schema }, ...more.schemas })).get('things.dart');

const refuses = (action, pattern) => assert.throws(action, (error) => error.name === 'GenerationError' && pattern.test(error.message));

test('every output carries the generated header and repeats byte for byte', () => {
  const first = run();
  assert.deepEqual([...first.keys()], ['contract_examples.dart', 'json.dart', 'operations.dart', 'resume_document.dart', 'things.dart']);
  for (const content of first.values()) assert.ok(content.startsWith(header));
  assert.deepEqual([...run()], [...first]);
});

test('absent and null stay apart', () => {
  const out = thing(
    { a: { type: ['string', 'null'] }, b: { type: ['string', 'null'] }, c: { type: 'string' }, d: {} },
    ['a'],
  );
  assert.match(out, /final String\? a;/);
  assert.match(out, /final Present<String\?>\? b;/);
  assert.match(out, /final String\? c;/);
  assert.match(out, /final Present<Object\?>\? d;/);
  assert.match(out, /'c': \?c,/);
  assert.match(out, /map\.containsKey\('b'\) \? Present\(/);
});

test('scalars, lists, maps and nullable references', () => {
  const out = thing(
    {
      count: { type: 'integer', enum: [1, 2] },
      ratio: { type: 'number' },
      on: { type: 'boolean', const: true },
      link: { type: 'string', maxLength: 9, anyOf: [{ const: '' }, { format: 'uri', pattern: '^https://' }] },
      tags: { type: 'array', items: { type: 'string' } },
      byName: { type: 'object', additionalProperties: { $ref: '#/components/schemas/Part' } },
      loose: { type: 'object' },
      part: { anyOf: [{ $ref: '#/components/schemas/Part' }, { type: 'null' }] },
      other: { oneOf: [{ type: 'object', properties: { y: { type: 'integer' } } }, { type: 'null' }] },
      revision: { $ref: '#/components/schemas/Revision' },
    },
    ['count', 'ratio', 'on', 'link', 'tags', 'byName', 'loose', 'part', 'other', 'revision'],
    {
      schemas: {
        Part: { type: 'object', properties: { x: { type: 'string' } } },
        Revision: { type: 'string', pattern: '^[0-9]+$' },
      },
    },
  );
  for (const line of [
    'final int count;',
    'final num ratio;',
    'final bool on;',
    'final String link;',
    'final List<String> tags;',
    'final Map<String, Part> byName;',
    'final Map<String, Object?> loose;',
    'final Part? part;',
    'final ThingOther? other;',
    'final String revision;',
  ]) {
    assert.ok(out.includes(line), line);
  }
});

test('a response enum becomes unknown and a request enum has no unknown', () => {
  const enumeration = { type: 'string', enum: ['a-b', 'default'] };
  const out = run(
    contract({
      Thing: { type: 'object', properties: { kind: enumeration } },
      Write: { type: 'object', properties: { mode: enumeration } },
    }),
  ).get('things.dart');
  const response = out.slice(out.indexOf('enum ThingKind'), out.indexOf('class Write'));
  assert.match(response, /aB\('a-b'\),\n {2}defaultValue\('default'\),\n {2}unknown\(null\);/);
  assert.match(response, /String\(\) => unknown,/);
  assert.doesNotMatch(out.slice(out.indexOf('enum WriteMode')), /unknown/);
});

test('oneOf composed into an object becomes its fields, untyped where branches differ', () => {
  const branch = (kind, value) => ({ type: 'object', required: ['kind', 'value'], properties: { kind, value } });
  const base = { type: 'object', required: ['key', 'kind', 'value'], properties: { key: { type: 'string' } } };
  const part = (...branches) => thing({}, [], { schema: { allOf: [base, { oneOf: branches }] } });
  const out = part(branch({ enum: ['title', 'language'] }, { type: ['string', 'null'] }), branch({ const: 'photo' }, { type: 'boolean' }));
  assert.match(out, /final Object\? value;/);
  assert.match(out, /enum \w*Kind \{[^}]*title[^}]*language[^}]*photo/s);
  assert.match(part(branch({ const: 'a' }, { type: 'string' }), branch({ const: 'b' }, { type: 'string' })), /final String value;/);
  refuses(() => part({ type: 'string' }), /not a plain object/);
});

test('oneOf with a constant tag becomes a sealed class', () => {
  const variant = (kind, properties = {}) => ({
    type: 'object',
    required: ['kind', ...Object.keys(properties)],
    properties: { kind: { const: kind }, ...properties },
  });
  const out = thing({ actor: { $ref: '#/components/schemas/Actor' } }, ['actor'], {
    schemas: { Actor: { oneOf: [variant('owner'), variant('assistant', { name: { type: 'string' } })] } },
  });
  assert.match(out, /sealed class Actor \{/);
  assert.match(out, /class OwnerActor extends Actor \{/);
  assert.match(out, /class AssistantActor extends Actor \{/);
  assert.match(out, /'assistant' => AssistantActor\.fromJson\(map\),/);
  assert.match(out, /String\(\) => UnknownActor\(map\),/);
});

test('allOf flattens, shares inline types and implements the referenced model', () => {
  const out = thing({}, [], {
    schema: { allOf: [{ $ref: '#/components/schemas/Base' }, { required: ['mode'] }] },
    schemas: { Base: { type: 'object', properties: { mode: { type: 'string', enum: ['one'] } } } },
  });
  assert.match(out, /class Thing implements Base \{/);
  assert.match(out, /final BaseMode mode;/);
  assert.doesNotMatch(out, /ThingMode/);
});

test('a data envelope is unwrapped into the operation success type', () => {
  const out = run(
    contract({
      Envelope: { type: 'object', required: ['data'], properties: { data: {} } },
      Thing: {
        allOf: [
          { $ref: '#/components/schemas/Envelope' },
          { type: 'object', properties: { data: { type: 'array', items: { $ref: '#/components/schemas/Write' } } } },
        ],
      },
    }),
  ).get('operations.dart');
  assert.match(out, /const writeThing = Operation<Write, List<Write>>\(/);
  assert.match(out, /asObject\(json, 'response'\)\['data'\]/);
  assert.match(out, /auth: ApiAuth\.nativeBearer,/);
  assert.match(out, /ApiParameter\('id', ApiParameterLocation\.path, required: true\)/);
});

test('the resume document keeps unknown fields and unknown enum values', () => {
  const out = run().get('resume_document.dart');
  assert.match(out, /const resumeSchemaVersion = 2;/);
  assert.match(out, /sealed class Section/);
  assert.match(out, /class NoteEntry implements EntryBase/);
  assert.match(out, /\.\.\.extra,/);
  assert.match(out, /if \(const \{'a4', 'letter'\}\.contains\(map\['pageFormat'\]\)\) 'pageFormat'/);
  assert.match(out, /static const noteEntryTextMaxLength = 5;/);
  assert.match(out, /static const personalDetailsFullNameMaxLength = 9;/);
  assert.match(out, /static const sectionNoteEntriesMaxItems = 3;/);
  assert.match(out, /static const tags = \['p'\];/);
});

test('an error response model is emitted', () => {
  const source = contract(
    { Error: { type: 'object', required: ['code'], properties: { code: { type: 'string' } } } },
    { responses: { 200: response('#/components/schemas/Thing'), 412: response('#/components/schemas/Error') } },
  );
  assert.match(run(source).get('things.dart'), /class ApiError \{/);
});

test('an unsupported keyword, type or composition stops with its location', () => {
  refuses(() => thing({ a: { type: 'string', nullable: true } }), /Thing\/properties\/a: unsupported keyword nullable/);
  refuses(() => thing({ a: { type: ['string', 'integer'] } }), /properties\/a: unsupported type list/);
  refuses(() => thing({ a: { type: 'array' } }), /array without items/);
  refuses(() => thing({ a: { anyOf: [{ type: 'string' }, { type: 'integer' }] } }), /unsupported anyOf/);
  refuses(() => thing({ a: { oneOf: [{ type: 'string' }, { type: 'integer' }] } }), /constant tag/);
  refuses(() => thing({ a: { oneOf: [{ type: 'string' }, { type: 'integer' }, { type: 'null' }] } }), /unsupported oneOf/);
  refuses(() => thing({ a: { type: 'string', format: 'uuid', else: {} } }), /unsupported keyword else/);
});

test('a remote or missing reference stops generation', () => {
  refuses(() => thing({ a: { $ref: 'https://example.test/a.json' } }), /remote reference/);
  refuses(() => thing({ a: { $ref: '#/components/schemas/Missing' } }), /missing reference/);
});

test('name collisions stop generation', () => {
  refuses(() => thing({ 'a-b': { type: 'string' }, aB: { type: 'string' } }), /name collision between properties/);
  refuses(() => thing({ kind: { type: 'string', enum: ['a_b', 'a-b'] } }), /name collision between enum values/);
  refuses(
    () => thing({ b: { type: 'object', properties: { x: {} } }, c: { $ref: '#/components/schemas/ThingB' } }, [], {
      schemas: { ThingB: { type: 'object', properties: { x: {} } } },
    }),
    /name collision on ThingB/,
  );
  refuses(() => thing({ toJson: { type: 'string' } }), /collides with a Dart name/);
  refuses(() => thing({ a: { $ref: '#/components/schemas/List' } }, [], { schemas: { List: { type: 'object', properties: {} } } }), /collides with a Dart or client type/);
});

test('every nativeBearer operation is generated and the list adds only unauthenticated ones', () => {
  const open = contract({}, { security: [] });
  assert.match(run().get('operations.dart'), /const writeThing = /);
  assert.match(run().get('operations.dart'), /const generatedOperations = <Operation<Object\?, Object\?>>\[\n  writeThing,\n\];/);
  assert.match(run(open, ['writeThing']).get('operations.dart'), /auth: ApiAuth\.none,/);
  assert.doesNotMatch(run(open).get('operations.dart'), /const writeThing = /);
  refuses(() => run(contract(), ['missing']), /operations\.json\/missing: no such operation/);
  refuses(() => run(open, ['writeThing', 'writeThing']), /listed twice/);
  refuses(() => run(contract(), ['writeThing']), /generated without being listed/);
  refuses(() => run(contract({}, { security: [{ sessionCookie: [] }] }), ['writeThing']), /does not list nativeBearer/);
  refuses(() => run(contract({}, { security: [{ sessionCookie: [], nativeBearer: [] }] })), /its own security requirement/);
});

test('the contract and the server list hold the same operations', () => {
  const root = new URL('../../../../../', import.meta.url);
  const source = readFileSync(new URL('apps/server/internal/auth/native_operations.go', root), 'utf8');
  const [, clause] = source.match(/func isNativeOperation\([^)]*\) bool \{\s*switch operation \{\s*case ([^:]*):/) ?? [];
  assert.ok(clause, 'isNativeOperation no longer holds one case of names');
  assert.match(clause, /^(?:"\w+",\s*)*"\w+"$/);
  const server = new Set([...clause.matchAll(/"(\w+)"/g)].map(([, id]) => id));
  assert.ok(server.has('getMe'));
  const operations = Object.values(loadInputs().contract.paths)
    .flatMap((item) => Object.values(item))
    .filter((operation) => operation.operationId);
  const bearer = operations
    .filter((operation) => (operation.security ?? []).some((entry) => Object.hasOwn(entry, 'nativeBearer')))
    .map((operation) => operation.operationId)
    .sort();
  assert.deepEqual(bearer, [...server].sort());
  const generated = generate(loadInputs()).get('operations.dart');
  for (const id of bearer) assert.ok(generated.includes(`  id: '${id}',`), id);
  const [, list] = generated.match(/const generatedOperations = [^[]*\[\n([^\]]*)\];/);
  assert.equal(list.trim().split('\n').length, generated.match(/^  id: '/gm).length);
});

test('a schema version or allowlist that disagrees with the document stops generation', () => {
  refuses(() => run(contract(), [], { version: 3 }), /not the current version 3/);
  refuses(() => run(contract(), [], { allowlist: { ...allowlist, version: 2 } }), /does not match allowlist version 2/);
});

test('writing removes stale generated files and keeps the rest', () => {
  const directory = mkdtempSync(join(tmpdir(), 'openapi-dart-'));
  try {
    writeFileSync(join(directory, 'stale.dart'), `${header}\n`);
    writeFileSync(join(directory, 'hand.dart'), 'void main() {}\n');
    write(directory, new Map([['json.dart', `${header}\n`]]));
    assert.deepEqual(readdirSync(directory).sort(), ['hand.dart', 'json.dart']);
  } finally {
    rmSync(directory, { recursive: true, force: true });
  }
});

test('the repository contract and schema generate the committed client', () => {
  const committed = new URL('../../../lib/api/generated/', import.meta.url);
  const files = generate(loadInputs());
  assert.deepEqual(readdirSync(committed).sort(), [...files.keys()]);
  for (const [name, content] of files) assert.equal(readFileSync(new URL(name, committed), 'utf8'), content, name);
});
