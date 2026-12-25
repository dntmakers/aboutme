import 'dart:async';
import 'dart:convert';
import 'dart:io';
import 'dart:math';
import 'dart:typed_data';

import 'package:http/http.dart' as http;

import 'client_info.dart';
import 'operation.dart';
import 'request.dart';

const String jsonMediaType = 'application/json';
const int _maxResponseBytes = 32 * 1024 * 1024;

abstract interface class TokenSource {
  Future<String?> accessToken();

  Future<String?> tokenAfterRefusal(String refused);

  Future<void> tokenRefused(String token);
}

class ApiTransport {
  ApiTransport({
    required this.endpoint,
    required this.info,
    required this.operations,
    required this.schemaVersion,
    required this._client,
  });

  final ServerEndpoint endpoint;
  final ClientInfo info;
  final OperationTable operations;
  final int schemaVersion;
  final http.Client _client;
  final StreamController<bool> _reached = StreamController.broadcast();

  TokenSource? tokens;

  Stream<bool> get reached => _reached.stream;

  Future<ApiResponse> sendAs(ApiRequest request, String token) async {
    final shape = operations.shape(request.operation);
    return _read(
      shape,
      await _exchange(shape, request, token),
      request.timeout,
    );
  }

  Future<ApiResponse> send(ApiRequest request) async {
    final shape = operations.shape(request.operation);
    final token = await _token(shape);
    final response = await _exchange(shape, request, token);
    if (response.statusCode != HttpStatus.unauthorized || token == null) {
      return _read(shape, response, request.timeout);
    }
    final refusal = await _read(shape, response, request.timeout);
    final next = await tokens?.tokenAfterRefusal(token);
    if (next == null || next == token) return refusal;
    final answer = await _read(
      shape,
      await _exchange(shape, request, next),
      request.timeout,
    );
    if (answer.status == HttpStatus.unauthorized) {
      await tokens?.tokenRefused(next);
    }
    return answer;
  }

  Future<Stream<List<int>>?> open(ApiRequest request) async {
    final shape = operations.shape(request.operation);
    final token = await _token(shape);
    final response = await _exchange(shape, request, token);
    if (shape.successStatuses.contains(response.statusCode)) {
      return response.stream;
    }
    await response.stream.drain<void>();
    if (response.statusCode == HttpStatus.unauthorized && token != null) {
      await tokens?.tokenAfterRefusal(token);
    }
    return null;
  }

  void close() {
    _client.close();
    unawaited(_reached.close());
  }

  Future<String?> _token(OperationShape shape) async {
    if (!shape.needsSession) return null;
    final token = await tokens?.accessToken();
    if (token == null) throw const NoSessionException();
    return token;
  }

  Future<http.StreamedResponse> _exchange(
    OperationShape shape,
    ApiRequest request,
    String? token,
  ) async {
    final message =
        http.Request(
            shape.method,
            endpoint.api(shape.resolve(request.path), request.query),
          )
          ..followRedirects = false
          ..persistentConnection = true;
    message.headers.addAll({
      'accept': '*/*',
      'user-agent': info.userAgent,
      'x-resume-schema-version': '$schemaVersion',
      if (token != null) 'authorization': 'Bearer $token',
      'if-match': ?request.ifMatch,
      'if-none-match': ?request.ifNoneMatch,
      'idempotency-key': ?request.idempotencyKey,
    });
    final file = request.file;
    final body = request.body;
    if (file != null) {
      final boundary = _boundary();
      message.headers['content-type'] =
          'multipart/form-data; boundary=$boundary';
      message.bodyBytes = _multipart(boundary, file);
    } else if (body != null) {
      message.headers['content-type'] = shape.requestMediaType ?? jsonMediaType;
      message.bodyBytes = utf8.encode(body);
    }
    try {
      final response = await _client.send(message).timeout(request.timeout);
      _mark(reached: true);
      return response;
    } on Object catch (error) {
      if (error is ArgumentError) rethrow;
      _mark(reached: false);
      throw const ApiTransportException();
    }
  }

  Future<ApiResponse> _read(
    OperationShape shape,
    http.StreamedResponse response,
    Duration timeout,
  ) async {
    final bytes = BytesBuilder(copy: false);
    try {
      await response.stream.timeout(timeout).forEach((chunk) {
        bytes.add(chunk);
        if (bytes.length > _maxResponseBytes) {
          throw const ApiTransportException();
        }
      });
    } on Object {
      _mark(reached: false);
      throw const ApiTransportException();
    }
    return ApiResponse(
      status: response.statusCode,
      headers: response.headers,
      bytes: bytes.takeBytes(),
      isSuccess: shape.successStatuses.contains(response.statusCode),
    );
  }

  void _mark({required bool reached}) {
    if (!_reached.isClosed) _reached.add(reached);
  }
}

class NoSessionException implements Exception {
  const NoSessionException();
}

String _boundary() {
  final random = Random.secure();
  return [
    'aboutme-',
    for (var index = 0; index < 24; index += 1)
      random.nextInt(16).toRadixString(16),
  ].join();
}

Uint8List _multipart(String boundary, ApiFile file) {
  final output = BytesBuilder(copy: false)
    ..add(
      utf8.encode(
        '--$boundary\r\n'
        'content-disposition: form-data; name="${file.field}"; '
        'filename="${file.fileName}"\r\n'
        'content-type: ${file.mediaType}\r\n\r\n',
      ),
    )
    ..add(file.bytes)
    ..add(utf8.encode('\r\n--$boundary--\r\n'));
  return output.takeBytes();
}
