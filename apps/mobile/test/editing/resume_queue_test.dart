import 'dart:async';

import 'package:aboutme/document/json.dart';
import 'package:aboutme/editing/attempt.dart';
import 'package:aboutme/editing/gateway.dart';
import 'package:aboutme/editing/intents.dart';
import 'package:aboutme/editing/journal.dart';
import 'package:aboutme/editing/reconcile.dart';
import 'package:aboutme/editing/record.dart';
import 'package:aboutme/editing/resume_queue.dart';
import 'package:flutter_test/flutter_test.dart';

import '../support/fake_gateway.dart';
import '../support/fake_runtime.dart';
import '../support/memory.dart';
import '../support/samples.dart';

PersonalField name(String value) =>
    PersonalField('fullName', Presence.of(value));

PersonalField headline(String value) =>
    PersonalField('headline', Presence.of(value));

void main() {
  late FakeGateway server;
  late FakeRuntime clock;
  late MemoryJournal journal;
  late ResumeQueue queue;

  setUp(() {
    server = FakeGateway();
    clock = FakeRuntime();
    journal = MemoryJournal();
    queue = ResumeQueue(
      accepted: server.accepted,
      accountId: accountId,
      gateway: server,
      journal: journal,
      runtime: clock,
    );
  });

  tearDown(() => queue.stop());

  String shownName() =>
      asJson(queue.current.document['personalDetails'])['fullName']! as String;

  group('sending', () {
    test('waits one second and joins edits to the same field', () async {
      queue.edit(name('An'));
      await clock.pass(const Duration(milliseconds: 900));
      queue.edit(name('An Bình'));
      expect(shownName(), 'An Bình');
      await clock.pass(const Duration(milliseconds: 900));
      expect(server.sent, isEmpty);
      await clock.pass(const Duration(milliseconds: 200));
      expect(server.sent, hasLength(1));
      expect(server.personal['fullName'], 'An Bình');
      expect(queue.saveState, SaveState.saved);
      expect(journal.files, isEmpty);
    });

    test('sends edits to two fields in order, one at a time', () async {
      queue
        ..edit(name('An'))
        ..edit(headline('Kỹ sư'))
        ..edit(name('Bình'));
      await clock.pass(const Duration(seconds: 2));
      expect(server.sent, hasLength(3));
      expect(server.sent.map((attempt) => attempt.ifMatch), [
        '"r4"',
        '"r5"',
        '"r6"',
      ]);
      expect(server.personal['fullName'], 'Bình');
      expect(server.personal['headline'], 'Kỹ sư');
    });

    test('keeps a value that matches the saved one local', () async {
      expect(queue.edit(name('Nguyễn Thị Minh Châu')), EditOutcome.unchanged);
      await clock.pass(const Duration(seconds: 5));
      expect(server.sent, isEmpty);
    });

    test('records an edit before it sends it', () async {
      journal.isFull = true;
      queue.edit(name('An'));
      await clock.pass(const Duration(seconds: 5));
      expect(server.sent, isEmpty);
      expect(queue.saveState, SaveState.storageFailed);
      expect(shownName(), 'An');
      journal.isFull = false;
      await queue.retry();
      await clock.pass(const Duration(seconds: 1));
      expect(server.personal['fullName'], 'An');
      expect(queue.saveState, SaveState.saved);
    });

    test('refuses an edit that would not fit the journal', () {
      expect(
        queue.edit(name('a' * (4 * 1024 * 1024))),
        EditOutcome.journalFull,
      );
      expect(shownName(), 'Nguyễn Thị Minh Châu');
      expect(queue.hasWork, isFalse);
    });

    test('reads again after a deletion, which returns no document', () async {
      final entries = asList(
        asJson(asJson(server.document['content'])['work'])['entries'],
      );
      final id = asJson(entries.first)['id']! as String;
      queue.edit(EntryDelete('work', id));
      await clock.pass(const Duration(seconds: 2));
      expect(server.reads, 1);
      expect(queue.accepted.revision, '5');
      expect(queue.isSettled, isTrue);
    });
  });

  group('an unknown result', () {
    test('replays the same bytes and key after 250 ms', () async {
      server.plan.add((attempt) {
        server.apply(attempt);
        return const WriteUnknown(transport: true);
      });
      queue.edit(name('An'));
      await clock.pass(const Duration(milliseconds: 1100));
      expect(server.sent, hasLength(1));
      expect(queue.saveState, SaveState.retrying);
      await clock.pass(const Duration(milliseconds: 250));
      expect(server.sent, hasLength(2));
      expect(server.sent[1].idempotencyKey, server.sent[0].idempotencyKey);
      expect(server.sent[1].body, server.sent[0].body);
      expect(server.applied.values, [1]);
      expect(queue.saveState, SaveState.saved);
    });

    test('backs off, warns after a minute, and keeps later edits', () async {
      server.plan.addAll(
        List.filled(40, (_) => const WriteUnknown(transport: true)),
      );
      queue.edit(name('An'));
      await clock.pass(const Duration(seconds: 30));
      expect(queue.heldTooLong, isFalse);
      queue.edit(headline('Kỹ sư'));
      await clock.pass(const Duration(seconds: 40));
      expect(queue.heldTooLong, isTrue);
      expect(server.sent.length, lessThan(12));
      server.plan.clear();
      await queue.retry();
      await clock.pass(const Duration(seconds: 2));
      expect(server.personal['fullName'], 'An');
      expect(server.personal['headline'], 'Kỹ sư');
      expect(queue.heldTooLong, isFalse);
    });

    test('is replayed at 22:59 and read first at 23:00', () async {
      for (final (age, replays) in [
        (const Duration(hours: 22, minutes: 59), true),
        (const Duration(hours: 23), false),
      ]) {
        final server = FakeGateway();
        final clock = FakeRuntime();
        final journal = MemoryJournal();
        final first = ResumeQueue(
          accepted: server.accepted,
          accountId: accountId,
          gateway: server,
          journal: journal,
          runtime: clock,
        );
        server.plan.add((_) => Completer<WriteResult>().future);
        first.edit(name('An'));
        await clock.pass(const Duration(seconds: 1));
        final key = server.sent.single.idempotencyKey;
        await first.stop();

        final later = FakeRuntime(clock.now().add(age));
        final restored = ResumeQueue.restored(
          StoredJournal.decode(journal.files.values.single),
          gateway: server,
          journal: journal,
          runtime: later,
        )..start();
        await later.pass(const Duration(seconds: 1));
        expect(server.sent, hasLength(2));
        expect(server.sent.last.idempotencyKey == key, replays);
        expect(server.reads, replays ? 0 : 1);
        expect(server.personal['fullName'], 'An');
        await restored.stop();
      }
    });
  });

  group('another device saved first', () {
    test('an edit to another field is sent again on the new version', () async {
      server.editElsewhere((document) {
        asJson(document['personalDetails'])['headline'] = 'Trưởng nhóm';
      });
      queue.edit(name('An'));
      await clock.pass(const Duration(seconds: 4));
      expect(server.personal['fullName'], 'An');
      expect(server.personal['headline'], 'Trưởng nhóm');
      expect(server.sent, hasLength(2));
      expect(
        server.sent[1].idempotencyKey,
        isNot(server.sent[0].idempotencyKey),
      );
      expect(queue.saveState, SaveState.saved);
    });

    test(
      'the same field stops at a conflict until the person chooses',
      () async {
        server.editElsewhere((document) {
          asJson(document['personalDetails'])['fullName'] = 'Châu';
        });
        queue.edit(name('An'));
        await clock.pass(const Duration(seconds: 4));
        expect(queue.saveState, SaveState.conflict);
        final conflict = queue.conflicts.single;
        expect(conflict.kind, ConflictKind.targetChanged);
        expect(conflict.latest.target.value, 'Châu');
        await clock.pass(const Duration(minutes: 5));
        expect(server.personal['fullName'], 'Châu');

        expect(await queue.applyMine(conflict.id, const ApplyValue()), isTrue);
        await clock.pass(const Duration(seconds: 2));
        expect(server.personal['fullName'], 'An');
        expect(queue.saveState, SaveState.saved);
      },
    );

    test('taking the saved version drops the edit', () async {
      server.editElsewhere((document) {
        asJson(document['personalDetails'])['fullName'] = 'Châu';
      });
      queue.edit(name('An'));
      await clock.pass(const Duration(seconds: 4));
      unawaited(queue.acceptLatest(queue.conflicts.single.id));
      await clock.pass(const Duration(seconds: 1));
      expect(shownName(), 'Châu');
      expect(queue.isSettled, isTrue);
      expect(journal.files, isEmpty);
    });

    test('the same value elsewhere settles the edit', () async {
      server.editElsewhere((document) {
        asJson(document['personalDetails'])['fullName'] = 'An';
      });
      queue.edit(name('An'));
      await clock.pass(const Duration(seconds: 4));
      expect(server.sent, hasLength(1));
      expect(queue.isSettled, isTrue);
    });

    test('three refused sends stop until the person retries', () async {
      for (var round = 0; round < 6; round += 1) {
        server.plan.add((attempt) {
          server.editElsewhere((document) {
            asJson(document['personalDetails'])['headline'] = 'Lần $round';
          });
          return server.apply(attempt);
        });
      }
      queue.edit(name('An'));
      await clock.pass(const Duration(minutes: 2));
      expect(server.sent, hasLength(4));
      expect(queue.rebasedTooOften, isTrue);
      expect(queue.saveState, SaveState.error);
      server.plan.clear();
      await queue.retry();
      await clock.pass(const Duration(seconds: 2));
      expect(server.personal['fullName'], 'An');
      expect(queue.saveState, SaveState.saved);
    });
  });

  group('refusals', () {
    test('field issues stay with the edit', () async {
      server.plan.add(
        (_) => const WriteInvalid([
          FieldIssue(path: '/fullName', code: 'too_long'),
        ]),
      );
      queue.edit(name('An'));
      await clock.pass(const Duration(seconds: 90));
      expect(server.sent, hasLength(1));
      expect(queue.saveState, SaveState.error);
      expect(queue.issues.values.single.single.code, 'too_long');
      expect(shownName(), 'An');
    });

    test('a busy server waits for the person, then for its own time', () async {
      server.plan.add((_) => const WriteDeferred(Duration(seconds: 20)));
      queue.edit(name('An'));
      await clock.pass(const Duration(minutes: 1));
      expect(server.sent, hasLength(1));
      expect(queue.saveState, SaveState.error);
      await queue.retry();
      await clock.pass(const Duration(seconds: 1));
      expect(server.personal['fullName'], 'An');
    });

    test(
      'a lost session holds the edit until the same account returns',
      () async {
        server.plan.add((_) => const WriteSessionLost());
        queue.edit(name('An'));
        await clock.pass(const Duration(minutes: 2));
        expect(queue.saveState, SaveState.sessionLost);
        expect(server.sent, hasLength(1));
        server.accountId = otherAccountId;
        await queue.resumeSession();
        expect(server.sent, hasLength(1));
        server.accountId = accountId;
        unawaited(queue.resumeSession());
        await clock.pass(const Duration(seconds: 2));
        expect(server.personal['fullName'], 'An');
        expect(queue.saveState, SaveState.saved);
      },
    );

    test('a deleted resume accepts no more edits', () async {
      server.plan.add((_) => const WriteRejected('resume_not_found'));
      queue.edit(name('An'));
      await clock.pass(const Duration(seconds: 2));
      expect(queue.isGone, isTrue);
      expect(queue.edit(name('Bình')), EditOutcome.stopped);
    });
  });

  group('exclusive work', () {
    test('waits for the edits and runs on the newest version', () async {
      queue.edit(name('An'));
      final seen = queue.runExclusive((accepted) async => accepted.revision);
      await clock.pass(const Duration(seconds: 1));
      expect(await seen, '5');
    });

    test('is refused while an edit cannot be saved', () async {
      server.plan.add((_) => const WriteRejected('resume_too_large'));
      queue.edit(name('An'));
      final refused = expectLater(
        queue.runExclusive((accepted) async => accepted.revision),
        throwsA(isA<QueueBusyException>()),
      );
      await clock.pass(const Duration(seconds: 1));
      await refused;
    });
  });

  test('discarding a sent edit reads the server before saying saved', () async {
    server.plan.add((attempt) {
      server.apply(attempt);
      return const WriteUnknown(transport: true);
    });
    queue.edit(name('An'));
    await clock.pass(const Duration(milliseconds: 1100));
    unawaited(queue.discard());
    expect(queue.isSettled, isFalse);
    await clock.pass(const Duration(seconds: 2));
    expect(server.sent, hasLength(1));
    expect(shownName(), 'An');
    expect(queue.saveState, SaveState.saved);
  });

  test('a stored attempt starts as uncertain', () async {
    server.plan.add((_) => Completer<WriteResult>().future);
    queue.edit(name('An'));
    await clock.pass(const Duration(seconds: 1));
    final stored = StoredJournal.decode(journal.files.values.single);
    expect(stored.record.attempt?.phase, AttemptPhase.unknown);
    expect(
      stored.record.attempt?.attempt.operation,
      MutationOperation.updateResumePersonalDetails,
    );
  });
}
