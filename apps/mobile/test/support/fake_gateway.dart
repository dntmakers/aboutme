import 'dart:async';
import 'dart:convert';

import 'package:aboutme/document/json.dart';
import 'package:aboutme/document/resume.dart';
import 'package:aboutme/editing/attempt.dart';
import 'package:aboutme/editing/gateway.dart';

import 'samples.dart';

typedef Answer = FutureOr<WriteResult> Function(FrozenAttempt attempt);

class FakeGateway implements ResumeGateway {
  FakeGateway({Json? document, int revision = 4})
    : resume = resumeJson(document: document, revision: revision);

  final Json resume;
  final List<FrozenAttempt> sent = [];
  final Map<String, int> applied = {};
  final Map<String, WriteResult> _answered = {};
  final List<Answer> plan = [];
  final List<ReadResult> readPlan = [];
  int reads = 0;

  @override
  String? accountId = '10000000-0000-4000-8000-000000000001';

  AcceptedResume get accepted => AcceptedResume.fromJson(copyOf(resume));

  int get revision => int.parse(resume['revision']! as String);

  Json get document => asJson(resume['document']);

  Json get personal => asJson(document['personalDetails']);

  void editElsewhere(void Function(Json document) change) {
    change(document);
    resume['revision'] = '${revision + 1}';
  }

  WriteResult apply(FrozenAttempt attempt) {
    final kept = _answered[attempt.idempotencyKey];
    if (kept != null) return kept;
    if (attempt.ifMatch != '"r$revision"') {
      return WriteStale(document: copyOf(document), revision: '$revision');
    }
    final body = attempt.body == null
        ? const <String, Object?>{}
        : asJson(jsonDecode(attempt.body!));
    switch (attempt.operation) {
      case MutationOperation.updateResumeMetadata:
        resume.addAll(body);
      case MutationOperation.updateResumePersonalDetails:
        document['personalDetails'] = {...body, 'photo': ?personal['photo']};
      case MutationOperation.upsertResumeEntry:
        final entry = asJson(body['entry']);
        final entries = _entries(attempt.sectionKey!);
        final at = entries.indexWhere(
          (item) => asJson(item)['id'] == entry['id'],
        );
        if (at < 0) {
          entries.add(entry);
        } else {
          entries[at] = entry;
        }
      case MutationOperation.deleteResumeEntry:
        _entries(attempt.sectionKey!)
            .removeWhere((item) => asJson(item)['id'] == attempt.entryId);
      case MutationOperation.updateResumeSection:
      case MutationOperation.updateResumeStructure:
      case MutationOperation.updateResumePhotoCrop:
      case MutationOperation.linkResumeProject:
      case MutationOperation.refreshResumeProjectEntry:
        break;
    }
    resume['revision'] = '${revision + 1}';
    applied.update(
      attempt.idempotencyKey,
      (count) => count + 1,
      ifAbsent: () => 1,
    );
    return _answered[attempt.idempotencyKey] =
        attempt.operation == MutationOperation.deleteResumeEntry
        ? WriteChildAcknowledged('$revision')
        : WriteComplete(accepted);
  }

  List<Object?> _entries(String key) =>
      asList(asJson(asJson(document['content'])[key])['entries']);

  @override
  Future<WriteResult> dispatch(FrozenAttempt attempt) async {
    sent.add(attempt);
    if (plan.isNotEmpty) return plan.removeAt(0)(attempt);
    return apply(attempt);
  }

  @override
  Future<ReadResult> read(String resumeId, {String? knownRevision}) async {
    reads += 1;
    if (readPlan.isNotEmpty) return readPlan.removeAt(0);
    if (knownRevision == '$revision') return const ReadUnchanged();
    return ReadComplete(accepted);
  }
}
