import 'dart:convert';
import 'dart:io';

import 'package:aboutme/document/document_view.dart';
import 'package:aboutme/document/json.dart';
import 'package:aboutme/document/resume.dart';
import 'package:aboutme/editing/attempt.dart';
import 'package:aboutme/editing/gateway.dart';
import 'package:aboutme/editing/intents.dart';
import 'package:aboutme/editing/journal.dart';
import 'package:aboutme/editing/reconcile.dart';
import 'package:aboutme/editing/resume_queue.dart';
import 'package:flutter_test/flutter_test.dart';

import '../support/fake_gateway.dart';
import '../support/fake_runtime.dart';
import '../support/memory.dart';
import '../support/samples.dart';

const String queueFixtures = '../web/test/editor/fixtures/queue';

class _Server extends FakeGateway {
  _Server(this._clock, {super.document, super.revision});

  final FakeRuntime _clock;
  final List<String> log = [];
  final List<DateTime> times = [];
  final List<Json> answers = [];
  final List<Json> failedReads = [];
  bool isOffline = false;

  void changeElsewhere(Json values) => editElsewhere((document) {
    for (final MapEntry(:key, :value) in values.entries) {
      switch (key) {
        case 'fullName' || 'headline':
          asJson(document['personalDetails'])[key] = value;
        case 'entries':
          final entries = asList(
            asJson(asJson(document['content'])['work'])['entries'],
          );
          for (final change in asJson(value).entries) {
            entries.removeWhere((entry) {
              final fields = asJson(entry);
              if (fields['id'] != change.key) return false;
              fields['jobTitle'] = change.value;
              return change.value == null;
            });
          }
        default:
          throw StateError('unknown change $key');
      }
    }
  });

  @override
  Future<WriteResult> dispatch(FrozenAttempt attempt) async {
    sent.add(attempt);
    log.add('write');
    times.add(_clock.now());
    if (isOffline) return const WriteUnknown(transport: true);
    if (answers.isEmpty) return apply(attempt);
    final answer = answers.removeAt(0);
    final change = answer['change'];
    if (change != null) changeElsewhere(asJson(change));
    switch (answer['kind']) {
      case 'normal':
        return apply(attempt);
      case 'lost':
        apply(attempt);
        return const WriteUnknown(transport: true);
      case 'unreachable':
        return const WriteUnknown(transport: true);
      case 'serverError':
        return const WriteUnknown(transport: false);
      case 'rateLimited':
        return WriteDeferred(
          Duration(milliseconds: readInt(answer, 'retryAfterMs')),
        );
      case 'invalid':
        return const WriteInvalid([FieldIssue(path: '', code: 'invalid')]);
      case 'sessionLost':
        return const WriteSessionLost();
      case 'keyReused':
        return const WriteKeyReused();
      default:
        throw StateError('unknown answer ${answer['kind']}');
    }
  }

  @override
  Future<ReadResult> read(String resumeId, {String? knownRevision}) {
    log.add('read');
    if (isOffline) {
      return Future.value(const ReadFailed(transport: true));
    }
    if (failedReads.isNotEmpty) {
      expect(failedReads.removeAt(0)['kind'], 'failed');
      return Future.value(const ReadFailed());
    }
    return super.read(resumeId, knownRevision: knownRevision);
  }
}

class _App {
  _App(Json start) : clock = FakeRuntime() {
    final document = minimalDocument();
    asJson(document['personalDetails'])
      ..['fullName'] = start['fullName']
      ..['headline'] = start['headline'];
    document['content'] = {
      'work': {
        'sectionType': 'work',
        'entries': [
          for (final entry in asJson(start['entries']).entries)
            {'id': entry.key, 'jobTitle': entry.value},
        ],
      },
    };
    asJson(asJson(document['customization'])['layout'])['sections'] = {
      'main': ['work'],
      'sidebar': <Object?>[],
    };
    server = _Server(
      clock,
      document: document,
      revision: int.parse(readString(start, 'revision')),
    );
    server.resume['title'] = start['title'];
    queue = ResumeQueue(
      accepted: server.accepted,
      accountId: accountId,
      gateway: server,
      journal: journal,
      runtime: clock,
    );
  }

  final FakeRuntime clock;
  late final _Server server;
  MemoryJournal journal = MemoryJournal();
  late ResumeQueue queue;

