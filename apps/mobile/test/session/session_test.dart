import 'dart:async';
import 'dart:convert';

import 'package:aboutme/api/client_info.dart';
import 'package:aboutme/api/operation.dart';
import 'package:aboutme/api/request.dart';
import 'package:aboutme/api/transport.dart';
import 'package:aboutme/session/native_auth.dart';
import 'package:aboutme/session/pkce.dart';
import 'package:aboutme/session/session_manager.dart';
import 'package:aboutme/session/system_browser.dart';
import 'package:aboutme/session/tokens.dart';
import 'package:flutter_test/flutter_test.dart';

import '../support/fake_server.dart';
import '../support/memory.dart';
import '../support/operations.dart';
import '../support/samples.dart';

const _exchanged = ApiRequest(ApiOperation.getMe);

void main() {
  late FakeServer server;
  late FakeBrowser browser;
  late MemoryVault vault;
  late MemoryMarker marker;
  late DateTime now;
  late ApiTransport transport;
  late SessionManager manager;

  SessionManager newManager() => SessionManager(
    vault: vault,
    marker: marker,
    auth: NativeAuth(
      transport: transport,
      browser: browser,
      redirect: Uri.parse('https://aboutme.vn/oauth/native/callback'),
      now: () => now,
    ),
    transport: transport,
    now: () => now,
  );

  setUp(() {
    server = FakeServer();
    browser = FakeBrowser(server);
    vault = MemoryVault();
    marker = MemoryMarker();
    now = DateTime.now();
    transport = ApiTransport(
      endpoint: ServerEndpoint('https://aboutme.vn'),
      info: const ClientInfo(
        version: '0.1.0',
        build: 1,
        platform: AppPlatform.android,
        systemVersion: 'Android 15',
      ),
      operations: testOperations,
      schemaVersion: 6,
      client: server,
    );
    manager = newManager();
  });

  Future<int> statusOfMe() async => (await transport.send(_exchanged)).status;

  test('PKCE values are 32 bytes, and match the published example', () {
    expect(base64Url.decode('${randomToken()}='), hasLength(32));
    expect({for (var i = 0; i < 20; i += 1) randomToken()}, hasLength(20));
    expect(
      challengeOf('dBjftJeZ4CVP-mB92K27uhbUJU1p1r_wW1gFWFOEjXk'),
      'E9Melhoa2OwvFrEMTJguCHaoeK1t8URWbuGJSstw-cM',
    );
  });

  group('signing in', () {
    test('opens the page with the contract parameters', () async {
      await manager.signIn(language: 'vi');
      final address = browser.opened.single;
      expect(address.path, '/authorize/app');
      final query = address.queryParameters;
      expect(query.keys, [
        'client_id',
        'redirect_uri',
        'response_type',
        'code_challenge',
        'code_challenge_method',
        'state',
        'platform',
        'purpose',
        'lang',
      ]);
      expect(query['client_id'], 'vn.aboutme.app');
      expect(query['platform'], 'android');
      expect(base64Url.decode('${query['state']}='), hasLength(32));
      expect(base64Url.decode('${query['code_challenge']}='), hasLength(32));
      expect(manager.state, isA<SignedIn>());
      expect(marker.account, accountId);
      expect(await statusOfMe(), 200);
    });

    test('refuses every wrong callback without sending a code', () async {
      final wrong = <String, Uri Function(Uri, Uri)>{
        'state': (_, answer) => answer.replace(
          queryParameters: {...answer.queryParameters, 'state': 'other'},
        ),
        'issuer': (_, answer) => answer.replace(
          queryParameters: {
            ...answer.queryParameters,
            'iss': 'https://example.com',
          },
        ),
        'host': (_, answer) => answer.replace(host: 'example.com'),
        'path': (_, answer) => answer.replace(path: '/other'),
        'code': (_, answer) => answer.replace(
          queryParameters: {...answer.queryParameters, 'code': 'amac_x'},
        ),
        'repeated state': (_, answer) =>
            Uri.parse('$answer&state=${answer.queryParameters['state']}'),
      };
      for (final MapEntry(:key, :value) in wrong.entries) {
        browser.rewrite = value;
        await expectLater(
          manager.signIn(language: 'vi'),
          throwsA(
            isA<AuthException>().having(
              (error) => error.problem,
              key,
              AuthProblem.failed,
            ),
          ),
        );
      }
      expect(server.count('exchangeNativeCode'), 0);
    });

    test('says when the person cancelled', () async {
      browser.problem = const BrowserCancelled();
      await expectLater(
        manager.signIn(language: 'vi'),
        throwsA(
          isA<AuthException>().having(
            (error) => error.problem,
            'problem',
            AuthProblem.cancelled,
          ),
        ),
      );
    });

    test('to another account waits for the person', () async {
      marker.account = otherAccountId;
      final result = await manager.signIn(language: 'vi');
      expect(result.isOtherAccount, isTrue);
      expect(vault.tokens, isNull);
      expect(marker.account, otherAccountId);
      await manager.declineOffered();
      expect(server.count('postAuthLogout'), 1);
      expect(vault.tokens, isNull);

      await manager.signIn(language: 'vi');
      await manager.acceptOffered();
      expect(marker.account, accountId);
      expect(vault.tokens?.userId, accountId);
    });
  });

  group('refreshing', () {
    setUp(() async {
      await manager.signIn(language: 'vi');
    });

    test('happens once for requests that arrive together', () async {
      now = now.add(const Duration(minutes: 15));
      final statuses = await Future.wait([
        for (var index = 0; index < 5; index += 1) statusOfMe(),
      ]);
      expect(statuses, everyElement(200));
      expect(server.count('refreshNativeSession'), 1);
      expect(vault.tokens!.refreshToken, endsWith('2'));
    });

    test('follows a refusal of a token that looked fresh', () async {
      server.account.expireAccess();
      expect(await statusOfMe(), 200);
      expect(server.count('refreshNativeSession'), 1);
    });

    test('repeats the same token when the answer is lost', () async {
      now = now.add(const Duration(minutes: 15));
      server.plan('refreshNativeSession', Fault.lostResponse, times: 3);
      await expectLater(statusOfMe(), throwsA(isA<ApiTransportException>()));
      expect(manager.state, isA<SignedIn>());
      expect(await statusOfMe(), 200);
      final sent = {
        for (final call in server.of('refreshNativeSession'))
          call.body['refreshToken'],
      };
      expect(sent, hasLength(1));
      expect(await statusOfMe(), 200);
    });

    test('stores the new pair before it uses either token', () async {
      now = now.add(const Duration(minutes: 15));
      final hold = vault.hold = Completer<void>();
      final request = statusOfMe();
      await Future<void>.delayed(const Duration(milliseconds: 10));
      expect(server.count('refreshNativeSession'), 1);
      expect(server.count('getMe'), 0);
      hold.complete();
      vault.hold = null;
      expect(await request, 200);
      expect(
        server.of('getMe').single.headers['authorization'],
        'Bearer ${vault.tokens!.accessToken}',
      );
    });

    test('that could not be stored is repeated and never used', () async {
      final held = vault.tokens!.refreshToken;
      now = now.add(const Duration(minutes: 15));
      vault.failures = 1;
      await expectLater(statusOfMe(), throwsA(isA<ApiTransportException>()));
      expect(server.count('getMe'), 0);
      expect(await statusOfMe(), 200);
      expect(
        [
          for (final call in server.of('refreshNativeSession'))
            call.body['refreshToken'],
        ],
        [held, held],
      );
      expect(manager.state, isA<SignedIn>());
    });

    test('never sends a retired token again, also after a restart', () async {
      var current = manager;
      for (var turn = 0; turn < 4; turn += 1) {
        now = now.add(const Duration(minutes: 15));
        final statuses = await Future.wait([statusOfMe(), statusOfMe()]);
        expect(statuses, everyElement(200));
        current = newManager();
        await current.restore();
      }
      final sent = [
        for (final call in server.of('refreshNativeSession'))
          call.body['refreshToken'],
      ];
      expect(sent, hasLength(4));
      expect(sent.toSet(), hasLength(4));
      expect(current.state, isA<SignedIn>());
    });

    test(
      'that the server ends keeps the account for the next sign-in',
      () async {
        server.account.endSession();
        await expectLater(statusOfMe(), throwsA(isA<NoSessionException>()));
        expect(manager.state, isA<SessionLost>());
        expect(vault.tokens, isNull);
        expect(marker.account, accountId);
      },
    );

    test('cannot bring back a session that signed out meanwhile', () async {
      now = now.add(const Duration(minutes: 15));
      final hold = vault.hold = Completer<void>();
      final request = statusOfMe().then<Object>(
        (status) => status,
        onError: (Object error) => error,
      );
      await Future<void>.delayed(const Duration(milliseconds: 10));
      final leaving = manager.forget();
      hold.complete();
      await request;
      await leaving;
      expect(vault.tokens, isNull);
      expect(manager.state, isA<SignedOut>());
    });

    test('reads the clock of the server, not of the phone', () {
      final issued = DateTime.utc(2026, 3, 1, 8);
      final body = {
        'data': {
          'accessToken': 'amna_${'0' * 43}',
          'accessExpiresAt': '2026-03-01T08:05:00Z',
          'refreshToken': 'amnr_${'0' * 43}',
          'sessionId': 's',
          'userId': 'u',
          'sessionExpiresAt': '2026-06-01T08:00:00Z',
        },
      };
      final phone = DateTime.utc(2030);
      final tokens = SessionTokens.fromResponse(body, {
        'date': 'Sun, 01 Mar 2026 08:00:00 GMT',
      }, phone);
      expect(
        tokens.accessExpiresAt.difference(phone),
        const Duration(minutes: 5),
      );
      expect(tokens.isFresh(phone), isTrue);
      expect(tokens.isFresh(issued), isFalse);
      expect('$tokens', isNot(contains('amna_')));
    });
  });

  group('signing out', () {
    test('ends the session here even without a connection', () async {
      await manager.signIn(language: 'vi');
      server.isOffline = true;
      expect(await manager.signOut(), isFalse);
      expect(vault.tokens, isNull);
      expect(marker.account, isNull);
      expect(manager.state, isA<SignedOut>());
    });

    test('tells the server when it can', () async {
      await manager.signIn(language: 'vi');
      expect(await manager.signOut(), isTrue);
      expect(server.count('postAuthLogout'), 1);
    });
  });

  group('a new start', () {
    test('keeps the stored session', () async {
      await manager.signIn(language: 'vi');
      final next = newManager();
      await next.restore();
      expect(next.state, isA<SignedIn>());
      expect(next.accountId, accountId);
    });

    test('with tokens of another account trusts neither', () async {
      await manager.signIn(language: 'vi');
      marker.account = otherAccountId;
      final next = newManager();
      await next.restore();
      expect(next.state, isA<SessionLost>());
      expect(vault.tokens, isNull);
    });
  });

  test('confirming identity uses its own purpose', () async {
    await manager.signIn(language: 'vi');
    await manager.confirmIdentity(language: 'en');
    expect(browser.opened.last.queryParameters['purpose'], 'reauth');
    expect(server.account.reauths, 1);
  });
}
