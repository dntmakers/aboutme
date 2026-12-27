import 'dart:math' as math;

import '../document/document_view.dart';
import '../document/json.dart';
import '../document/resume.dart';
import 'intents.dart';

ResumeSnapshot applyIntent(ResumeSnapshot snapshot, EditIntent intent) {
  switch (intent) {
    case MetadataField(:final field, :final value):
      return snapshot.copyWith(
        metadata: field == 'title'
            ? snapshot.metadata.copyWith(title: value)
            : snapshot.metadata.copyWith(lng: value),
      );
    case PersonalField(:final path, :final value):
      return _withPersonal(
        snapshot,
        _withPresence(personalOf(snapshot.document), path, value),
      );
    case EntryFieldEdit(
      :final sectionKey,
      :final entryId,
      :final path,
      :final value,
    ):
      return _updateEntries(
        snapshot,
        sectionKey,
        (entries) => [
          for (final entry in entries)
            entry['id'] == entryId ? _withPresence(entry, path, value) : entry,
        ],
      );
    case EntryUpsert(:final sectionKey, :final entry):
      return _updateEntries(snapshot, sectionKey, (entries) {
        final known = entries.any((item) => item['id'] == entry['id']);
        return [
          for (final item in entries) item['id'] == entry['id'] ? entry : item,
          if (!known) entry,
        ];
      });
    case EntryDelete(:final sectionKey, :final entryId):
      return _updateEntries(
        snapshot,
        sectionKey,
        (entries) => [
          for (final entry in entries)
            if (entry['id'] != entryId) entry,
        ],
      );
    case EntryReorder(:final sectionKey, :final entryIds):
      return _updateEntries(snapshot, sectionKey, (entries) {
        final byId = {for (final entry in entries) entry['id']: entry};
        return [for (final id in entryIds) ?byId[id]];
      });
    case SectionMetadata(:final sectionKey, :final field, :final value):
      return _updateSection(
        snapshot,
        sectionKey,
        (section) => value == null
            ? withoutKey(section, field)
            : {...section, field: value},
      );
    case StructureIntent(:final commands):
      return commands.fold(snapshot, _applyStructure);
    case PhotoCropIntent(:final crop):
      final photo = photoOf(snapshot.document);
      if (photo == null) return snapshot;
      return _withPersonal(snapshot, {
        ...personalOf(snapshot.document),
        'photo': crop == null
            ? withoutKey(photo, 'crop')
            : {...photo, 'crop': crop},
      });
    case ProjectLinkEntry(:final sectionKey, :final entryId, :final projectId):
      return _updateSection(snapshot, sectionKey, (section) {
        if (section['sectionType'] != 'project') return section;
        return {
          ...section,
          'entries': [
            for (final entry in entriesOf(section))
              entry['id'] == entryId && entry['projectId'] == null
                  ? {...entry, 'projectId': projectId}
                  : entry,
          ],
        };
      });
    case ProjectLink():
    case ProjectRefresh():
      return snapshot;
  }
}

Json _withPresence(Json value, String key, Presence next) =>
    next.present ? {...value, key: next.value} : withoutKey(value, key);

ResumeSnapshot _withPersonal(ResumeSnapshot snapshot, Json personal) => snapshot
    .copyWith(document: {...snapshot.document, 'personalDetails': personal});

ResumeSnapshot _updateSection(
  ResumeSnapshot snapshot,
  String key,
  Json Function(Json section) update,
) {
  final section = sectionOf(snapshot.document, key);
  if (section == null) return snapshot;
  return snapshot.copyWith(
    document: {
      ...snapshot.document,
      'content': {...contentOf(snapshot.document), key: update(section)},
    },
  );
}

ResumeSnapshot _updateEntries(
  ResumeSnapshot snapshot,
  String key,
  List<Json> Function(List<Json> entries) update,
) => _updateSection(
  snapshot,
  key,
  (section) => {...section, 'entries': update(entriesOf(section))},
);

ResumeSnapshot _applyStructure(ResumeSnapshot snapshot, StructureEdit edit) {
  final document = snapshot.document;
  final placement = {
    for (final column in SectionColumn.values)
      column.name: columnKeys(document, column),
  };
  switch (edit) {
    case CreateSection(
      :final key,
      :final sectionType,
      :final column,
      :final index,
      :final displayName,
      :final iconKey,
    ):
      return snapshot.copyWith(
        document: _withPlacement({
          ...document,
          'content': {
            ...contentOf(document),
            key: {
              'sectionType': sectionType,
              'entries': const <Object?>[],
              'displayName': ?displayName,
              'iconKey': ?iconKey,
            },
          },
        }, _insert(placement, key, column, index)),
      );
    case DeleteSection(:final key):
      return snapshot.copyWith(
        document: _withPlacement({
          ...document,
          'content': withoutKey(contentOf(document), key),
        }, _remove(placement, key)),
      );
    case MoveSection(:final key, :final column, :final index):
      return snapshot.copyWith(
        document: _withPlacement(
          document,
          _insert(placement, key, column, index),
        ),
      );
    case ReorderColumn(:final column, :final keys):
      return snapshot.copyWith(
        document: _withPlacement(document, {...placement, column: keys}),
      );
  }
}

Map<String, List<String>> _remove(
  Map<String, List<String>> placement,
  String key,
) => {
  for (final MapEntry(key: column, value: keys) in placement.entries)
    column: [
      for (final candidate in keys)
        if (candidate != key) candidate,
    ],
};

Map<String, List<String>> _insert(
  Map<String, List<String>> placement,
  String key,
  String column,
  int index,
) {
  final without = _remove(placement, key);
  final target = [...?without[column]];
  target.insert(math.max(0, math.min(index, target.length)), key);
  return {...without, column: target};
}

Json _withPlacement(Json document, Map<String, List<String>> placement) {
  final customization = customizationOf(document);
  final layout = layoutOf(document);
  return {
    ...document,
    'customization': {
      ...customization,
      'layout': {
        ...layout,
        'sections': {...asJson(layout['sections']), ...placement},
      },
    },
  };
}
