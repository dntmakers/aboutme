import 'dart:async';
import 'dart:convert';
import 'dart:io';

import 'package:aboutme/document/json.dart';
import 'package:aboutme/editing/gateway.dart';
import 'package:aboutme/editing/intents.dart';
import 'package:aboutme/editing/journal.dart';
import 'package:aboutme/editing/resume_queue.dart';
import 'package:flutter_test/flutter_test.dart';

import '../support/fake_gateway.dart';
import '../support/fake_runtime.dart';
import '../support/memory.dart';
import '../support/samples.dart';

enum StopAt { recorded, frozen, sent, applied }

class _StoppingJournal extends MemoryJournal {
  int left = 1 << 30;

  @override
  Future<void> write(String resumeId, String contents) async {
    if (left == 0) return Completer<void>().future;
    left -= 1;
    await super.write(resumeId, contents);
  }

  @override
  Future<void> remove(String resumeId) async {
    if (left == 0) return Completer<void>().future;
    await super.remove(resumeId);
  }
}

void main() {
  for (final point in StopAt.values) {
    test(
      'a stop when the edit is ${point.name} loses and repeats nothing',
      () async {
        final server = FakeGateway();
        final clock = FakeRuntime();
        final journal = _StoppingJournal();
        final queue = ResumeQueue(
          accepted: server.accepted,
          accountId: accountId,
          gateway: server,
          journal: journal,
          runtime: clock,
        );
        if (point == StopAt.recorded) journal.left = 1;
        if (point == StopAt.frozen) journal.left = 2;
        if (point == StopAt.sent) {
          server.plan.add((_) => Completer<WriteResult>().future);
        }
        if (point == StopAt.applied) {
          server.plan.add((attempt) {
            server.apply(attempt);
            return Completer<WriteResult>().future;
          });
        }
        queue.edit(const PersonalField('fullName', Presence.of('An')));
        await clock.pass(const Duration(seconds: 1));
        if (point == StopAt.frozen) {
          await clock.pass(const Duration(seconds: 1));
        }
        unawaited(queue.stop());

        final next = MemoryJournal()..files.addAll(journal.files);
        final restored = ResumeQueue.restored(
          StoredJournal.decode(next.files.values.single),
          gateway: server,
          journal: next,
          runtime: clock,
        )..start();
        await clock.pass(const Duration(seconds: 3));
        expect(server.personal['fullName'], 'An');
        expect(server.applied.values, [1]);
        expect(restored.saveState, SaveState.saved);
        expect(next.files, isEmpty);
        await restored.stop();
      },
    );
  }

  group('the stored form', () {
    late String contents;

    setUp(() async {
      final server = FakeGateway();
      final clock = FakeRuntime();
      final journal = MemoryJournal();
      final queue = ResumeQueue(
        accepted: server.accepted,
        accountId: accountId,
        gateway: server,
        journal: journal,
        runtime: clock,
      )..edit(const PersonalField('fullName', Presence.of('An')));
      await idle();
      contents = journal.files.values.single;
      await queue.stop();
    });

    test('keeps the account, the resume and the edit', () {
      final stored = StoredJournal.decode(contents);
      expect(stored.accountId, accountId);
      expect(stored.record.accepted.metadata.id, publicResumeId);
      expect(stored.record.pending, hasLength(1));
      expect(stored.record.readRequired, isTrue);
      expect(
        asJson(stored.record.current.document['personalDetails'])['fullName'],
        'An',
      );
    });

    test('is refused when cut short', () {
      expect(
        () => StoredJournal.decode(contents.substring(0, contents.length ~/ 2)),
        throwsFormatException,
      );
    });

    test('is refused when a later app wrote it', () {
      final value = asJson(jsonDecode(contents))..['version'] = 2;
      expect(
        () => StoredJournal.decode(jsonEncode(value)),
        throwsA(isA<UnknownJournalVersion>()),
      );
    });

    test('is refused when an edit belongs to another account', () {
      final value = asJson(jsonDecode(contents))..['account'] = otherAccountId;
      expect(
        () => StoredJournal.decode(jsonEncode(value)),
        throwsA(isA<JsonShapeException>()),
      );
    });
  });

  test('every edit survives being stored', () {
    final corpus = [
      const MetadataField('title', 'CV'),
      const PersonalField('headline', Presence.absent()),
      const EntryFieldEdit(
        sectionKey: 'work',
        entryId: 'a',
        path: 'dates',
        value: Presence.of({'present': true}),
      ),
      const EntryUpsert('work', {'id': 'a', 'unknown': true}),
      const EntryDelete('work', 'a'),
      const EntryReorder('work', ['b', 'a']),
      const SectionMetadata('work', 'displayName', null),
      const StructureIntent([
        CreateSection(
          key: 'skill',
          sectionType: 'skill',
          column: 'main',
          index: 1,
        ),
        MoveSection(key: 'work', column: 'sidebar', index: 0),
        ReorderColumn(column: 'main', keys: ['skill']),
        DeleteSection('work'),
      ]),
      const PhotoCropIntent({'x': 0, 'y': 0, 'width': 1, 'height': 1}),
      const ProjectLink('p'),
      const ProjectLinkEntry(
        sectionKey: 'project',
        entryId: 'a',
        projectId: 'p',
      ),
      const ProjectRefresh('project', 'a'),
    ];
    for (final intent in corpus) {
      final text = jsonEncode(intent.toJson());
      final read = EditIntent.fromJson(asJson(jsonDecode(text)));
      expect(jsonEncode(read.toJson()), text);
      expect(read.targetKey(1), intent.targetKey(1));
    }
  });

  test('no journal is written outside a store', () {
    final source = Directory('lib/editing')
        .listSync()
        .whereType<File>()
        .map((file) => file.readAsStringSync())
        .join();
    expect(source, isNot(contains("import 'dart:io'")));
  });
}
