import '../document/json.dart';

class Presence {
  const Presence.absent() : present = false, value = null;

  const Presence.of(this.value) : present = true;

  factory Presence.at(Json? value, String key) =>
      value == null || !value.containsKey(key)
      ? const Presence.absent()
      : Presence.of(value[key]);

  factory Presence.fromJson(Object? value) {
    final fields = asJson(value, 'presence');
    return readBool(fields, 'present')
        ? Presence.of(fields['value'])
        : const Presence.absent();
  }

  final bool present;
  final Object? value;

  Json toJson() => {'present': present, if (present) 'value': value};

  @override
  bool operator ==(Object other) =>
      other is Presence &&
      other.present == present &&
      jsonEquals(other.value, value);

  @override
  int get hashCode => present.hashCode;
}

sealed class StructureEdit {
  const StructureEdit();

  factory StructureEdit.fromJson(Json value) => switch (value['op']) {
    'createSection' => CreateSection(
      key: readString(value, 'key'),
      sectionType: readString(value, 'sectionType'),
      column: readString(value, 'column'),
      index: readInt(value, 'index'),
      displayName: readOptionalString(value, 'displayName'),
      iconKey: readOptionalString(value, 'iconKey'),
    ),
    'deleteSection' => DeleteSection(readString(value, 'key')),
    'moveSection' => MoveSection(
      key: readString(value, 'key'),
      column: readString(value, 'column'),
      index: readInt(value, 'index'),
    ),
    'reorderColumn' => ReorderColumn(
      column: readString(value, 'column'),
      keys: readStrings(value, 'keys'),
    ),
    _ => throw const JsonShapeException('unknown structure edit'),
  };

  Json toJson();
}

class CreateSection extends StructureEdit {
  const CreateSection({
    required this.key,
    required this.sectionType,
    required this.column,
    required this.index,
    this.displayName,
    this.iconKey,
  });

  final String key;
  final String sectionType;
  final String column;
  final int index;
  final String? displayName;
  final String? iconKey;

  @override
  Json toJson() => {
    'op': 'createSection',
    'key': key,
    'sectionType': sectionType,
    'column': column,
    'index': index,
    'displayName': ?displayName,
    'iconKey': ?iconKey,
  };
}

class DeleteSection extends StructureEdit {
  const DeleteSection(this.key);

  final String key;

  @override
  Json toJson() => {'op': 'deleteSection', 'key': key};
}

class MoveSection extends StructureEdit {
  const MoveSection({
    required this.key,
    required this.column,
    required this.index,
  });

  final String key;
  final String column;
  final int index;

  @override
  Json toJson() => {
    'op': 'moveSection',
    'key': key,
    'column': column,
    'index': index,
  };
}

class ReorderColumn extends StructureEdit {
  const ReorderColumn({required this.column, required this.keys});

  final String column;
  final List<String> keys;

  @override
  Json toJson() => {'op': 'reorderColumn', 'column': column, 'keys': keys};
}

sealed class EditIntent {
  const EditIntent();

  factory EditIntent.fromJson(Json value) => switch (value['kind']) {
    'metadataField' => MetadataField(
      readString(value, 'field'),
      readString(value, 'value'),
    ),
    'personalField' => PersonalField(
      readString(value, 'path'),
      Presence.fromJson(value['value']),
    ),
    'entryField' => EntryFieldEdit(
      sectionKey: readString(value, 'sectionKey'),
      entryId: readString(value, 'entryId'),
      path: readString(value, 'path'),
      value: Presence.fromJson(value['value']),
    ),
    'entryUpsert' => EntryUpsert(
      readString(value, 'sectionKey'),
      asJson(value['entry']),
    ),
    'entryDelete' => EntryDelete(
      readString(value, 'sectionKey'),
      readString(value, 'entryId'),
    ),
    'entryReorder' => EntryReorder(
      readString(value, 'sectionKey'),
      readStrings(value, 'entryIds'),
    ),
    'sectionMetadata' => SectionMetadata(
      readString(value, 'sectionKey'),
      readString(value, 'field'),
      readOptionalString(value, 'value'),
    ),
    'structure' => StructureIntent([
      for (final edit in asList(value['commands']))
        StructureEdit.fromJson(asJson(edit)),
    ]),
    'photoCrop' => PhotoCropIntent(
      value['crop'] == null ? null : asJson(value['crop']),
    ),
    'projectLink' => ProjectLink(readString(value, 'projectId')),
    'projectLinkEntry' => ProjectLinkEntry(
      sectionKey: readString(value, 'sectionKey'),
      entryId: readString(value, 'entryId'),
      projectId: readString(value, 'projectId'),
    ),
    'projectRefresh' => ProjectRefresh(
      readString(value, 'sectionKey'),
      readString(value, 'entryId'),
    ),
    _ => throw const JsonShapeException('unknown edit'),
  };

  String get kind;

  bool get coalesces => false;

  bool get isDeliberate => false;

  String targetKey(int sequence);

  Json toJson();
}

class MetadataField extends EditIntent {
  const MetadataField(this.field, this.value);

  final String field;
  final String value;

