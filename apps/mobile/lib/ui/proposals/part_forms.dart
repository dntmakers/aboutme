import '../../document/fields.dart';
import '../../document/json.dart';
import '../../l10n/generated/messages.dart';
import '../../repositories/proposals.dart';
import '../resume/section_labels.dart';

const Set<String> _shownKinds = {
  'title',
  'language',
  'fullName',
  'headline',
  'sectionName',
  'details',
  'photo',
  'photoCrop',
  'structure',
  'entryOrder',
  'section',
  'entry',
  'entryField',
};

const Set<String> _sectionFields = {
  'sectionType',
  'displayName',
  'iconKey',
  'entries',
};

const Set<String> _contactFields = {
  'id',
  'type',
  'value',
  'label',
  'display',
  'isHidden',
};

bool canShow(ProposalChange change) => change.items.every(canShowItem);

bool canShowItem(ProposalItem item) {
  if (!_shownKinds.contains(item.kind)) return false;
  final type = item.sectionType ?? '';
  final sides = [item.current, item.proposed];
  return switch (item.kind) {
    'entryField' => sides.every((side) => _value(type, item.field, side)),
    'entry' => sides.every((side) => side == null || _entry(type, side)),
    'section' => sides.every((side) => side == null || _section(side)),
    'details' => sides.every(
      (side) => side == null || side is List && side.every(_contact),
    ),
    _ => true,
  };
}

EntryField? _fieldOf(String type, String? path) =>
    entryFields[type]?.where((field) => field.path == path).firstOrNull;

FieldKind? fieldKindOf(String type, String? path) => _fieldOf(type, path)?.kind;

bool _value(String type, String? path, Object? value) {
  final kind = fieldKindOf(type, path);
  return switch (path) {
    'isHidden' => value is bool?,
    'id' || 'projectId' => value is String?,
    _ => switch (kind) {
      null => false,
      _ when value == null => true,
      FieldKind.text || FieldKind.link || FieldKind.richText => value is String,
      FieldKind.level => value is int,
      FieldKind.yearMonth => _yearMonth(value),
      FieldKind.dateRange => _dateRange(value),
    },
  };
}

bool _yearMonth(Object? value) =>
    value is Json && value['y'] is int && value['m'] is int?;

bool _dateRange(Object? value) =>
    value is Json &&
    _yearMonth(value['start']) &&
    (value['end'] == null || _yearMonth(value['end'])) &&
    value['present'] is bool?;

bool _contact(Object? row) =>
    row is Json &&
    _contactFields.containsAll(row.keys) &&
    row['type'] is String &&
    row['isHidden'] is bool? &&
    const ['value', 'label', 'display'].every((key) => row[key] is String?);

bool _entry(String type, Object? side) =>
    side is Json &&
    side.entries.every((field) => _value(type, field.key, field.value));

bool _section(Object? side) {
  if (side is! Json) return false;
  final type = side['sectionType'];
  final icon = side['iconKey'];
  final entries = side['entries'];
  return side.keys.every(_sectionFields.contains) &&
      type is String &&
      entryFields.containsKey(type) &&
      side['displayName'] is String? &&
      (icon == null || icon == builtInSectionIcon(type)) &&
      entries is List &&
      entries.every((entry) => _entry(type, entry));
}

String partSectionName(Messages messages, ProposalItem item) =>
    item.sectionName.trim().isEmpty
    ? sectionTypeName(messages, item.sectionType ?? '')
    : item.sectionName.trim();

String partEntryName(Messages messages, ProposalItem item) =>
    item.entryLabel.trim().isEmpty
    ? messages.proposalsEntryUntitled
    : item.entryLabel.trim();

String changeTitle(Messages messages, ProposalChange change) {
  final items = change.items;
  bool all(Set<String> kinds) =>
      items.every((item) => kinds.contains(item.kind));
  final first = items.first;
  final entries = {
    for (final item in items) '${item.sectionKey}/${item.entryId}',
  };
  if (items.every((item) => item.hasEntry) &&
      entries.length == 1 &&
      items.every((item) => item.kind != 'entry' || item.current != null)) {
    return messages.proposalsTitleEntry(
      partSectionName(messages, first),
      partEntryName(messages, first),
    );
  }
  if (all(const {'section', 'structure'})) return messages.editorStructure;
  if (all(const {'title', 'language'})) return messages.proposalsTitleMetadata;
  if (all(const {'fullName', 'headline', 'details'})) {
    return messages.editorPersonalDetails;
  }
  if (all(const {'customization'})) return messages.editorDesign;
  if (all(const {'photo', 'photoCrop'})) return messages.editorPhoto;
  final sections = {for (final item in items) item.sectionKey};
  if (sections.length == 1 && sections.single != null) {
    return partSectionName(messages, first);
  }
  return messages.proposalsTitleSeveral;
}

String refName(Messages messages, Object? ref) {
  final fields = asJson(ref);
  if (!fields.containsKey('sectionType')) {
    final label = (fields['label'] as String? ?? '').trim();
    return label.isEmpty ? messages.proposalsEntryUntitled : label;
  }
  return sectionName(messages, fields);
}

String refId(Object? ref) {
  final fields = asJson(ref);
  return (fields['key'] ?? fields['id'])! as String;
}

bool onlyInsertsAndDeletes(List<Object?> current, List<Object?> proposed) {
  final before = [for (final ref in current) refId(ref)];
  final after = [for (final ref in proposed) refId(ref)];
  final kept = before.where(after.contains).join('\n');
  return kept == after.where(before.contains).join('\n');
}
