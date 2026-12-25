import 'dart:io';

import 'package:aboutme/document/document_view.dart';
import 'package:aboutme/editing/intents.dart';
import 'package:aboutme/repositories/outcome.dart';
import 'package:flutter_test/flutter_test.dart';

import '../support/fake_server.dart';
import '../support/repositories.dart';
import '../support/samples.dart';

void main() {
  late TestRepositories app;

  setUp(() => app = TestRepositories());

  tearDown(() => app.resumes.close());

  Future<void> editOffline() async {
    app.resumes.retain(publicResumeId);
    await app.resumes.open(publicResumeId);
    await app.pass();
    app.server.isOffline = true;
    app.resumes
        .queueOf(publicResumeId)!
        .edit(const PersonalField('fullName', Presence.of('Trần An')));
    await app.pass(const Duration(seconds: 2));
  }

  String? savedName() =>
      personalOf(
            app.server.resumes.items[publicResumeId]!['document']!
                as Map<String, Object?>,
          )['fullName']
          as String?;

  test('sends the stored edits of this account after a restart', () async {
    await editOffline();
    await app.resumes.close();
    app.server.isOffline = false;
    final next = app.newResumes();
    await next.restore();
    await app.pass(const Duration(seconds: 5));
    expect(savedName(), 'Trần An');
    expect(await next.keptIds(), isEmpty);
    await next.close();
  });

  test('never sends the edits of another account', () async {
    await editOffline();
    await app.resumes.close();
    app.server.isOffline = false;
    app.server.calls.clear();
    final next = app.newResumes();
    app.scope.open(otherAccountId);
    await next.restore();
    await app.pass(const Duration(minutes: 1));
    expect(app.server.calls, isEmpty);
    expect(savedName(), isNot('Trần An'));
    expect(await next.keptIds(), isEmpty);
    await next.close();
  });

  test('keeps an unreadable journal only until it is dismissed', () async {
    await editOffline();
    await app.resumes.close();
    final folder = Directory('${app.root.path}/support/aboutme/journals');
    final file = folder.listSync().whereType<File>().single;
    final contents = await file.readAsString();
    final half = contents.substring(0, contents.length ~/ 2);
    await file.writeAsString(half);
    final next = app.newResumes();
    await next.restore();
    expect(next.unsent, isEmpty);
    expect(next.unreadable.textOf(publicResumeId), half);
    expect(await next.keptIds(), {publicResumeId});
    await next.close();

    final later = app.newResumes();
    await later.restore();
    expect(later.unreadable.textOf(publicResumeId), half);
    await later.dismissUnreadable(publicResumeId);
    expect(later.unreadable.ids, isEmpty);
    expect(folder.listSync(), isEmpty);
    await later.close();
  });

  test('offers no text that cannot be read as text', () async {
    final folder = Directory('${app.root.path}/support/aboutme/journals')
      ..createSync(recursive: true);
    File('${folder.path}/$publicResumeId.json').writeAsBytesSync([0xff, 0xfe]);
    await app.resumes.restore();
    expect(app.resumes.unreadable.holds(publicResumeId), isTrue);
    expect(app.resumes.unreadable.textOf(publicResumeId), isNull);
    await app.resumes.close();
  });

  test('shows a cached resume and list without a connection', () async {
    await app.resumes.load();
    app.resumes.retain(publicResumeId);
    await app.resumes.open(publicResumeId);
    await app.pass();
    await app.resumes.close();
    await app.storage.cache.settled();
    app.server.isOffline = true;
    final next = app.newResumes()..retain(publicResumeId);
    expect(await next.load(), isA<Failed<void>>());
    expect(next.summaries, hasLength(1));
    expect(await next.open(publicResumeId), isA<Done<Object?>>());
    await next.close();
  });

  test('repeats an uncertain creation as the same request', () async {
    app.server.plan('createResume', Fault.lostResponse);
    final first = await app.resumes.create(title: 'CV mới', lng: 'vi');
    expect(first, isA<Failed<Object?>>());
    expect(app.resumes.hasUncertainCreate, isTrue);
    final second = await app.resumes.create(title: 'CV mới', lng: 'vi');
    expect(second, isA<Done<Object?>>());
    expect(app.resumes.hasUncertainCreate, isFalse);
    expect(app.server.resumes.items, hasLength(2));
    final keys = {
      for (final call in app.server.of('createResume'))
        call.headers['idempotency-key'],
    };
    expect(keys, hasLength(1));
  });

  test('a changed form is a new request', () async {
    app.server.plan('createResume', Fault.offline);
    await app.resumes.create(title: 'CV mới', lng: 'vi');
    await app.resumes.create(title: 'CV khác', lng: 'vi');
    final keys = {
      for (final call in app.server.of('createResume'))
        call.headers['idempotency-key'],
    };
    expect(keys, hasLength(2));
  });

  test('a direct change waits until the edits are saved', () async {
    await editOffline();
    final deleting = app.resumes.deletePhoto(publicResumeId);
    await app.pass(const Duration(seconds: 5));
    final outcome = await deleting;
    expect((outcome as Failed<void>).failure.code, 'unsent_changes');
    expect(app.server.count('deleteResumePhoto'), 0);
  });
}
