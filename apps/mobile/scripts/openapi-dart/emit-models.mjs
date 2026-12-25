import { dartString, refuse } from './names.mjs';

export const dartType = (type) => {
  const names = { string: 'String', int: 'int', num: 'num', bool: 'bool', bytes: 'List<int>' };
  if (type.kind === 'any') return 'Object?';
  let out = names[type.kind];
  if (type.kind === 'ref') out = type.name;
  if (type.kind === 'list') out = `List<${dartType(type.item)}>`;
  if (type.kind === 'map') out = `Map<String, ${dartType(type.value)}>`;
  return type.nullable ? `${out}?` : out;
};

const fieldType = (field) => {
  if (field.type.kind === 'any') return field.required ? 'Object?' : 'Present<Object?>?';
  if (field.required) return dartType(field.type);
  if (field.type.nullable) return `Present<${dartType(field.type)}>?`;
  return `${dartType(field.type)}?`;
};

const decoder = (declarations, type, expression, context) => {
  const at = dartString(context);
  if (type.kind === 'any') return expression;
  if (type.nullable) {
    return `${expression} == null ? null : ${decoder(declarations, { ...type, nullable: false }, expression, context)}`;
  }
  switch (type.kind) {
    case 'string':
      return `asString(${expression}, ${at})`;
    case 'int':
      return `asInt(${expression}, ${at})`;
    case 'num':
      return `asNum(${expression}, ${at})`;
    case 'bool':
      return `asBool(${expression}, ${at})`;
    case 'bytes':
      return `asBytes(${expression}, ${at})`;
    case 'ref':
      return `${type.name}.fromJson(${expression})`;
    case 'list':
      return `asList(${expression}, ${at}, (item) => ${decoder(declarations, type.item, 'item', context)})`;
    case 'map':
      return `asMap(${expression}, ${at}, (value) => ${decoder(declarations, type.value, 'value', context)})`;
    default:
      return refuse(context, `cannot decode ${type.kind}`);
  }
};

const needsEncoding = (type) =>
  type.kind === 'ref' || (type.kind === 'list' && needsEncoding(type.item)) || (type.kind === 'map' && needsEncoding(type.value));

export const encoder = (type, expression) => {
  if (!needsEncoding(type)) return expression;
  const dot = type.nullable ? '?.' : '.';
  if (type.kind === 'ref') return `${expression}${dot}toJson()`;
  if (type.kind === 'list') return `${expression}${dot}map((item) => ${encoder(type.item, 'item')}).toList()`;
  return `${expression}${dot}map((key, value) => MapEntry(key, ${encoder(type.value, 'value')}))`;
};

const preservedEnum = (declarations, declaration, field) => {
  if (!declaration.preserve) return undefined;
  const target = field.type.kind === 'ref' && declarations.byName.get(field.type.name);
  if (target && target.kind === 'enum') return target;
  const inner = field.type.kind === 'list' ? field.type.item : field.type.value;
  if (inner?.kind === 'ref' && declarations.byName.get(inner.name)?.kind === 'enum') {
    refuse(declaration.location, 'a resume document cannot keep unknown values inside a list or map of enums');
  }
  return undefined;
};

const emitEnum = (declaration, usage) => {
  const { name, values } = declaration;
  const open = usage.response || usage.document;
  const cases = values.map((value) => `  ${value.dart}(${dartString(value.wire)})`);
  if (open) cases.push('  unknown(null)');
  const arms = values.map((value) => `    ${dartString(value.wire)} => ${value.dart},`);
  if (open) arms.push('    String() => unknown,');
  return `enum ${name} {
${cases.join(',\n')};

  const ${name}(this._wire);

  static ${name} fromJson(Object? json) => switch (json) {
${arms.join('\n')}
    _ => throw const FormatException(${dartString(`${name} has an unexpected value`)}),
  };

  final ${open ? 'String?' : 'String'} _wire;

  String toJson() => ${open ? `_wire ?? (throw StateError(${dartString(`${name}.unknown cannot be sent`)}))` : '_wire'};
}
`;
};

