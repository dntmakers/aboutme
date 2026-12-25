import 'dart:async';
import 'dart:convert';

import 'package:aboutme/api/client_info.dart';
import 'package:aboutme/api/error.dart';
import 'package:aboutme/api/operation.dart';
import 'package:aboutme/api/request.dart';
import 'package:aboutme/api/server_events.dart';
import 'package:aboutme/api/transport.dart';
import 'package:aboutme/app/operations.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';

import '../support/operations.dart';

const info = ClientInfo(
  version: '0.1.0',
  build: 7,
  platform: AppPlatform.ios,
  systemVersion: 'iOS 17.4',
);

class _Tokens implements TokenSource {
  _Tokens(this.current, [this.next, this.nextSession = 'one']);

  String? current;
  final String? next;
  final String nextSession;
  int refusals = 0;

  @override
  Future<SessionToken?> accessToken() async => _token(current, 'one');

  @override
  Future<SessionToken?> tokenAfterRefusal(SessionToken refused) async {
    refusals += 1;
    current = next;
    return _token(next, nextSession);
  }

  static SessionToken? _token(String? value, String sessionId) =>
      value == null ? null : SessionToken(value: value, sessionId: sessionId);
}

ApiTransport _transport(MockClientHandler answer, {TokenSource? tokens}) =>
    ApiTransport(
      endpoint: ServerEndpoint('https://aboutme.vn'),
      info: info,
      operations: testOperations,
      schemaVersion: 6,
      client: MockClient(answer),
    )..tokens = tokens;

