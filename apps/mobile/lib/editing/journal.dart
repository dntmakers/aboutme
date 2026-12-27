import 'dart:convert';

import '../document/json.dart';
import '../document/resume.dart';
import 'attempt.dart';
import 'commands.dart';
import 'reconcile.dart';
import 'record.dart';

const int journalVersion = 1;
const int journalMaxBytes = 4 * 1024 * 1024;

class UnknownJournalVersion implements Exception {
  const UnknownJournalVersion(this.version);

  final Object? version;
}

class OtherAccountJournal implements Exception {
  const OtherAccountJournal();
}

class JournalFullException implements Exception {
  const JournalFullException();
}

abstract interface class JournalStore {
  Future<void> write(String resumeId, String contents);

  Future<void> remove(String resumeId);
}

class StoredJournal {
  const StoredJournal({required this.accountId, required this.record});

  factory StoredJournal.decode(String contents) {
    final value = asJson(jsonDecode(contents), 'journal');
    if (value['version'] != journalVersion) {
      throw UnknownJournalVersion(value['version']);
    }
    final account = readString(value, 'account');
    final resume = asJson(value['resume'], 'resume');
    final accepted = AcceptedResume.fromJson(asJson(resume['accepted']));
    if (accepted.metadata.id != readString(resume, 'id')) {
      throw const JsonShapeException('journal names another resume');
    }
    final commands = [
      for (final item in asList(value['commands']))
        EditCommand.fromJson(asJson(item)),
    ];
    final attempt = value['attempt'];
    final conflicts = [
      for (final item in asList(value['conflicts']))
        EditConflict.fromJson(asJson(item)),
    ];
    final held = attempt == null ? null : asJson(attempt);
    final record = ResumeRecord(accepted)
      ..pending = commands
      ..conflicts = conflicts
      ..readRequired = readBool(value, 'readRequired') || held == null
      ..attempt = held == null
          ? null
          : HeldAttempt.unknown(
              EditCommand.fromJson(asJson(held['command'])),
              FrozenAttempt.fromJson(asJson(held['frozen'])),
              UnknownReason.transport,
            );
    for (final command in [...commands, ?record.attempt?.command]) {
      if (command.accountId != account ||
          command.resumeId != accepted.metadata.id) {
        throw const JsonShapeException('journal mixes owners');
      }
    }
    record.replay();
    return StoredJournal(accountId: account, record: record);
  }

  final String accountId;
  final ResumeRecord record;

  static String encode(String accountId, ResumeRecord record) {
    final held = record.attempt;
    return jsonEncode({
      'version': journalVersion,
      'account': accountId,
      'resume': {
        'id': record.accepted.metadata.id,
        'schemaVersion': resumeSchemaVersion,
        'accepted': record.accepted.toJson(),
      },
      'commands': [for (final command in record.pending) command.toJson()],
      'attempt': held == null
          ? null
          : {'command': held.command.toJson(), 'frozen': held.attempt.toJson()},
      'conflicts': [for (final conflict in record.conflicts) conflict.toJson()],
      'readRequired': record.readRequired,
    });
  }
}

bool fitsJournal(String contents) =>
    contents.length <= journalMaxBytes &&
    utf8.encode(contents).length <= journalMaxBytes;
