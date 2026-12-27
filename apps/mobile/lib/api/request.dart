import 'dart:convert';
import 'dart:typed_data';

import 'operation.dart';

const Duration readTimeout = Duration(seconds: 20);
const Duration writeTimeout = Duration(seconds: 30);
const Duration documentTimeout = Duration(seconds: 60);

class ApiFile {
  const ApiFile({
    required this.field,
    required this.bytes,
    required this.fileName,
    required this.mediaType,
  });

  final String field;
  final Uint8List bytes;
  final String fileName;
  final String mediaType;
}

class ApiRequest {
  const ApiRequest(
    this.operation, {
    this.path = const {},
    this.query = const {},
    this.body,
    this.file,
    this.ifMatch,
    this.ifNoneMatch,
    this.idempotencyKey,
    this.timeout = readTimeout,
  });

  factory ApiRequest.json(
    ApiOperation operation, {
    required Object? body,
    Map<String, String> path = const {},
    String? ifMatch,
    String? idempotencyKey,
  }) => ApiRequest(
    operation,
    path: path,
    body: jsonEncode(body),
    ifMatch: ifMatch,
    idempotencyKey: idempotencyKey,
    timeout: writeTimeout,
  );

  final ApiOperation operation;
  final Map<String, String> path;
  final Map<String, String> query;
  final String? body;
  final ApiFile? file;
  final String? ifMatch;
  final String? ifNoneMatch;
  final String? idempotencyKey;
  final Duration timeout;
}

class ApiResponse {
  const ApiResponse({
    required this.status,
    required this.headers,
    required this.bytes,
    required this.isSuccess,
  });

  final int status;
  final Map<String, String> headers;
  final Uint8List bytes;
  final bool isSuccess;

  String? get etag => headers['etag'];

  Object? get json => bytes.isEmpty ? null : jsonDecode(utf8.decode(bytes));
}

class ApiTransportException implements Exception {
  const ApiTransportException([this.retryAfter]);

  final Duration? retryAfter;
}
