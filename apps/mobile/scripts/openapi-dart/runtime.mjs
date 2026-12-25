export const jsonLibrary = `class Present<T> {
  const Present(this.value);

  final T value;
}

Map<String, Object?> asObject(Object? json, String context) {
  if (json is Map<String, Object?>) return json;
  if (json is Map && json.keys.every((key) => key is String)) {
    return json.cast<String, Object?>();
  }
  throw FormatException('$context is not an object');
}

String asString(Object? json, String context) {
  if (json is String) return json;
  throw FormatException('$context is not a string');
}

int asInt(Object? json, String context) {
  if (json is int) return json;
  throw FormatException('$context is not an integer');
}

num asNum(Object? json, String context) {
  if (json is num) return json;
  throw FormatException('$context is not a number');
}

bool asBool(Object? json, String context) {
  if (json is bool) return json;
  throw FormatException('$context is not a boolean');
}

List<int> asBytes(Object? json, String context) {
  if (json is List<int>) return json;
  throw FormatException('$context is not bytes');
}

List<T> asList<T>(Object? json, String context, T Function(Object?) decode) {
  if (json is List) return List<T>.unmodifiable(json.map(decode));
  throw FormatException('$context is not a list');
}

Map<String, T> asMap<T>(
  Object? json,
  String context,
  T Function(Object?) decode,
) => Map<String, T>.unmodifiable(
  asObject(json, context).map((key, value) => MapEntry(key, decode(value))),
);

Map<String, Object?> unknownFields(
  Map<String, Object?> json,
  Set<String> known,
) => Map<String, Object?>.unmodifiable({
  for (final entry in json.entries)
    if (!known.contains(entry.key)) entry.key: entry.value,
});
`;

export const operationTypes = `enum ApiMethod {
  get('GET'),
  head('HEAD'),
  post('POST'),
  put('PUT'),
  patch('PATCH'),
  delete('DELETE'),
  options('OPTIONS'),
  trace('TRACE');

  const ApiMethod(this.wire);

  final String wire;
}

enum ApiAuth { none, nativeBearer }

enum ApiParameterLocation { path, query, header }

class ApiParameter {
  const ApiParameter(this.name, this.location, {required this.required});

  final String name;
  final ApiParameterLocation location;
  final bool required;
}

class Operation<B, R> {
  const Operation({
    required this.id,
    required this.method,
    required this.path,
    required this.auth,
    required this.parameters,
    required this.successStatuses,
    required this.responseMediaTypes,
    this.requestMediaType,
    this.encodeRequest,
    this.decodeResponse,
  });

  final String id;
  final ApiMethod method;
  final String path;
  final ApiAuth auth;
  final List<ApiParameter> parameters;
  final List<int> successStatuses;
  final List<String> responseMediaTypes;
  final String? requestMediaType;
  final Object? Function(B)? encodeRequest;
  final R Function(Object?)? decodeResponse;

  String resolvePath(Map<String, String> values) => path.replaceAllMapped(
    RegExp(r'\\{([^}]+)\\}'),
    (match) => Uri.encodeComponent(
      values[match[1]] ?? (throw ArgumentError('missing \${match[1]}')),
    ),
  );
}
`;