  @override
  String get kind => 'metadataField';

  @override
  bool get coalesces => true;

  @override
  String targetKey(int sequence) => 'metadata:$field';

  @override
  Json toJson() => {'kind': kind, 'field': field, 'value': value};
}

class PersonalField extends EditIntent {
  const PersonalField(this.path, this.value);

  final String path;
  final Presence value;

  @override
  String get kind => 'personalField';

  @override
  bool get coalesces => true;

  @override
  String targetKey(int sequence) => 'personal:$path';

  @override
  Json toJson() => {'kind': kind, 'path': path, 'value': value.toJson()};
}

class EntryFieldEdit extends EditIntent {
  const EntryFieldEdit({
    required this.sectionKey,
    required this.entryId,
    required this.path,
    required this.value,
  });

  final String sectionKey;
  final String entryId;
  final String path;
  final Presence value;

  @override
  String get kind => 'entryField';

  @override
  bool get coalesces => true;

  @override
  String targetKey(int sequence) => 'entry:$sectionKey:$entryId:$path';

  @override
  Json toJson() => {
    'kind': kind,
    'sectionKey': sectionKey,
    'entryId': entryId,
    'path': path,
    'value': value.toJson(),
  };
}

class EntryUpsert extends EditIntent {
  const EntryUpsert(this.sectionKey, this.entry);

  final String sectionKey;
  final Json entry;

  String get entryId => readString(entry, 'id');

  @override
  String get kind => 'entryUpsert';

  @override
  String targetKey(int sequence) => 'entry:$sectionKey:$entryId';

  @override
  Json toJson() => {'kind': kind, 'sectionKey': sectionKey, 'entry': entry};
}

class EntryDelete extends EditIntent {
  const EntryDelete(this.sectionKey, this.entryId);

  final String sectionKey;
  final String entryId;

  @override
  String get kind => 'entryDelete';

  @override
  String targetKey(int sequence) => 'entry:$sectionKey:$entryId';

  @override
  Json toJson() => {'kind': kind, 'sectionKey': sectionKey, 'entryId': entryId};
}

class EntryReorder extends EditIntent {
  const EntryReorder(this.sectionKey, this.entryIds);

  final String sectionKey;
  final List<String> entryIds;

  @override
  String get kind => 'entryReorder';

  @override
  bool get coalesces => true;

  @override
  String targetKey(int sequence) => 'section:$sectionKey:entryOrder';

  @override
  Json toJson() => {
    'kind': kind,
    'sectionKey': sectionKey,
    'entryIds': entryIds,
  };
}

class SectionMetadata extends EditIntent {
  const SectionMetadata(this.sectionKey, this.field, this.value);

  final String sectionKey;
  final String field;
  final String? value;

  @override
  String get kind => 'sectionMetadata';

  @override
  bool get coalesces => true;

  @override
  String targetKey(int sequence) => 'section:$sectionKey:$field';

  @override
  Json toJson() => {
    'kind': kind,
    'sectionKey': sectionKey,
    'field': field,
    'value': value,
  };
}

class StructureIntent extends EditIntent {
  const StructureIntent(this.commands);

  final List<StructureEdit> commands;

  @override
  String get kind => 'structure';

  @override
  String targetKey(int sequence) => 'structure:$sequence';

  @override
  Json toJson() => {
    'kind': kind,
    'commands': [for (final command in commands) command.toJson()],
  };
}

class PhotoCropIntent extends EditIntent {
  const PhotoCropIntent(this.crop);

  final Json? crop;

  @override
  String get kind => 'photoCrop';

  @override
  bool get coalesces => true;

  @override
  String targetKey(int sequence) => 'photo:crop';

  @override
  Json toJson() => {'kind': kind, 'crop': crop};
}

class ProjectLink extends EditIntent {
  const ProjectLink(this.projectId);

  final String projectId;

  @override
  String get kind => 'projectLink';

  @override
  bool get isDeliberate => true;

  @override
  String targetKey(int sequence) => 'project-link:$projectId';

  @override
  Json toJson() => {'kind': kind, 'projectId': projectId};
}

class ProjectLinkEntry extends EditIntent {
  const ProjectLinkEntry({
    required this.sectionKey,
    required this.entryId,
    required this.projectId,
  });

  final String sectionKey;
  final String entryId;
  final String projectId;

  @override
  String get kind => 'projectLinkEntry';

  @override
  bool get isDeliberate => true;

  @override
  String targetKey(int sequence) => 'entry:$sectionKey:$entryId:project-link';

  @override
  Json toJson() => {
    'kind': kind,
    'sectionKey': sectionKey,
    'entryId': entryId,
    'projectId': projectId,
  };
}

class ProjectRefresh extends EditIntent {
  const ProjectRefresh(this.sectionKey, this.entryId);

  final String sectionKey;
  final String entryId;

  @override
  String get kind => 'projectRefresh';

  @override
  bool get isDeliberate => true;

  @override
  String targetKey(int sequence) =>
      'entry:$sectionKey:$entryId:project-refresh';

  @override
  Json toJson() => {'kind': kind, 'sectionKey': sectionKey, 'entryId': entryId};
}