const emitObject = (declarations, declaration) => {
  const { name, fields, preserve } = declaration;
  const union = declaration.union && declarations.byName.get(declaration.union);
  const inherited = new Set(declaration.implements.flatMap((item) => declarations.byName.get(item).fields.map((field) => field.dart)));
  const overrides = declaration.implements.length > 0 || union;
  const keepsExtra = preserve && declaration.implements.some((item) => declarations.byName.get(item).preserve);
  const relation = [
    union ? ` extends ${union.name}` : '',
    declaration.implements.length ? ` implements ${declaration.implements.join(', ')}` : '',
  ].join('');
  const parameters = fields.map((field) => (field.required ? `required this.${field.dart}` : `this.${field.dart}`));
  if (preserve) parameters.push('this.extra = const {}');
  const constructor = parameters.length ? `const ${name}({${parameters.join(', ')}})${union ? ' : super()' : ''};` : `const ${name}();`;

  const decoded = fields.map((field) => {
    const source = `map[${dartString(field.wire)}]`;
    const value = decoder(declarations, field.type, source, `${name}.${field.wire}`);
    if (field.required) return `      ${field.dart}: ${value},`;
    const present = `map.containsKey(${dartString(field.wire)})`;
    const wrapped = field.type.nullable || field.type.kind === 'any' ? `Present(${value})` : value;
    return `      ${field.dart}: ${present} ? ${wrapped} : null,`;
  });
  if (preserve) {
    const known = fields.map((field) => {
      const target = preservedEnum(declarations, declaration, field);
      const wire = dartString(field.wire);
      if (!target) return wire;
      const values = target.values.map((value) => dartString(value.wire)).join(', ');
      return `if (const {${values}}.contains(map[${wire}])) ${wire}`;
    });
    if (union) known.push(dartString(union.tag.wire));
    decoded.push(`      extra: unknownFields(map, {${known.join(', ')}}),`);
  }

  const members = fields.map(
    (field) => `${inherited.has(field.dart) ? '  @override\n' : ''}  final ${fieldType(field)} ${field.dart};`,
  );
  if (preserve) members.push(`${keepsExtra ? '  @override\n' : ''}  final Map<String, Object?> extra;`);
  if (union) {
    const tag = union.variants.find((variant) => variant.name === name).wire;
    members.push(`  @override\n  String get ${union.tag.dart} => ${dartString(tag)};`);
  }

  const encoded = preserve ? ['    ...extra,'] : [];
  if (union) encoded.push(`    ${dartString(union.tag.wire)}: ${union.tag.dart},`);
  for (const field of fields) {
    const key = dartString(field.wire);
    const target = preservedEnum(declarations, declaration, field);
    if (field.required) {
      const value = encoder(field.type, field.dart);
      encoded.push(target ? `    if (${field.dart} != ${target.name}.unknown) ${key}: ${value},` : `    ${key}: ${value},`);
    } else if (field.type.nullable || field.type.kind === 'any') {
      encoded.push(`    if (${field.dart} case final present?) ${key}: ${encoder(field.type, 'present.value')},`);
    } else if (target) {
      encoded.push(`    if (${field.dart} case final present? when present != ${target.name}.unknown) ${key}: present.toJson(),`);
    } else if (needsEncoding(field.type)) {
      encoded.push(`    if (${field.dart} case final present?) ${key}: ${encoder(field.type, 'present')},`);
    } else {
      encoded.push(`    ${key}: ?${field.dart},`);
    }
  }

  const factory = fields.length || preserve
    ? `  factory ${name}.fromJson(Object? json) {
    final map = asObject(json, ${dartString(name)});
    return ${name}(
${decoded.join('\n')}
    );
  }`
    : `  factory ${name}.fromJson(Object? json) {
    asObject(json, ${dartString(name)});
    return const ${name}();
  }`;

  return `class ${name}${relation} {
  ${constructor}

${factory}

${members.join('\n')}

${overrides ? '  @override\n' : ''}  Map<String, Object?> toJson() => {
${encoded.join('\n')}
  };
}
`;
};

const emitMultipart = (declaration) => {
  const { name, fields } = declaration;
  if (!fields.every((field) => field.required)) refuse(declaration.location, 'optional multipart part');
  return `class ${name} {
  const ${name}({${fields.map((field) => `required this.${field.dart}`).join(', ')}});

${fields.map((field) => `  final List<int> ${field.dart};`).join('\n')}

  Map<String, List<int>> toParts() => {${fields.map((field) => `${dartString(field.wire)}: ${field.dart}`).join(', ')}};
}
`;
};

const emitUnion = (declaration, usage) => {
  const { name, tag, variants } = declaration;
  const open = usage.response || usage.document;
  const arms = variants.map((variant) => `      ${dartString(variant.wire)} => ${variant.name}.fromJson(map),`);
  if (open) arms.push(`      String() => Unknown${name}(map),`);
  const unknown = open
    ? `
class Unknown${name} extends ${name} {
  const Unknown${name}(this.raw) : super();

  final Map<String, Object?> raw;

  @override
  String get ${tag.dart} => asString(raw[${dartString(tag.wire)}], ${dartString(`${name}.${tag.wire}`)});

  @override
  Map<String, Object?> toJson() => raw;
}
`
    : '';
  return `sealed class ${name} {
  const ${name}();

  factory ${name}.fromJson(Object? json) {
    final map = asObject(json, ${dartString(name)});
    return switch (map[${dartString(tag.wire)}]) {
${arms.join('\n')}
      _ => throw const FormatException(${dartString(`${name} has an unexpected ${tag.wire}`)}),
    };
  }

  String get ${tag.dart};

  Map<String, Object?> toJson();
}
${unknown}`;
};

export const emitDeclaration = (declarations, declaration, usage) => {
  if (declaration.kind === 'enum') return emitEnum(declaration, usage);
  if (declaration.kind === 'union') return emitUnion(declaration, usage);
  if (declaration.multipart) return emitMultipart(declaration);
  return emitObject(declarations, declaration);
};
