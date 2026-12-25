import { camel, pascal, refuse } from './names.mjs';
import { Source, typeRefs } from './shape.mjs';

const methods = ['get', 'put', 'post', 'delete', 'patch', 'head', 'options', 'trace'];
const renamed = { Error: 'ApiError' };
const documentKeys = ['ResumeDocument', 'ResumeCheckpointDocument'];

const resolve = (contract, node, location) => {
  if (node?.$ref === undefined) return node;
  if (!node.$ref.startsWith('#/')) refuse(location, `remote reference ${node.$ref}`);
  const target = node.$ref
    .slice(2)
    .split('/')
    .reduce((at, key) => at?.[key], contract);
  if (!target) refuse(location, `missing reference ${node.$ref}`);
  return resolve(contract, target, node.$ref);
};

const authentication = (contract, operation) => {
  const requirements = operation.security ?? contract.security ?? [];
  if (requirements.length === 0 || requirements.some((requirement) => Object.keys(requirement).length === 0)) return 'none';
  const bearer = requirements.some((requirement) => Object.keys(requirement).join() === 'nativeBearer');
  return bearer ? 'nativeBearer' : undefined;
};

const listsBearer = (operation) => (operation.security ?? []).some((requirement) => Object.hasOwn(requirement, 'nativeBearer'));

const select = (contract, unauthenticated) => {
  const all = new Map();
  for (const [path, item] of Object.entries(contract.paths ?? {})) {
    for (const method of methods) {
      if (item[method]) all.set(item[method].operationId, { path, method, item, operation: item[method] });
    }
  }
  if (!Array.isArray(unauthenticated)) refuse('operations.json', 'is not a list of operation IDs');
  const chosen = new Set();
  for (const id of unauthenticated) {
    const location = `operations.json/${id}`;
    if (chosen.has(id)) refuse(location, 'listed twice');
    chosen.add(id);
    const found = all.get(id);
    if (!found) refuse(location, 'no such operation in the contract');
    if (listsBearer(found.operation)) refuse(location, 'the operation lists nativeBearer and is generated without being listed');
    if (authentication(contract, found.operation) !== 'none') refuse(location, 'the operation needs authentication and does not list nativeBearer');
  }
  for (const [id, { operation }] of all) {
    if (!listsBearer(operation)) continue;
    if (!authentication(contract, operation)) refuse(`#/paths/${id}`, 'nativeBearer must be its own security requirement');
    chosen.add(id);
  }
  return [...chosen].sort().map((id) => ({ id, ...all.get(id), auth: authentication(contract, all.get(id).operation) }));
};

const parametersOf = (contract, { id, path, item, operation }) => {
  const byKey = new Map();
  for (const raw of [...(item.parameters ?? []), ...(operation.parameters ?? [])]) {
    const parameter = resolve(contract, raw, id);
    if (!['path', 'query', 'header'].includes(parameter.in)) refuse(id, `unsupported parameter location ${parameter.in}`);
    byKey.set(`${parameter.in}:${parameter.name}`, { name: parameter.name, location: parameter.in, required: parameter.required === true });
  }
  const parameters = [...byKey.values()];
  for (const [, name] of path.matchAll(/\{([^}]+)\}/g)) {
    if (!byKey.has(`path:${name}`)) refuse(id, `path parameter ${name} is not declared`);
  }
  return parameters;
};

