typedef Json = Map<String, Object?>;

class JsonShapeException implements Exception {
  const JsonShapeException(this.message);

  final String message;

  @override
  String toString() => 'JsonShapeException: $message';
}

Json asJson(Object? value, [String what = 'object']) {
  if (value is Map<String, Object?>) return value;
  if (value is Map) return value.cast<String, Object?>();
  throw JsonShapeException('expected $what');
}

List<Object?> asList(Object? value, [String what = 'list']) {
  if (value is List) return value;
  throw JsonShapeException('expected $what');
}

String readString(Json value, String key) {
  final found = value[key];
  if (found is String) return found;
  throw JsonShapeException('expected text at $key');
}

String? readOptionalString(Json value, String key) {
  final found = value[key];
  if (found == null || found is String) return found as String?;
  throw JsonShapeException('expected optional text at $key');
}

bool readBool(Json value, String key, {bool? fallback}) {
  final found = value[key];
  if (found is bool) return found;
  if (found == null && fallback != null) return fallback;
  throw JsonShapeException('expected a flag at $key');
}

int readInt(Json value, String key) {
  final found = value[key];
  if (found is int) return found;
  throw JsonShapeException('expected a number at $key');
}

DateTime readTime(Json value, String key) {
  final parsed = DateTime.tryParse(readString(value, key));
  if (parsed == null) throw JsonShapeException('expected a time at $key');
  return parsed.toUtc();
}

DateTime? readOptionalTime(Json value, String key) =>
    value[key] == null ? null : readTime(value, key);

List<String> readStrings(Json value, String key) => [
  for (final item in asList(value[key], key))
    item is String ? item : throw JsonShapeException('expected text in $key'),
];

bool jsonEquals(Object? left, Object? right) {
  if (identical(left, right)) return true;
  if (left is Map && right is Map) {
    if (left.length != right.length) return false;
    for (final key in left.keys) {
      if (!right.containsKey(key)) return false;
      if (!jsonEquals(left[key], right[key])) return false;
    }
    return true;
  }
  if (left is List && right is List) {
    if (left.length != right.length) return false;
    for (var index = 0; index < left.length; index += 1) {
      if (!jsonEquals(left[index], right[index])) return false;
    }
    return true;
  }
  return left == right;
}

Object? jsonCopy(Object? value) {
  if (value is Map) {
    return <String, Object?>{
      for (final entry in value.entries)
        entry.key as String: jsonCopy(entry.value),
    };
  }
  if (value is List) return <Object?>[for (final item in value) jsonCopy(item)];
  return value;
}

Json withoutKey(Json value, String key) => {
  for (final entry in value.entries)
    if (entry.key != key) entry.key: entry.value,
};
