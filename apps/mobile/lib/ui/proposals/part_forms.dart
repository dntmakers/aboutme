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
    'entryField' =>
      item.field == 'isHidden' ||
          item.field == 'projectId' ||
          _fieldOf(type, item.field) != null,
    'entry' => sides.every((side) => side == null || _entry(type, side)),
    'section' => sides.every((side) => side == null || _section(side)),
    'details' => sides.every(
      (side) =>
          side == null ||
          asList(side)
              .every((row) => _contactFields.containsAll(asJson(row).keys)),
    ),
    _ => true,
  };
}

EntryField? _fieldOf(String type, String? path) =>
    entryFields[type]?.where((field) => field.path == path).firstOrNull;

FieldKind? fieldKindOf(String type, String? path) => _fieldOf(type, path)?.kind;

bool _entry(String type, Object side) => asJson(side).keys.every(
  (key) =>
      key == 'id' ||
      key == 'isHidden' ||
      key == 'projectId' ||
      _fieldOf(type, key) != null,
);

bool _section(Object side) {
  final section = asJson(side);
  final type = section['sectionType'] as String? ?? '';
  final icon = section['iconKey'];
  return section.keys.every(_sectionFields.contains) &&
      entryFields.containsKey(type) &&
      (icon == null || icon == builtInSectionIcon(type)) &&
      asList(section['entries']).every((entry) => _entry(type, entry!));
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
