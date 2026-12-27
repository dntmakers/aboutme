import 'dart:async';
import 'dart:convert';

import 'package:aboutme/document/json.dart';
import 'package:aboutme/document/project.dart';
import 'package:aboutme/editing/intents.dart';
import 'package:aboutme/editing/project_queue.dart';
import 'package:aboutme/editing/resume_queue.dart';
import 'package:flutter_test/flutter_test.dart';

import '../support/fake_runtime.dart';
import '../support/memory.dart';
import '../support/samples.dart';

typedef _Answer = FutureOr<ProjectWriteResult> Function(ProjectAttempt attempt);

class _Server implements ProjectGateway {
  Json project = projectJson();
  final List<ProjectAttempt> sent = [];
  final List<_Answer> plan = [];
  final Map<String, ProjectWriteResult> _answered = {};
  int applied = 0;
  int reads = 0;

  @override
  String? accountId = '10000000-0000-4000-8000-000000000001';

  Json text(String language) => asJson(asJson(project['text'])[language]);

  void editElsewhere(void Function(Json project) change) {
    final next = copyOf(project);
    change(next);
    next['revision'] = '${int.parse(next['revision']! as String) + 1}';
    project = next;
  }

  ProjectWriteResult apply(ProjectAttempt attempt) {
    final kept = _answered[attempt.idempotencyKey];
    if (kept != null) return kept;
    if (attempt.ifMatch != '"r${project['revision']}"') {
      return ProjectStale(LibraryProject(copyOf(project)));
    }
    editElsewhere((next) => next.addAll(asJson(jsonDecode(attempt.body))));
    applied += 1;
    return _answered[attempt.idempotencyKey] = ProjectSaved(
      LibraryProject(copyOf(project)),
    );
  }

  @override
  Future<ProjectWriteResult> replace(ProjectAttempt attempt) async {
    sent.add(attempt);
    return plan.isEmpty ? apply(attempt) : plan.removeAt(0)(attempt);
  }

  @override
  Future<ProjectWriteResult> read(String projectId) async {
    reads += 1;
    return ProjectSaved(LibraryProject(copyOf(project)));
  }
}

const _name = ['text', 'vi', 'name'];
const _summary = ['text', 'vi', 'summary'];

void main() {
  late _Server server;
  late FakeRuntime clock;
  late MemoryJournal journal;
  late ProjectQueue queue;

  setUp(() {
    server = _Server();
    clock = FakeRuntime();
    journal = MemoryJournal();
    queue = ProjectQueue(
      accepted: LibraryProject(copyOf(server.project)),
      accountId: accountId,
      gateway: server,
      journal: journal,
      runtime: clock,
    );
  });

  tearDown(() => queue.stop());

  test('sends the whole project once for edits to several fields', () async {
    queue
      ..edit(_name, const Presence.of('Sổ tay'))
      ..edit(_summary, const Presence.of('Ngắn'));
    await clock.pass(const Duration(seconds: 2));
    expect(server.sent, hasLength(1));
    expect(server.text('vi')['name'], 'Sổ tay');
    expect(server.text('vi')['summary'], 'Ngắn');
    expect(server.text('vi')['role'], 'Người viết chính');
    expect(queue.saveState, SaveState.saved);
    expect(journal.files, isEmpty);
  });

  test('an edit made while saving is sent after it', () async {
    final hold = Completer<void>();
    server.plan.add((attempt) async {
      await hold.future;
      return server.apply(attempt);
    });
    queue.edit(_name, const Presence.of('Một'));
    await clock.pass(const Duration(seconds: 1));
    queue.edit(_name, const Presence.of('Hai'));
    hold.complete();
    await clock.pass(const Duration(seconds: 2));
    expect(server.text('vi')['name'], 'Hai');
    expect(server.applied, 2);
    expect(queue.saveState, SaveState.saved);
  });

  test('merges a change to another field and stops on the same one', () async {
    server.editElsewhere((project) {
      asJson(asJson(project['text'])['vi'])['summary'] = 'Từ web';
    });
    queue.edit(_name, const Presence.of('Sổ tay'));
    await clock.pass(const Duration(seconds: 4));
    expect(server.text('vi')['name'], 'Sổ tay');
    expect(server.text('vi')['summary'], 'Từ web');

    server.editElsewhere((project) {
      asJson(asJson(project['text'])['vi'])['name'] = 'Tên từ web';
    });
    queue.edit(_name, const Presence.of('Tên từ điện thoại'));
    await clock.pass(const Duration(seconds: 4));
    expect(queue.saveState, SaveState.conflict);
    expect(queue.conflicts.single.latest.value, 'Tên từ web');
    unawaited(queue.resolve(_name.join('.'), keepMine: true));
    await clock.pass(const Duration(seconds: 4));
    expect(server.text('vi')['name'], 'Tên từ điện thoại');
    expect(queue.saveState, SaveState.saved);
  });

  test('repeats a lost answer with the same key', () async {
    server.plan.add((attempt) {
      server.apply(attempt);
      return const ProjectUnknown();
    });
    queue.edit(_name, const Presence.of('Sổ tay'));
    await clock.pass(const Duration(seconds: 3));
    expect(server.sent, hasLength(2));
    expect(server.sent[0].idempotencyKey, server.sent[1].idempotencyKey);
    expect(server.applied, 1);
    expect(queue.saveState, SaveState.saved);
  });

  test('a restart sends the stored attempt once', () async {
    server.plan.add((attempt) {
      server.apply(attempt);
      return Completer<ProjectWriteResult>().future;
    });
    queue.edit(_name, const Presence.of('Sổ tay'));
    await clock.pass(const Duration(seconds: 1));
    await queue.stop();
    final restored = ProjectQueue.restored(
      journal.files.values.single,
      accountId: accountId,
      gateway: server,
      journal: journal,
      runtime: clock,
    )..start();
    await clock.pass(const Duration(seconds: 3));
    expect(server.applied, 1);
    expect(server.text('vi')['name'], 'Sổ tay');
    expect(restored.saveState, SaveState.saved);
    expect(journal.files, isEmpty);
    await restored.stop();
  });

  test('a refusal waits for a new edit or a retry', () async {
    server.plan.add((_) => const ProjectRefused('project_invalid'));
    queue.edit(_name, const Presence.of(''));
    await clock.pass(const Duration(minutes: 1));
    expect(server.sent, hasLength(1));
    expect(queue.saveState, SaveState.error);
    queue.edit(_name, const Presence.of('Sổ tay'));
    await clock.pass(const Duration(seconds: 2));
    expect(queue.saveState, SaveState.saved);
  });

  test('a full disk sends nothing', () async {
    journal.isFull = true;
    queue.edit(_name, const Presence.of('Sổ tay'));
    await clock.pass(const Duration(seconds: 3));
    expect(server.sent, isEmpty);
    expect(queue.saveState, SaveState.storageFailed);
    expect(queue.current.content['text'], isNot(server.project['text']));
  });
}
