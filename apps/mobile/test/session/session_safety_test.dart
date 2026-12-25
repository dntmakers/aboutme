import 'dart:async';

import 'package:aboutme/api/request.dart';
import 'package:aboutme/api/transport.dart';
import 'package:aboutme/session/session_manager.dart';
import 'package:flutter_test/flutter_test.dart';

import '../support/fake_server.dart';
import '../support/held_clock.dart';
import '../support/hurried.dart';
import '../support/samples.dart';
import '../support/test_session.dart';

void main() {
  late TestSession app;

  setUp(() => app = TestSession());

  test('a refresh that timed out never lands after its repeat', () async {
    await app.signIn();
    app
      ..expire()
      ..server.plan('refreshNativeSession', Fault.overtaken);
    expect(await hurried(app.statusOf), 200);
    app.server.deliverOvertaken();
    expect(await app.statusOf(), 200);
    expect(app.manager.state, isA<SignedIn>());
  });

  group('a session ends', () {
    setUp(() => app.signIn());

    test('only when the server says so', () async {
      app.server.plan('getMe', Reply.error(401, 'session_required'), times: 2);
      expect(await app.statusOf(), 401);
      expect(app.manager.state, isA<SignedIn>());
      expect(app.vault.tokens, isNotNull);
      expect(await app.statusOf(), 200);
    });

    test(
      'when the server refuses the current pair, as at its last one',
      () async {
        app
          ..expire()
          ..server.plan(
            'refreshNativeSession',
            Reply.error(401, 'native_session_ended'),
          );
        await expectLater(app.statusOf(), throwsA(isA<NoSessionException>()));
        expect(app.manager.state, isA<SessionLost>());
        expect(app.vault.tokens, isNull);
        expect(app.server.count('refreshNativeSession'), 1);
        await app.signIn();
        expect(await app.statusOf(), 200);
      },
    );

    test('not when a refresh is refused for another reason', () async {
      app
        ..expire()
        ..server.plan(
          'refreshNativeSession',
          Reply.error(401, 'session_required'),
        );
      await expectLater(app.statusOf(), throwsA(isA<ApiTransportException>()));
      expect(app.manager.state, isA<SignedIn>());
      expect(app.vault.tokens, isNotNull);
      expect(await app.statusOf(), 200);
    });
  });

  group('a request of one account', () {
    Future<void> takeOver() async {
      app
        ..marker.account = accountId
        ..server.account.userId = otherAccountId;
      await app.signIn();
      await app.manager.acceptOffered();
      app.server.calls.clear();
    }

    test('is never repeated with the token of the next', () async {
      await app.signIn();
      app.server.account.expireAccess();
      final gate = app.server.hold('getMe');
      final request = app.statusOf().then<Object>(
        (status) => status,
        onError: (Object error) => error,
      );
      await Future<void>.delayed(Duration.zero);
      await takeOver();
      gate.complete();
      expect(await request, isNot(200));
      expect(app.server.count('getMe'), 0);
      expect(app.manager.accountId, otherAccountId);
    });

    test('that waited for a refresh is not sent for the next', () async {
      await app.signIn();
      app.expire();
      final gate = app.server.hold('refreshNativeSession');
      final request = app.statusOf().then<Object>(
        (status) => status,
        onError: (Object error) => error,
      );
      await Future<void>.delayed(Duration.zero);
      await takeOver();
      gate.complete();
      expect(await request, isNot(200));
      expect(app.server.count('getMe'), 0);
    });
  });

  group('a stored sign-in that cannot be deleted', () {
    test('is reported, and not used by the next start', () async {
      await app.signIn();
      app.vault.isStuck = true;
      await app.manager.signOut();
      expect(app.manager.keepsTokens, isTrue);
      expect(app.manager.state, isA<SignedOut>());
      final next = app.newManager();
      await next.restore();
      expect(next.state, isA<SignedOut>());
      expect(next.accountId, isNull);

      app.vault.isStuck = false;
      final later = app.newManager();
      await later.restore();
      expect(later.state, isA<SignedOut>());
      expect(app.vault.tokens, isNull);
      expect(later.keepsTokens, isFalse);
    });

    test('does not stop a new sign-in', () async {
      await app.signIn();
      app.vault.isStuck = true;
      await app.manager.signOut();
      app.vault.isStuck = false;
      await app.signIn();
      final next = app.newManager();
      await next.restore();
      expect(next.state, isA<SignedIn>());
    });
  });

  test('signing out takes eight seconds at most', () async {
    await app.signIn();
    app.expire();
    final clock = HeldClock();
    final gate = app.server.hold('refreshNativeSession');
    bool? reached;
    clock.run(
      () => unawaited(app.manager.signOut().then((value) => reached = value)),
    );
    await clock.elapse(const Duration(seconds: 8));
    expect(reached, isFalse);
    expect(app.manager.state, isA<SignedOut>());
    expect(app.vault.tokens, isNull);
    gate.complete();
    await clock.elapse(const Duration(seconds: 30));
    expect(app.vault.tokens, isNull);
    expect(app.manager.state, isA<SignedOut>());
  });

  test('a busy refresh is not repeated before the server allows it', () async {
    await app.signIn();
    app
      ..expire()
      ..server.plan(
        'refreshNativeSession',
        Reply.error(429, 'rate_limited', retryAfter: 40),
      );
    await expectLater(app.statusOf(), throwsA(isA<ApiTransportException>()));
    expect(app.server.count('refreshNativeSession'), 1);
    app.now = app.now.add(const Duration(seconds: 39));
    await expectLater(app.statusOf(), throwsA(isA<ApiTransportException>()));
    expect(app.server.count('refreshNativeSession'), 1);
    app.now = app.now.add(const Duration(seconds: 2));
    expect(await app.statusOf(), 200);
    expect(app.server.count('refreshNativeSession'), 2);
  });
}
