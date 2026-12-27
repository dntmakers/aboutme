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

class SessionToken {
  const SessionToken({required this.value, required this.sessionId});

  final String value;
  final String sessionId;
}

abstract interface class TokenSource {
  Future<SessionToken?> accessToken();

  Future<SessionToken?> tokenAfterRefusal(SessionToken refused);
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
  final Map<ApiOperation, String> _refusedFresh = {};

  TokenSource? tokens;

  Stream<bool> get reached => _reached.stream;

  Future<ApiResponse> sendAs(ApiRequest request, String token) async =>
      _read(await _exchange(request, token));

  Future<ApiResponse> send(ApiRequest request) async =>
      _read(await _exchangeInSession(request));

  Future<Stream<List<int>>?> open(ApiRequest request) async {
    final exchange = await _exchangeInSession(request);
    if (exchange.isSuccess) return exchange.response.stream;
    await _read(exchange);
    return null;
  }

  void close() {
    _client.close();
    unawaited(_reached.close());
  }

  Future<_Exchange> _exchangeInSession(ApiRequest request) async {
    final operation = request.operation;
    if (!operations.shape(operation).needsSession) {
      return _exchange(request, null);
    }
    final token = await tokens?.accessToken();
    if (token == null) throw const NoSessionException();
    final first = await _exchange(request, token.value);
    if (!first.isRefused || _refusedFresh[operation] == token.value) {
      return first;
    }
    await _read(first);
    final next = await tokens?.tokenAfterRefusal(token);
    if (next == null || next.sessionId != token.sessionId) {
      throw await tokens?.accessToken() == null
          ? const NoSessionException()
          : const ApiTransportException();
    }
    final second = await _exchange(request, next.value);
    if (second.isRefused) _refusedFresh[operation] = next.value;
    return second;
  }

  Future<_Exchange> _exchange(ApiRequest request, String? token) async {
    final shape = operations.shape(request.operation);
    final message = _Message(
      shape.method,
      endpoint.api(shape.resolve(request.path), request.query),
    )..followRedirects = false;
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
      return _Exchange(
        message: message,
        response: response,
        timeout: request.timeout,
        isSuccess: shape.successStatuses.contains(response.statusCode),
      );
    } on Object catch (error) {
      message.abandon();
      if (error is ArgumentError) rethrow;
      _mark(reached: false);
      throw const ApiTransportException();
    }
  }

  Future<ApiResponse> _read(_Exchange exchange) async {
    final response = exchange.response;
    final bytes = BytesBuilder(copy: false);
    try {
      await response.stream.timeout(exchange.timeout).forEach((chunk) {
        bytes.add(chunk);
        if (bytes.length > _maxResponseBytes) {
          throw const ApiTransportException();
        }
      });
    } on Object {
      exchange.message.abandon();
      _mark(reached: false);
      throw const ApiTransportException();
    }
    return ApiResponse(
      status: response.statusCode,
      headers: response.headers,
      bytes: bytes.takeBytes(),
      isSuccess: exchange.isSuccess,
    );
  }

  void _mark({required bool reached}) {
    if (!_reached.isClosed) _reached.add(reached);
  }
}

class _Exchange {
  const _Exchange({
    required this.message,
    required this.response,
    required this.timeout,
    required this.isSuccess,
  });

  final _Message message;
  final http.StreamedResponse response;
  final Duration timeout;
  final bool isSuccess;

  bool get isRefused => response.statusCode == HttpStatus.unauthorized;
}

class _Message extends http.Request with http.Abortable {
  _Message(super.method, super.url);

  final Completer<void> _abandoned = Completer();

  @override
  Future<void> get abortTrigger => _abandoned.future;

  void abandon() {
    if (!_abandoned.isCompleted) _abandoned.complete();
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
