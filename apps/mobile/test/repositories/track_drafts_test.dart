import 'dart:async';
import 'dart:io';

import 'package:aboutme/repositories/track.dart';
import 'package:aboutme/repositories/track_draft.dart';
import 'package:aboutme/repositories/track_drafts.dart';
import 'package:aboutme/repositories/track_repository.dart';
import 'package:flutter_test/flutter_test.dart';

import '../support/fake_server.dart';
import '../support/repositories.dart';
import '../support/samples.dart';

TrackContent _content(String title) =>
    TrackContent(date: '2026-03-01', kind: TrackKind.note, title: title);

void main() {
  late TestRepositories repositories;
  late TrackRepository tracks;
  late TrackDrafts drafts;

  TrackDrafts open() => TrackDrafts(
    tracks,
    repositories.storage.trackDrafts,
    repositories.scope,
    runtime: repositories.clock,
  );

  setUp(() {
    repositories = TestRepositories();
    tracks = TrackRepository(repositories.transport, repositories.scope);
    drafts = open();
  });

  FakeServer server() => repositories.server;

  Future<T> done<T>(Future<T> work) async {
    T? result;
    var isDone = false;
    unawaited(
      work.then((value) {
        result = value;
        isDone = true;
      }),
    );
    for (var turn = 0; turn < 60 && !isDone; turn += 1) {
      await repositories.pass();
    }
    return result as T;
  }

  Future<TrackEntry> existing() async {
    server().library.tracks[firstTrackId] = trackJson();
    return TrackEntry.fromJson(trackJson());
  }

  test('a create whose answer was lost is repeated with one key', () async {
    server().plan('createTrackEntry', Fault.lostResponse);
    final sent = await done(drafts.submit(newTrackId, _content('Một')));
    expect(sent.result, TrackSaveResult.queued);
    expect(drafts.all.single.sentAt, isNotNull);
    await repositories.pass(const Duration(seconds: 2));
    expect(drafts.all, isEmpty);
    final keys = server()
        .of('createTrackEntry')
        .map((call) => call.headers['idempotency-key']);
    expect(keys, hasLength(2));
    expect(keys.toSet(), hasLength(1));
    expect(server().library.tracks, hasLength(1));
  });

  test('a create that may be older than its key is not repeated', () async {
    server().plan('createTrackEntry', Fault.lostResponse);
    await done(drafts.submit(newTrackId, _content('Một')));
    server().isOffline = true;
    await repositories.pass(const Duration(hours: 24));
    server().isOffline = false;
    drafts.wake();
    await repositories.pass(const Duration(minutes: 1));
    expect(server().count('createTrackEntry'), 1);
    expect(drafts.all.single.problem, TrackDraftProblem.uncertain);
    expect(drafts.all.single.isQueued, isFalse);
  });

  test('a queued entry changed elsewhere waits for the person', () async {
    final entry = await existing();
    server().library.tracks[firstTrackId] = trackJson(
      revision: 5,
      title: 'Khác',
    );
    final sent = await done(
      drafts.submit(entry.id, _content('Của tôi'), entry: entry),
    );
    expect(sent.result, TrackSaveResult.failed);
    expect(drafts.find(entry.id)!.problem, TrackDraftProblem.changed);
    expect(drafts.find(entry.id)!.content.title, 'Của tôi');
    drafts.wake();
    await repositories.pass(const Duration(minutes: 1));
    expect(server().count('replaceTrackEntry'), 1);
  });

  test('an entry deleted elsewhere keeps the text as a new draft', () async {
    final entry = TrackEntry.fromJson(trackJson());
    final sent = await done(
      drafts.submit(entry.id, _content('Của tôi'), entry: entry),
    );
    expect(sent.result, TrackSaveResult.gone);
    final kept = drafts.all.single;
    expect(kept.id, isNot(entry.id));
    expect(kept.entry, isNull);
    expect(kept.content.title, 'Của tôi');
  });

  test('text reopened while it is being sent is not dropped', () async {
    final entry = await existing();
    final gate = server().hold('replaceTrackEntry');
    final sending = drafts.submit(entry.id, _content('Một'), entry: entry);
    await repositories.pass();
    unawaited(
      drafts.keep(entry.id, _content('Hai'), entry: entry, owner: drafts.owner),
    );
    gate.complete();
    await done(sending);
    final left = drafts.find(entry.id)!;
    expect(left.content.title, 'Hai');
    expect(left.isQueued, isFalse);
    expect(left.entry!.revision, isNot(entry.revision));
    final sent = await done(drafts.submit(entry.id, left.content));
    expect(sent.result, TrackSaveResult.saved);
    expect(server().library.tracks[entry.id]!['title'], 'Hai');
  });

  test('a change after a lost answer follows its own earlier one', () async {
    final entry = await existing();
    server().plan('replaceTrackEntry', Fault.lostResponse);
    await done(drafts.submit(entry.id, _content('Một'), entry: entry));
    final sent = await done(
      drafts.submit(entry.id, _content('Hai'), entry: entry),
    );
    expect(sent.result, TrackSaveResult.saved);
    expect(server().library.tracks[entry.id]!['title'], 'Hai');
  });

  test('a create being sent is changed, not doubled', () async {
    final gate = server().hold('createTrackEntry');
    final sending = drafts.submit(newTrackId, _content('Một'));
    await repositories.pass();
    final id = drafts.all.single.id;
    unawaited(drafts.keep(id, _content('Hai'), owner: drafts.owner));
    gate.complete();
    await done(sending);
    final sent = await done(drafts.submit(id, _content('Hai')));
    expect(sent.result, TrackSaveResult.saved);
    expect(server().library.tracks.values.single['title'], 'Hai');
    expect(drafts.all, isEmpty);
  });

  test('a refused create is sent again with its new text', () async {
    server().plan('createTrackEntry', Fault.offline);
    await done(drafts.submit(newTrackId, _content('Một')));
    final id = drafts.all.single.id;
    server().plan('createTrackEntry', Reply.error(422, 'document_invalid'));
    final sent = await done(drafts.submit(id, _content('Hai')));
    expect(sent.result, TrackSaveResult.saved);
    expect(server().library.tracks.values.single['title'], 'Hai');
  });

  test('an earlier send is remembered across a restart', () async {
    server().plan('createTrackEntry', Fault.lostResponse);
    await done(drafts.submit(newTrackId, _content('Một')));
    server().isOffline = true;
    final id = drafts.all.single.id;
    await done(drafts.keep(id, _content('Hai'), owner: drafts.owner));
    final again = open();
    await done(again.restore());
    server().isOffline = false;
    final sent = await done(again.submit(id, again.find(id)!.content));
    expect(sent.result, TrackSaveResult.saved);
    expect(server().library.tracks.values.single['title'], 'Hai');
  });

  test('a draft the disk refuses is reported and tried again', () async {
    final folder = repositories.storage.trackDrafts.directory;
    folder.parent.createSync(recursive: true);
    final wall = File(folder.path)..writeAsStringSync('');
    final kept = await done(
      drafts.keep(newTrackId, _content('Một'), owner: drafts.owner),
    );
    expect(kept, isFalse);
    final sent = await done(
      drafts.submit(newTrackId, _content('Một'), isOffline: true),
    );
    expect(sent.result, TrackSaveResult.unkept);
    wall.deleteSync();
    await done(drafts.flush());
    expect(await repositories.storage.trackDrafts.keys(), hasLength(1));
  });

  test('drafts come back after a restart, of this account only', () async {
    await done(
      drafts.keep(newTrackId, _content('Dở dang'), owner: drafts.owner),
    );
    await repositories.pass();
    final again = open();
    await done(again.restore());
    expect(again.find(newTrackId)!.content.title, 'Dở dang');
    await repositories.storage.trackDrafts.write(
      newTrackId,
      again.find(newTrackId)!.encode(otherAccountId),
    );
    final other = open();
    await done(other.restore());
    expect(other.all, isEmpty);
  });

  test('leaving the account removes the drafts', () async {
    await done(
      drafts.keep(newTrackId, _content('Dở dang'), owner: drafts.owner),
    );
    await repositories.pass();
    await repositories.storage.removeAccountData();
    expect(await repositories.storage.trackDrafts.keys(), isEmpty);
  });
}
