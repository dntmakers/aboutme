import 'json.dart';

final RegExp _decimal = RegExp(r'^[1-9][0-9]*$');
final RegExp _etag = RegExp(r'^"r([1-9][0-9]*)"$');
const String _maximum = '9223372036854775807';

String parseRevision(Object? value) {
  if (value is! String || !_decimal.hasMatch(value)) {
    throw const JsonShapeException('invalid revision');
  }
  if (value.length > _maximum.length ||
      (value.length == _maximum.length && value.compareTo(_maximum) > 0)) {
    throw const JsonShapeException('revision out of range');
  }
  return value;
}

String revisionTag(String revision) => '"r$revision"';

String parseRevisionTag(String? value) {
  final match = value == null ? null : _etag.firstMatch(value);
  if (match == null) throw const JsonShapeException('invalid revision tag');
  return parseRevision(match.group(1));
}

int compareRevision(String left, String right) {
  if (left.length != right.length) return left.length < right.length ? -1 : 1;
  return left.compareTo(right).sign;
}
