import 'dart:async';
import 'dart:io';

import 'package:aboutme/editing/intents.dart';
import 'package:aboutme/repositories/outcome.dart';
import 'package:aboutme/repositories/session_repository.dart';
import 'package:aboutme/repositories/track.dart';
import 'package:aboutme/repositories/track_draft.dart';
import 'package:flutter_test/flutter_test.dart';

import '../support/fake_server.dart';
import '../support/samples.dart';
import '../support/test_accounts.dart';

const _mine = TrackContent(
  date: '2026-03-01',
  kind: TrackKind.note,
  title: 'Tôi',
);

void main() {
  late TestAccounts two;

  setUp(() async {
    two = TestAccounts();
    await two.signIn();
    await two.app.resumes.load();
    two.app.resumes.retain(publicResumeId);
    await two.app.resumes.open(publicResumeId);
    await two.app.pdfs.load(publicResumeId, '4');
    two.server.plan('updateResumePersonalDetails', Fault.offline, times: 99);
    two.app.resumes
        .queueOf(publicResumeId)!
        .edit(const PersonalField('fullName', Presence.of('Riêng tư')));
    unawaited(
      two.app.trackDrafts.keep(newTrackId, _mine, owner: two.app.lease),
    );
    await two.pass(const Duration(seconds: 2));
    expect(two.files, isNotEmpty);
  });

  Future<List<TestAccounts>> killedDuring(Future<Object?> work) async {
    final killed = <TestAccounts>[];
    var isDone = false;
    var isMarked = false;
    unawaited(work.whenComplete(() => isDone = true));
    while (!isDone) {
      await Future<void>.delayed(Duration.zero);
      isMarked = isMarked || two.isMarkedToLeave;
      if (isMarked) killed.add(TestAccounts.killed(two));
    }
    return killed;
  }

  Future<void> expectNothingLeft(TestAccounts next, {String? reason}) async {
    await next.app.start();
    await next.pass();
    expect(next.app.session.status, SessionStatus.signedOut, reason: reason);
    expect(next.files, isEmpty, reason: reason);
    expect(next.vault.tokens, isNull, reason: reason);
  }

  test('a kill at any moment of the sign-out leaves nothing', () async {
    final killed = await killedDuring(two.app.session.signOut());
    expect(killed, isNotEmpty);
    for (final (step, next) in killed.indexed) {
      await expectNothingLeft(next, reason: 'step $step');
    }
    expect(two.files, isEmpty);
  });

  test('a kill while the server is told leaves nothing', () async {
    final gate = two.server.hold('postAuthLogout');
    final leaving = two.app.session.signOut();
    await two.pass();
    await expectNothingLeft(TestAccounts.killed(two));
    gate.complete();
    await leaving;
  });

  test('the start screen waits until the data is gone', () async {
    final left = <List<String>>[];
    two.app.session.addListener(() {
      if (two.app.session.status == SessionStatus.signedOut) {
        left.add(two.files);
      }
    });
    await two.app.session.signOut();
    expect(left, [isEmpty]);
  });

  group('deleting the account', () {
    Future<Outcome<void>> delete() =>
        two.app.session.end(two.app.accounts.deleteAccount, isDeletion: true);

    test('a kill at any moment leaves nothing', () async {
      final killed = await killedDuring(delete());
      expect(killed, isNotEmpty);
      for (final (step, next) in killed.indexed) {
        await expectNothingLeft(next, reason: 'step $step');
      }
      expect(two.app.session.isAccountDeleted, isTrue);
    });

    test('a refusal keeps everything, also after a restart', () async {
      two.server.account.needsReauth = true;
      expect(await delete(), isA<Failed<void>>());
      expect(two.app.session.status, SessionStatus.signedIn);
      final next = TestAccounts.killed(two);
      await next.app.start();
      await next.pass();
      expect(next.app.session.status, SessionStatus.signedIn);
      expect(next.files, isNotEmpty);
    });

    test('a lost answer removes the data once the session is gone', () async {
      two.server.plan('deleteAccount', Fault.lostResponse);
      expect(await delete(), isA<Failed<void>>());
      expect(two.app.session.status, SessionStatus.signedIn);
      expect(two.files, isNotEmpty);
      final next = TestAccounts.killed(two);
      await next.app.start();
      await next.pass();
      expect(next.app.session.status, SessionStatus.signedOut);
      expect(next.files, isEmpty);
    });

    test('a lost answer costs nothing while the account lives', () async {
      two.server.plan('deleteAccount', Fault.offline);
      expect(await delete(), isA<Failed<void>>());
      two.server.account.expireAccess();
      await two.app.accounts.loadProfile();
      two.server.account.endSession();
      await two.app.accounts.loadProfile();
      await two.pass();
      expect(two.app.session.status, SessionStatus.lost);
      expect(two.files, isNotEmpty);
    });
  });

  test('data that could not be removed is removed at the next start', () async {
    final journals = Directory('${two.root.path}/support/aboutme/journals');
    final locked = Directory('${journals.path}/locked')..createSync();
    File('${locked.path}/text.json').writeAsStringSync('{}');
    Process.runSync('chmod', ['500', locked.path]);
    addTearDown(() => Process.runSync('chmod', ['700', locked.path]));
    await two.app.session.signOut();
    expect(two.app.session.status, SessionStatus.signedOut);
    expect(two.files.where((path) => !path.contains('locked')), [
      '/support/aboutme/signed-out',
    ]);
    Process.runSync('chmod', ['700', locked.path]);
    await expectNothingLeft(TestAccounts.killed(two));
  });

  test('an account taken over leaves nothing of the last', () async {
    two.server.account.endSession();
    await two.app.accounts.loadProfile();
    await two.pass();
    expect(two.app.session.status, SessionStatus.lost);
    two.becomeOther();
    expect(
      await two.app.session.signIn(language: 'vi'),
      SignInOutcome.otherAccount,
    );
    final killed = await killedDuring(two.app.session.acceptOtherAccount());
    expect(killed, isNotEmpty);
    for (final (step, next) in killed.indexed) {
      if (!next.isMarkedToLeave) break;
      await expectNothingLeft(next, reason: 'step $step');
    }
    expect(two.app.session.accountId, otherAccountId);
    for (final path in two.files) {
      final text = File('${two.root.path}$path').readAsStringSync();
      expect(text, isNot(contains(publicResumeId)), reason: path);
    }
  });

  test('a form of the last account writes no draft into the next', () async {
    final drafts = two.app.trackDrafts;
    final last = drafts.owner;
    two.becomeOther();
    await two.app.session.signOut();
    await two.app.session.signIn(language: 'vi');
    await two.pass();
    unawaited(drafts.keep(newTrackId, _mine, owner: last));
    await two.pass();
    expect(drafts.all, isEmpty);
    expect(two.files.where((path) => path.contains('track-drafts')), isEmpty);
  });
}
