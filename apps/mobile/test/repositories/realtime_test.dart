import 'package:aboutme/document/document_view.dart';
import 'package:flutter_test/flutter_test.dart';

import '../support/fake_server.dart';
import '../support/repositories.dart';
import '../support/samples.dart';

void main() {
  late TestRepositories app;

  setUp(() async {
    app = TestRepositories();
    app.resumes.retain(publicResumeId);
    await app.resumes.open(publicResumeId);
    await app.pass();
    app.server.calls.clear();
  });

  tearDown(() async {
    app.realtime.stop();
    await app.resumes.close();
  });

  test('a change on the server reaches the open resume', () async {
    app.realtime.start();
    await app.pass();
    app.server.resumes.editElsewhere(publicResumeId, (document) {
      personalOf(document)['headline'] = 'Từ web';
    });
    await app.pass();
    final queue = app.resumes.queueOf(publicResumeId)!;
    expect(personalOf(queue.accepted.document)['headline'], 'Từ web');
    expect(app.realtime.isPolling, isFalse);
  });

  test('names the resume whose proposals changed', () async {
    final changed = <String?>[];
    final watch = app.proposals.changes.listen(
      (change) => changed.add(change.resumeId),
    );
    app.realtime.start();
    await app.pass();
    app.server.push('proposals', {'resume_id': publicResumeId});
    await app.pass();
    expect(changed, [publicResumeId]);
    await watch.cancel();
  });

  test('reads every 30 seconds after three failed connections', () async {
    app.server.plan('getOwnerEvents', Fault.offline, times: 3);
    app.realtime.start();
    await app.pass();
    expect(app.realtime.isPolling, isFalse);
    await app.pass(const Duration(seconds: 1));
    expect(app.realtime.isPolling, isFalse);
    await app.pass(const Duration(seconds: 3));
    expect(app.server.count('getOwnerEvents'), 3);
    expect(app.realtime.isPolling, isTrue);
    await app.pass(const Duration(seconds: 10));
    expect(app.server.count('getOwnerEvents'), 4);
    expect(app.realtime.isPolling, isFalse);
  });

  test('a silent connection is replaced and polled meanwhile', () async {
    app.realtime.start();
    await app.pass();
    expect(app.server.count('getOwnerEvents'), 1);
    app.server.plan('getOwnerEvents', Fault.offline);
    await app.pass(const Duration(seconds: 59));
    expect(app.server.count('getOwnerEvents'), 1);
    await app.pass(const Duration(seconds: 1));
    expect(app.server.count('getOwnerEvents'), 2);
    expect(app.realtime.isPolling, isTrue);
  });

  test('a closed connection is opened again and everything is read', () async {
    app.realtime.start();
    await app.pass();
    app.server.calls.clear();
    app.server.dropStreams();
    await app.pass(const Duration(seconds: 1));
    expect(app.server.count('getOwnerEvents'), 1);
    expect(app.server.count('getResume'), 1);
    expect(app.server.count('listResumes'), 1);
  });

  test('a failed request elsewhere starts the connection again', () async {
    app.realtime.start();
    await app.pass();
    app.realtime.connectAgain();
    await app.pass(const Duration(seconds: 1));
    expect(app.server.count('getOwnerEvents'), 2);
    expect(app.realtime.isPolling, isFalse);
  });

  test('stops with the app and leaves no timer', () async {
    app.server.plan('getOwnerEvents', Fault.offline);
    app.realtime.start();
    await app.pass();
    app.realtime.stop();
    app.server.calls.clear();
    await app.pass(const Duration(minutes: 5));
    expect(app.server.calls, isEmpty);
    expect(app.clock.waiting, 0);
  });
}