  Future<void> take(Json step) async {
    final MapEntry(:key, :value) = step.entries.first;
    switch (key) {
      case 'edit':
        expect(
          queue.edit(EditIntent.fromJson(asJson(value))),
          EditOutcome.queued,
        );
      case 'pass':
        await clock.pass(Duration(milliseconds: value! as int));
      case 'answers':
        server.answers.addAll(asList(value).map(asJson));
      case 'reads':
        server.failedReads.addAll(asList(value).map(asJson));
      case 'change':
        server.changeElsewhere(asJson(value));
      case 'offline':
        server.isOffline = value! as bool;
      case 'retry':
        await _start(queue.retry());
      case 'choose':
        final conflict = queue.conflicts.first.id;
        await _start(
          value == 'mine'
              ? queue.applyMine(conflict, const ApplyValue())
              : queue.acceptLatest(conflict),
        );
      case 'signIn':
        server.accountId = value == 'same' ? accountId : otherAccountId;
        await _start(queue.resumeSession());
      case 'restart':
        await _restart();
      case 'check':
        if (step['only'] != 'web') _check(asJson(value));
      default:
        throw StateError('unknown step $key');
    }
  }

  Future<void> _start(Future<void> action) async {
    action.ignore();
    await idle();
  }

  Future<void> _restart() async {
    final kept = {...journal.files};
    await queue.stop();
    journal = MemoryJournal()..files.addAll(kept);
    queue = kept.isEmpty
        ? ResumeQueue(
            accepted: server.accepted,
            accountId: accountId,
            gateway: server,
            journal: journal,
            runtime: clock,
          )
        : ResumeQueue.restored(
            StoredJournal.decode(kept.values.single),
            gateway: server,
            journal: journal,
            runtime: clock,
          );
    queue.start();
  }

  void _check(Json wanted) {
    for (final MapEntry(:key, :value) in wanted.entries) {
      expect(_seen(key, value), value, reason: key);
    }
  }

  Object? _seen(String key, Object? wanted) => switch (key) {
    'state' => switch (queue.saveState) {
      SaveState.recording || SaveState.unsaved => 'unsaved',
      final state => state.name,
    },
    'queued' => queue.unsent.length,
    'conflicts' => queue.conflicts.length,
    'alert' => queue.heldTooLong,
    'sent' => server.sent.length,
    'keys' => {for (final sent in server.sent) sent.idempotencyKey}.length,
    'ifMatch' => [
      for (final sent in server.sent)
        sent.ifMatch.replaceAll(RegExp('[^0-9]'), ''),
    ],
    'gaps' => [
      for (var at = 1; at < server.times.length; at += 1)
        server.times[at].difference(server.times[at - 1]).inMilliseconds,
    ],
    'log' => server.log,
    'shown' => _values(queue.current, asJson(wanted)),
    'server' => _values(server.accepted, asJson(wanted)),
    _ => throw StateError('unknown check $key'),
  };

  Json _values(ResumeSnapshot from, Json wanted) => {
    for (final key in wanted.keys)
      key: switch (key) {
        'title' => from.metadata.title,
        'revision' => (from as AcceptedResume).revision,
        'entries' => {
          for (final entry in entriesOf(sectionOf(from.document, 'work')!))
            entry['id']! as String: entry['jobTitle'],
        },
        _ => asJson(from.document['personalDetails'])[key],
      },
  };
}

void main() {
  final files =
      Directory(queueFixtures)
          .listSync()
          .whereType<File>()
          .where((file) => file.path.endsWith('.json'))
          .toList()
        ..sort((left, right) => left.path.compareTo(right.path));

  test('the shared cases are there', () {
    expect(files, hasLength(greaterThanOrEqualTo(10)));
  });

  for (final file in files) {
    final fixture = asJson(jsonDecode(file.readAsStringSync()));
    group(file.uri.pathSegments.last, () {
      for (final item in asList(fixture['cases']).map(asJson)) {
        test(readString(item, 'name'), () async {
          final app = _App(asJson(fixture['start']));
          addTearDown(() => app.queue.stop());
          for (final step in asList(item['steps']).map(asJson)) {
            await app.take(step);
          }
        });
      }
    });
  }
}
