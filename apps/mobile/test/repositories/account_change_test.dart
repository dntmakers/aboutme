import 'dart:async';
import 'dart:io';

import 'package:aboutme/document/document_view.dart';
import 'package:aboutme/document/json.dart';
import 'package:aboutme/document/resume.dart';
import 'package:aboutme/editing/intents.dart';
import 'package:aboutme/repositories/outcome.dart';
import 'package:aboutme/repositories/session_repository.dart';
import 'package:aboutme/repositories/track.dart';
import 'package:flutter_test/flutter_test.dart';

import '../support/fake_server.dart';
import '../support/samples.dart';
import '../support/test_accounts.dart';

void main() {
  late TestAccounts two;

  setUp(() => two = TestAccounts());

  const secret = PersonalField('fullName', Presence.of('Tên của người trước'));

  group('an answer that arrives after the sign-out', () {
    Future<Object?> whenLate(
      String operation,
      Future<Object?> Function() ask,
    ) async {
      final gate = two.server.hold(operation);
      final answer = ask();
      await two.pass();
      await two.app.session.signOut();
      await two.pass();
      expect(two.files, isEmpty, reason: operation);
      gate.complete();
      final outcome = await answer;
      await two.pass();
      return outcome;
    }

    setUp(() => two.signIn());

    test('brings back no resume list', () async {
      await whenLate('listResumes', two.app.resumes.load);
      expect(two.app.resumes.summaries, isNull);
      expect(two.files, isEmpty);
    });

    test('brings back no resume', () async {
      final outcome = await whenLate(
        'getResume',
        () => two.app.resumes.open(publicResumeId),
      );
      expect(outcome, isA<Failed<Object?>>());
      expect(two.app.resumes.openQueues, isEmpty);
      expect(two.files, isEmpty);
    });

    test('brings back no created resume', () async {
      final outcome = await whenLate(
        'createResume',
        () => two.app.resumes.create(title: 'CV mới', lng: 'vi'),
      );
      expect(outcome, isA<Failed<Object?>>());
      expect(two.app.resumes.openQueues, isEmpty);
      expect(two.files, isEmpty);
    });

    test('brings back no project', () async {
      await whenLate('listProjects', two.app.projects.load);
      expect(two.app.projects.projects, isNull);
      expect(two.files, isEmpty);
    });

    test('brings back no opened project', () async {
      final outcome = await whenLate(
        'getProject',
        () => two.app.projects.open(firstProjectId),
      );
      expect(outcome, isA<Failed<Object?>>());
      expect(two.app.projects.queueOf(firstProjectId), isNull);
    });

    test('brings back no track entry', () async {
      await whenLate('listTrackEntries', two.app.tracks.load);
      expect(two.app.tracks.entries, isNull);
      expect(two.app.tracks.total, 0);
    });

    test('brings back no profile', () async {
      await whenLate('getMe', two.app.accounts.loadProfile);
      expect(two.app.accounts.profile, isNull);
    });

    test('brings back no PDF', () async {
      final outcome = await whenLate(
        'downloadResumePDF',
        () => two.app.pdfs.load(publicResumeId, '4'),
      );
      expect(outcome, isA<Failed<Object?>>());
      expect(two.app.pdfs.kept(publicResumeId), isNull);
      expect(two.files, isEmpty);
    });

    test('brings back no photo', () async {
      await whenLate(
        'getResumePhoto',
        () => two.app.photos.read(publicResumeId, 'photo-1'),
      );
      expect(two.app.photos.kept(publicResumeId, 'photo-1'), isNull);
    });
  });

  test('a new account never counts the track entry of the last', () async {
    await two.signIn();
    await two.app.tracks.load();
    final gate = two.server.hold('createTrackEntry');
    final creating = two.app.tracks.create(
      TrackContent.fromJson(trackJson(projectId: firstProjectId)),
    );
    await two.pass();
    await two.app.session.signOut();
    two.becomeOther();
    await two.app.session.signIn(language: 'vi');
    await two.app.tracks.load();
    gate.complete();
    await creating;
    expect(two.app.tracks.entries, isEmpty);
    expect(two.app.tracks.total, 0);
  });

  test('a cached list and resume belong to one account', () async {
    await two.signIn();
    await two.app.resumes.load();
    await two.app.projects.load();
    two.app.resumes.retain(publicResumeId);
    await two.app.resumes.open(publicResumeId);
    await two.pass();
    await two.app.session.close();
    two
      ..becomeOther()
      ..vault.tokens = null;
    File('${two.root.path}/support/aboutme/account').deleteSync();
    await two.restart();
    await two.app.start();
    expect(two.app.session.status, SessionStatus.signedOut);
    await two.app.session.signIn(language: 'vi');
    two.server.isOffline = true;
    await two.app.resumes.load();
    await two.app.projects.load();
    final shown = {
      for (final summary in two.app.resumes.summaries ?? <ResumeSummary>[])
        summary.id,
    };
    expect(shown, isNot(contains(publicResumeId)));
    expect(two.app.projects.projects ?? const [], isEmpty);
    expect(await two.app.resumes.isCached(publicResumeId), isFalse);
    expect(await two.app.resumes.open(publicResumeId), isA<Failed<Object?>>());
  });

  group('no journal is written after the sign-out', () {
    setUp(() => two.signIn());

    test('by a save that is still under way', () async {
      two.app.resumes.retain(publicResumeId);
      await two.app.resumes.open(publicResumeId);
      final gate = two.server.hold('updateResumePersonalDetails');
      two.app.resumes.queueOf(publicResumeId)!.edit(secret);
      await two.pass(const Duration(seconds: 2));
      await two.app.session.signOut();
      gate.complete();
      await two.pass(const Duration(minutes: 1));
      expect(two.files, isEmpty);
    });

    test('by a read that follows a refused save', () async {
      two.app.resumes.retain(publicResumeId);
      await two.app.resumes.open(publicResumeId);
      await two.pass();
      two.server.plan(
        'updateResumePersonalDetails',
        Reply.error(409, 'idempotency_key_reuse'),
      );
      final queue = two.app.resumes.queueOf(publicResumeId)!..edit(secret);
      two.resume['revision'] = '9';
      final gate = two.server.hold('getResume');
      await two.pass(const Duration(seconds: 2));
      expect(queue.failure, isNotNull);
      await two.app.session.signOut();
      gate.complete();
      await two.pass(const Duration(minutes: 1));
      expect(two.files, isEmpty);
    });

    test('by a project save that is still under way', () async {
      await two.app.projects.load();
      two.app.projects.retain(firstProjectId);
      await two.app.projects.open(firstProjectId);
      await two.pass();
      final gate = two.server.hold('replaceProject');
      final queue = two.app.projects.queueOf(firstProjectId)!
        ..edit(['text', 'vi', 'name'], const Presence.of('Dự án riêng'));
      await two.pass(const Duration(seconds: 2));
      expect(queue.hasWork, isTrue);
      final leaving = two.app.session.signOut();
      gate.complete();
      await leaving;
      await two.pass(const Duration(minutes: 1));
      expect(two.files, isEmpty);
    });

    test('by a stopped project queue', () async {
      await two.app.projects.load();
      two.app.projects.retain(firstProjectId);
      await two.app.projects.open(firstProjectId);
      two.server.isOffline = true;
      final queue = two.app.projects.queueOf(firstProjectId)!
        ..edit(['text', 'vi', 'name'], const Presence.of('Dự án riêng'));
      await two.app.session.signOut();
      expect(two.files, isEmpty);
      await queue.discard();
      await queue.resolve('text.vi.name', keepMine: true);
      await two.pass(const Duration(minutes: 1));
      expect(two.files, isEmpty);
    });
  });

  test('leaving is one step for everyone who asks', () async {
    await two.signIn();
    two.app.resumes.retain(publicResumeId);
    await two.app.resumes.open(publicResumeId);
    two.server.isOffline = true;
    two.app.resumes.queueOf(publicResumeId)!.edit(secret);
    final first = two.app.session.signOut();
    final second = two.app.session.end(() async => const Done(null));
    await Future.wait([first, second]);
    expect(two.files, isEmpty);
    await two.pass(const Duration(minutes: 1));
    expect(two.files, isEmpty);
  });

  test('a resume opened at the start keeps its stored edits', () async {
    await two.signIn();
    two.app.resumes.retain(publicResumeId);
    await two.app.resumes.open(publicResumeId);
    await two.pass();
    two.server.isOffline = true;
    two.app.resumes.queueOf(publicResumeId)!.edit(secret);
    await two.pass(const Duration(seconds: 2));
    await two.restart();
    two.server.isOffline = false;
    final opened = Completer<void>();
    two.app.session.addListener(() {
      if (two.app.session.status != SessionStatus.signedIn) return;
      if (opened.isCompleted) return;
      two.app.resumes.retain(publicResumeId);
      opened.complete(
        two.app.resumes.open(publicResumeId).then((_) {
          two.app.resumes
              .queueOf(publicResumeId)!
              .edit(const PersonalField('headline', Presence.of('Kỹ sư')));
        }),
      );
    });
    await two.app.start();
    await opened.future;
    await two.pass(const Duration(seconds: 10));
    final personal = personalOf(asJson(two.resume['document']));
    expect(personal['fullName'], 'Tên của người trước');
    expect(personal['headline'], 'Kỹ sư');
  });

  test('unsent project edits count as kept work', () async {
    await two.signIn();
    await two.app.projects.load();
    two.app.projects.retain(firstProjectId);
    await two.app.projects.open(firstProjectId);
    await two.pass();
    two.server.isOffline = true;
    two.app.projects.queueOf(firstProjectId)!.edit([
      'text',
      'vi',
      'name',
    ], const Presence.of('Dự án riêng'));
    await two.pass(const Duration(seconds: 2));
    final open = await two.app.state.keptWork();
    expect((open.resumes, open.projects), (0, 1));

    two.server.account.endSession();
    await two.restart();
    two.vault.tokens = null;
    await two.app.start();
    expect(two.app.session.status, SessionStatus.lost);
    final stored = await two.app.state.keptWork();
    expect((stored.resumes, stored.projects), (0, 1));
  });
}