void main() {
  test('every operation the app names has a shape', () {
    for (final operation in ApiOperation.values) {
      expect(testOperations.offers(operation), isTrue, reason: operation.name);
    }
  });

  test('operations without a generated client fail as unwired', () {
    expect(
      () => shippingOperations.shape(ApiOperation.getMe),
      throwsA(isA<UnwiredOperation>()),
    );
    expect(shippingOperations.offers(ApiOperation.listTrackEntries), isTrue);
    expect(
      shippingOperations.offers(ApiOperation.acceptResumeProposal),
      isTrue,
    );
  }, skip: shippingOperations.offers(ApiOperation.getMe));

  group('a request', () {
    test(
      'carries the bearer token, the schema version and the client name',
      () async {
        late http.Request seen;
        final transport = _transport((request) async {
          seen = request;
          return http.Response('{}', 200);
        }, tokens: _Tokens('amna_x'));
        await transport.send(
          ApiRequest.json(
            ApiOperation.updateResumeMetadata,
            path: const {'id': 'a/b'},
            body: const {'title': 'Kỹ sư'},
            ifMatch: '"r4"',
            idempotencyKey: 'key',
          ),
        );
        expect(seen.url.toString(), 'https://aboutme.vn/api/v1/resumes/a%2Fb');
        expect(seen.method, 'PATCH');
        expect(seen.headers['authorization'], 'Bearer amna_x');
        expect(seen.headers['x-resume-schema-version'], '6');
        expect(seen.headers['if-match'], '"r4"');
        expect(seen.headers['idempotency-key'], 'key');
        expect(
          seen.headers['user-agent'],
          'aboutme-app/0.1.0 (7; ios; iOS 17.4)',
        );
        expect(seen.headers.keys, isNot(contains('cookie')));
        expect(seen.followRedirects, isFalse);
        expect(utf8.decode(seen.bodyBytes), '{"title":"Kỹ sư"}');
      },
    );

    test('for an open operation carries no token', () async {
      late http.Request seen;
      final transport = _transport((request) async {
        seen = request;
        return http.Response('{}', 200);
      }, tokens: _Tokens('amna_x'));
      await transport.send(const ApiRequest(ApiOperation.getCapabilities));
      expect(seen.headers.keys, isNot(contains('authorization')));
    });

    test('without a session is not sent', () async {
      var calls = 0;
      final transport = _transport((_) async {
        calls += 1;
        return http.Response('{}', 200);
      }, tokens: _Tokens(null));
      await expectLater(
        transport.send(const ApiRequest(ApiOperation.getMe)),
        throwsA(isA<NoSessionException>()),
      );
      expect(calls, 0);
    });

    test('is sent once more with a new token after a refusal', () async {
      final seen = <String?>[];
      final tokens = _Tokens('amna_old', 'amna_new');
      final transport = _transport((request) async {
        seen.add(request.headers['authorization']);
        return http.Response('{}', seen.length == 1 ? 401 : 200);
      }, tokens: tokens);
      final response = await transport.send(
        const ApiRequest(ApiOperation.getMe),
      );
      expect(response.isSuccess, isTrue);
      expect(seen, ['Bearer amna_old', 'Bearer amna_new']);
    });

    test('refused with a new token as well fails alone', () async {
      final tokens = _Tokens('amna_old', 'amna_new');
      var calls = 0;
      final transport = _transport((_) async {
        calls += 1;
        return http.Response('{}', 401);
      }, tokens: tokens);
      const request = ApiRequest(ApiOperation.getMe);
      expect((await transport.send(request)).status, 401);
      expect((calls, tokens.refusals), (2, 1));

      tokens.current = 'amna_new';
      expect((await transport.send(request)).status, 401);
      expect((calls, tokens.refusals), (3, 1));
    });

    test('is not repeated when the session is over', () async {
      var calls = 0;
      final transport = _transport((_) async {
        calls += 1;
        return http.Response('{}', 401);
      }, tokens: _Tokens('amna_old'));
      await expectLater(
        transport.send(const ApiRequest(ApiOperation.getMe)),
        throwsA(isA<NoSessionException>()),
      );
      expect(calls, 1);
    });

    test('is not repeated with a token of another session', () async {
      var calls = 0;
      final transport = _transport((_) async {
        calls += 1;
        return http.Response('{}', 401);
      }, tokens: _Tokens('amna_old', 'amna_new', 'two'));
      await expectLater(
        transport.send(const ApiRequest(ApiOperation.getMe)),
        throwsA(isA<ApiTransportException>()),
      );
      expect(calls, 1);
    });
  });

  test(
    'a lost connection names no cause and marks the server unreachable',
    () async {
      final transport = _transport(
        (_) async => throw http.ClientException('private address 10.0.0.1'),
      );
      final reached = transport.reached.first;
      await expectLater(
        transport.send(const ApiRequest(ApiOperation.getCapabilities)),
        throwsA(isA<ApiTransportException>()),
      );
      expect(await reached, isFalse);
    },
  );

  test('only https origins, or this machine, are servers', () {
    for (final origin in [
      'http://aboutme.vn',
      'https://aboutme.vn/x',
      'https://a@aboutme.vn',
      'https://aboutme.vn?a=1',
    ]) {
      expect(() => ServerEndpoint(origin), throwsArgumentError);
    }
    expect(ServerEndpoint('http://127.0.0.1:8080').origin.port, 8080);
  });

  test('a failure keeps its code, its issues and a bounded wait', () {
    final failure = ApiFailure.of(
      ApiResponse(
        status: 429,
        headers: const {'retry-after': '999999'},
        bytes: utf8.encode(
          jsonEncode({
            'error': {
              'code': 'rate_limited',
              'message': 'x',
              'details': {
                'issues': [
                  {'path': '/a', 'code': 'too_long'},
                  {'path': 4},
                ],
              },
            },
          }),
        ),
        isSuccess: false,
      ),
    );
    expect(failure.code, 'rate_limited');
    expect(failure.isBusy, isTrue);
    expect(failure.issues.single.path, '/a');
    expect(failure.retryAfter, const Duration(hours: 1));
  });

  group('the event stream', () {
    Future<List<ServerEvent>> read(List<String> chunks) => parseServerEvents(
      Stream.fromIterable([for (final chunk in chunks) utf8.encode(chunk)]),
    ).toList();

    test('joins frames split across chunks', () async {
      final events = await read([
        ': note\n\nevent: rev',
        'ision\ndata: {"version":1,\n',
        'data: "resume_id":"a"}\n\nevent: heartbeat\ndata: {}\n\n',
      ]);
      expect(events.map((event) => event.name), ['revision', 'heartbeat']);
      expect(jsonDecode(events.first.data), {'version': 1, 'resume_id': 'a'});
    });

    test('drops a frame without its end', () async {
      expect(await read(['event: revision\ndata: {}\n']), isEmpty);
    });

    test('refuses an endless frame', () {
      expect(read(['data: ${'a' * 20000}\n\n']), throwsFormatException);
    });
  });
}
