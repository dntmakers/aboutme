import 'dart:convert';

import '../document/json.dart';
import 'track.dart';

const String newTrackId = 'new';
const int _version = 1;

enum TrackDraftProblem {
  changed,
  gone,
  projectDeleted,
  full,
  refused,
  uncertain,
}

class EarlierSend {
  const EarlierSend({
    required this.content,
    required this.key,
    required this.sentAt,
  });

  factory EarlierSend.fromJson(Json value) => EarlierSend(
    content: TrackContent.fromJson(asJson(value['content'], 'content')),
    key: readString(value, 'key'),
    sentAt: readTime(value, 'sentAt'),
  );

  final TrackContent content;
  final String key;
  final DateTime sentAt;

  Json toJson() => {
    'content': TrackDraft._full(content),
    'key': key,
    'sentAt': sentAt.toUtc().toIso8601String(),
  };
}

class TrackDraft {
  const TrackDraft({
    required this.id,
    required this.content,
    required this.updatedAt,
    this.entry,
    this.key,
    this.sentAt,
    this.earlier,
    this.problem,
  });

  factory TrackDraft.decode(String id, String source, String accountId) {
    final value = asJson(jsonDecode(source), 'draft');
    if (value['version'] != _version || value['account'] != accountId) {
      throw const JsonShapeException('draft of another account or version');
    }
    final entry = value['entry'];
    final fields = entry == null ? null : asJson(entry, 'entry');
    return TrackDraft(
      id: id,
      content: TrackContent.fromJson(asJson(value['content'], 'content')),
      updatedAt: readTime(value, 'updatedAt'),
      entry: fields == null
          ? null
          : TrackEntry(
              id: readString(fields, 'id'),
              revision: readString(fields, 'revision'),
              content: TrackContent.fromJson(asJson(fields['content'])),
              isFromAssistant: readBool(fields, 'isFromAssistant'),
              updatedAt: readTime(fields, 'updatedAt'),
            ),
      key: readOptionalString(value, 'key'),
      sentAt: readOptionalTime(value, 'sentAt'),
      earlier: value['earlier'] == null
          ? null
          : EarlierSend.fromJson(asJson(value['earlier'], 'earlier')),
      problem: TrackDraftProblem.values.asNameMap()[value['problem']],
    );
  }

  final String id;
  final TrackContent content;
  final DateTime updatedAt;
  final TrackEntry? entry;
  final String? key;
  final DateTime? sentAt;
  final EarlierSend? earlier;
  final TrackDraftProblem? problem;

  bool get isQueued => key != null;

  EarlierSend? get lastSend => switch ((key, sentAt)) {
    (final String key, final DateTime sentAt) => EarlierSend(
      content: content,
      key: key,
      sentAt: sentAt,
    ),
    _ => earlier,
  };

  String encode(String accountId) => jsonEncode({
    'version': _version,
    'account': accountId,
    'content': _full(content),
    'updatedAt': updatedAt.toUtc().toIso8601String(),
    'entry': switch (entry) {
      final TrackEntry entry => {
        'id': entry.id,
        'revision': entry.revision,
        'content': _full(entry.content),
        'isFromAssistant': entry.isFromAssistant,
        'updatedAt': entry.updatedAt.toUtc().toIso8601String(),
      },
      null => null,
    },
    'key': key,
    'sentAt': sentAt?.toUtc().toIso8601String(),
    'earlier': earlier?.toJson(),
    'problem': problem?.name,
  });

  TrackDraft sent(DateTime at) => TrackDraft(
    id: id,
    content: content,
    updatedAt: updatedAt,
    entry: entry,
    key: key,
    sentAt: sentAt ?? at,
    earlier: earlier,
  );

  TrackDraft basedOn(TrackEntry? entry, {String? key}) => TrackDraft(
    id: id,
    content: content,
    updatedAt: updatedAt,
    entry: entry,
    key: key ?? this.key,
    problem: problem,
  );

  TrackDraft under(String id) => TrackDraft(
    id: id,
    content: content,
    updatedAt: updatedAt,
    entry: entry,
    earlier: earlier,
    problem: problem,
  );

  TrackDraft stopped(TrackDraftProblem problem) => TrackDraft(
    id: id,
    content: problem == TrackDraftProblem.projectDeleted
        ? content.linkedTo(null)
        : content,
    updatedAt: updatedAt,
    entry: problem == TrackDraftProblem.gone ? null : entry,
    problem: problem,
  );

  static Json _full(TrackContent content) => {
    'date': content.date,
    'kind': content.kind.name,
    'title': content.title,
    'body': content.body,
    'technologies': content.technologies,
    'links': [
      for (final link in content.links) {'url': link.url, 'label': link.label},
    ],
    'projectId': content.projectId,
  };
}