export function buildContract({ contract, unauthenticated, documentSource }) {
  const declarations = documentSource.declarations;
  const document = () => documentSource.root();
  document.external = true;
  const schemas = contract.components?.schemas ?? {};
  const source = new Source({
    declarations,
    prefix: '#/components/schemas/',
    schemas,
    preserve: false,
    typeName: (key) => renamed[key] ?? key,
    bindings: {},
  });
  source.bindings.ResumeDocument = document;
  source.bindings.ResumeCheckpointDocument = checkpointDocument(source, documentSource, schemas);

  const operations = select(contract, unauthenticated).map((entry) => {
    const { id, operation, method, path, auth } = entry;
    const name = pascal(id);
    const built = {
      id,
      dart: camel(id),
      method,
      path,
      auth,
      tag: operation.tags?.[0] ?? refuse(id, 'operation has no tag'),
      parameters: parametersOf(contract, entry),
      statuses: [],
      responseMediaTypes: [],
      response: undefined,
      request: undefined,
      errors: [],
      examples: [],
    };
    const examplesOf = (media, label, type) => {
      const list = [];
      if (media.example !== undefined) list.push(media.example);
      for (const example of Object.values(media.examples ?? {})) list.push(resolve(contract, example, id).value);
      list.forEach((value, i) => built.examples.push({ name: `${id} ${label}${i ? ` ${i + 1}` : ''}`, value, type }));
    };
    if (operation.requestBody) {
      const body = resolve(contract, operation.requestBody, id);
      const content = Object.entries(body.content ?? {});
      if (body.required !== true || content.length !== 1) refuse(`${id} requestBody`, 'body must be required with one media type');
      const [[mediaType, media]] = content;
      if (mediaType !== 'application/json' && mediaType !== 'multipart/form-data') refuse(`${id} requestBody`, `media type ${mediaType}`);
      const type = source.type(media.schema, `${name}Request`, `${id} requestBody`);
      if (type.kind !== 'ref') refuse(`${id} requestBody`, 'body is not an object or union');
      built.request = { mediaType, type };
      if (mediaType === 'application/json') examplesOf(media, 'request', type);
    }
    let shape;
    for (const [status, raw] of Object.entries(operation.responses)) {
      const code = Number(status);
      if (!Number.isInteger(code)) refuse(`${id} responses`, `unsupported status ${status}`);
      const response = resolve(contract, raw, `${id} ${status}`);
      const content = Object.entries(response.content ?? {});
      if (code >= 200 && code < 300) {
        built.statuses.push(code);
        const json = content.filter(([mediaType]) => mediaType === 'application/json');
        if (json.length && content.length !== 1) refuse(`${id} ${status}`, 'JSON beside another media type');
        for (const [mediaType] of content) {
          if (!built.responseMediaTypes.includes(mediaType)) built.responseMediaTypes.push(mediaType);
        }
        const schema = json[0]?.[1].schema;
        const next = JSON.stringify(schema ?? null);
        if (shape !== undefined && shape !== next) refuse(`${id} ${status}`, 'success statuses with different bodies');
        shape = next;
        if (schema && !built.response) {
          built.response = source.type(schema, `${name}Data`, `${id} ${status}`);
          examplesOf(json[0][1], `response ${status}`, built.response);
        }
      } else if (code >= 400) {
        for (const [mediaType, media] of content) {
          if (mediaType !== 'application/json') continue;
          if (!media.schema?.$ref) refuse(`${id} ${status}`, 'inline error schema');
          const type = source.type(media.schema, `${name}Error`, `${id} ${status}`);
          built.errors.push(type);
          examplesOf(media, `response ${status}`, type);
        }
      }
    }
    if (!built.statuses.length) refuse(`${id} responses`, 'no success status');
    return built;
  });

  const componentExamples = [];
  for (const [key, schema] of Object.entries(schemas)) {
    const type = source.named.get(key);
    if (!type || documentKeys.includes(key) || schema.example === undefined || type.kind !== 'ref') continue;
    componentExamples.push({ name: `schema ${key}`, value: schema.example, type });
  }
  return { operations, componentExamples };
}

function checkpointDocument(source, documentSource, schemas) {
  let built;
  return () => {
    if (built) return built;
    const key = 'ResumeCheckpointDocument';
    const location = `${source.prefix}${key}`;
    const schema = schemas[key];
    const expected = ['content', 'customization', 'personalDetails'];
    if ([...(schema.required ?? [])].sort().join() !== expected.join() || Object.keys(schema.properties ?? {}).sort().join() !== expected.join()) {
      refuse(location, 'no longer matches the resume document fields');
    }
    const root = documentSource.declarations.byName.get(documentSource.root().name);
    const fields = root.fields.filter((field) => expected.includes(field.wire));
    source.declarations.add({ kind: 'object', name: key, fields, implements: [], preserve: true }, location);
    built = { kind: 'ref', name: key };
    return built;
  };
}

export const reachable = (declarations, types) => {
  const seen = new Set();
  const visit = (name) => {
    if (seen.has(name)) return;
    seen.add(name);
    const declaration = declarations.byName.get(name);
    if (declaration.kind === 'object') {
      declaration.fields.flatMap((field) => typeRefs(field.type)).forEach(visit);
      declaration.implements.forEach(visit);
      if (declaration.union) visit(declaration.union);
    }
    if (declaration.kind === 'union') declaration.variants.forEach((variant) => visit(variant.name));
  };
  types.flatMap((type) => typeRefs(type)).forEach(visit);
  return seen;
};
