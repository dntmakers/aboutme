import 'dart:async';
import 'dart:io';

import 'package:aboutme/api/client_info.dart';
import 'package:aboutme/api/connection.dart';
import 'package:aboutme/api/operation.dart';
import 'package:aboutme/api/request.dart';
import 'package:aboutme/api/transport.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/io_client.dart';

import '../support/operations.dart';

const _info = ClientInfo(
  version: '0.1.0',
  build: 7,
  platform: AppPlatform.ios,
  systemVersion: 'iOS 17.4',
);

const _short = ApiRequest(
  ApiOperation.getCapabilities,
  timeout: Duration(milliseconds: 200),
);

void main() {
  late ServerSocket server;
  late Completer<Object?> closed;
  final received = <int>[];

  setUpAll(() => HttpOverrides.global = null);

  setUp(() async {
    received.clear();
    closed = Completer();
    server = await ServerSocket.bind(InternetAddress.loopbackIPv4, 0);
    server.listen((socket) {
      void end([Object? error]) {
        if (!closed.isCompleted) closed.complete(error);
        socket.destroy();
      }

      socket.listen(received.addAll, onDone: end, onError: end);
    });
  });

  tearDown(() => server.close());

  ApiTransport transportOf(http.Client client) => ApiTransport(
    endpoint: ServerEndpoint('http://127.0.0.1:${server.port}'),
    info: _info,
    operations: testOperations,
    schemaVersion: 6,
    client: client,
  );

  test('a request without an answer closes its connection', () async {
    final client = http.Client();
    addTearDown(client.close);
    await expectLater(
      transportOf(client).send(_short),
      throwsA(isA<ApiTransportException>()),
    );
    expect(received, isNotEmpty);
    await closed.future.timeout(const Duration(seconds: 2));
  });

  test('unsent bytes are dropped with the connection', () async {
    final client = openClient();
    addTearDown(client.close);
    await expectLater(
      transportOf(client).send(_short),
      throwsA(isA<ApiTransportException>()),
    );
    final end = await closed.future.timeout(const Duration(seconds: 2));
    expect(end, isA<SocketException>());
  });

  test('a request that timed out while connecting is never sent', () async {
    final inner = HttpClient()
      ..connectionFactory = (address, _, _) async {
        await Future<void>.delayed(const Duration(milliseconds: 500));
        return Socket.startConnect(address.host, address.port);
      };
    final client = IOClient(inner);
    addTearDown(client.close);
    await expectLater(
      transportOf(client).send(_short),
      throwsA(isA<ApiTransportException>()),
    );
    await Future<void>.delayed(const Duration(milliseconds: 800));
    expect(received, isEmpty);
  });
}
