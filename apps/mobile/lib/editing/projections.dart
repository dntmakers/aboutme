import '../document/document_view.dart';
import '../document/json.dart';
import '../document/resume.dart';
import 'intents.dart';

class Projection {
  const Projection({required this.target, required this.context});

  factory Projection.fromJson(Json value) => Projection(
    target: Presence.fromJson(value['target']),
    context: {
      for (final MapEntry(:key, :value) in asJson(value['context']).entries)
        key: Presence.fromJson(value),
    },
  );

  final Presence target;
  final Map<String, Presence> context;

  Object? contextValue(String key) => context[key]?.value;

  Json toJson() => {
    'target': target.toJson(),
    'context': {
      for (final MapEntry(:key, :value) in context.entries) key: value.toJson(),
    },
  };

  @override
  bool operator ==(Object other) {
    if (other is! Projection || other.target != target) return false;
    if (other.context.length != context.length) return false;
    return context.entries.every(
      (entry) => other.context[entry.key] == entry.value,
    );
  }

  @override
  int get hashCode => target.hashCode;
}

const List<String> _refreshedFields = [
  'projectId',
  'title',
  'subtitle',
  'link',
  'dates',
  'description',
];

Projection projectIntent(ResumeSnapshot snapshot, EditIntent intent) {
  final document = snapshot.document;
  switch (intent) {
    case MetadataField(:final field):
      return _common(
        Presence.of(
          field == 'title' ? snapshot.metadata.title : snapshot.metadata.lng,
        ),
        snapshot,
      );
    case PersonalField(:final path):
      return _common(Presence.at(personalOf(document), path), snapshot);
    case EntryFieldEdit(:final sectionKey, :final entryId, :final path):
      return _section(
        Presence.at(findEntry(document, entryId)?.entry, path),
        snapshot,
        sectionKey,
        entryId,
      );
    case EntryUpsert(:final sectionKey, :final entryId):
    case EntryDelete(:final sectionKey, :final entryId):
      return _section(
        Presence.of(findEntry(document, entryId)?.entry),
        snapshot,
        sectionKey,
        entryId,
      );
    case EntryReorder(:final sectionKey):
      final section = sectionOf(document, sectionKey);
      return _section(
        Presence.of(
          section == null
              ? null
              : [for (final entry in entriesOf(section)) entry['id']],
        ),
        snapshot,
        sectionKey,
      );
    case SectionMetadata(:final sectionKey, :final field):
      return _section(
        Presence.at(sectionOf(document, sectionKey), field),
        snapshot,
        sectionKey,
      );
    case StructureIntent():
      return _structure(snapshot, intent);
    case PhotoCropIntent():
      final photo = photoOf(document);
      return Projection(
        target: Presence.at(photo, 'crop'),
        context: {
          ..._commonContext(snapshot),
          'photoKey': Presence.at(photo, 'key'),
        },
      );
    case ProjectLink(:final projectId):
      return _common(
        Presence.of(linkedEntry(document, projectId) != null),
        snapshot,
      );
    case ProjectLinkEntry(:final sectionKey, :final entryId):
      return _section(
        Presence.at(findEntry(document, entryId)?.entry, 'projectId'),
        snapshot,
        sectionKey,
        entryId,
      );
    case ProjectRefresh(:final sectionKey, :final entryId):
      final entry = findEntry(document, entryId)?.entry;
      return _section(
        entry == null
            ? const Presence.absent()
            : Presence.of({
                for (final key in _refreshedFields)
                  if (entry.containsKey(key)) key: entry[key],
              }),
        snapshot,
        sectionKey,
        entryId,
      );
  }
}

Map<String, Presence> _commonContext(ResumeSnapshot snapshot) => {
  'resumeId': Presence.of(snapshot.metadata.id),
  'schemaVersion': Presence.of(snapshot.document['schemaVersion']),
};

Projection _common(Presence target, ResumeSnapshot snapshot) =>
    Projection(target: target, context: _commonContext(snapshot));

Projection _section(
  Presence target,
  ResumeSnapshot snapshot,
  String sectionKey, [
  String? entryId,
]) => Projection(
  target: target,
  context: {
    ..._commonContext(snapshot),
    'sectionKey': Presence.of(sectionKey),
    'sectionType': Presence.of(
      sectionOf(snapshot.document, sectionKey)?['sectionType'],
    ),
    if (entryId != null) ...{
      'entryId': Presence.of(entryId),
      'membership': Presence.of(
        findEntry(snapshot.document, entryId)?.sectionKey,
      ),
    },
  },
);

Projection _structure(ResumeSnapshot snapshot, StructureIntent intent) {
  final document = snapshot.document;
  final changed = <String>{};
  final moved = <String>{};
  for (final command in intent.commands) {
    switch (command) {
      case CreateSection(:final key):
      case DeleteSection(:final key):
        changed.add(key);
      case MoveSection(:final key):
        moved.add(key);
      case ReorderColumn(:final keys):
        moved.addAll(keys);
    }
  }
  final content = contentOf(document);
  return Projection(
    target: Presence.of({
      'placement': {
        for (final column in SectionColumn.values)
          column.name: columnKeys(document, column),
      },
      'sections': [
        for (final key in changed)
          {'key': key, 'value': Presence.at(content, key).toJson()},
      ],
    }),
    context: {
      ..._commonContext(snapshot),
      for (final column in SectionColumn.values)
        for (final key in columnKeys(document, column))
          if (!changed.contains(key))
            '${moved.contains(key) ? 'section' : 'untouched'}:$key:type':
                Presence.of(sectionOf(document, key)?['sectionType']),
    },
  );
}
