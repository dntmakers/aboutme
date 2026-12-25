import 'json.dart';

enum SectionColumn { main, sidebar }

class PlacedSection {
  const PlacedSection({
    required this.key,
    required this.column,
    required this.index,
    required this.fields,
  });

  final String key;
  final SectionColumn column;
  final int index;
  final Json fields;

  String get type => fields['sectionType']! as String;

  String? get displayName => fields['displayName'] as String?;

  String? get iconKey => fields['iconKey'] as String?;

  List<Json> get entries => entriesOf(fields);
}

class EntryLocation {
  const EntryLocation({required this.sectionKey, required this.entry});

  final String sectionKey;
  final Json entry;

  String get entryId => entry['id']! as String;
}

Json contentOf(Json document) => asJson(document['content']);

Json personalOf(Json document) => asJson(document['personalDetails']);

Json customizationOf(Json document) => asJson(document['customization']);

Json layoutOf(Json document) => asJson(customizationOf(document)['layout']);

int columnsOf(Json document) => layoutOf(document)['columns'] as int? ?? 1;

List<String> columnKeys(Json document, SectionColumn column) =>
    readStrings(asJson(layoutOf(document)['sections']), column.name);

Json? sectionOf(Json document, String key) {
  final section = contentOf(document)[key];
  return section == null ? null : asJson(section);
}

List<Json> entriesOf(Json section) => [
  for (final entry in asList(section['entries'])) asJson(entry),
];

List<PlacedSection> placedSections(Json document) => [
  for (final column in SectionColumn.values)
    for (final (index, key) in columnKeys(document, column).indexed)
      if (sectionOf(document, key) case final Json fields)
        PlacedSection(key: key, column: column, index: index, fields: fields),
];

EntryLocation? findEntry(Json document, String entryId) {
  for (final section in placedSections(document)) {
    for (final entry in section.entries) {
      if (entry['id'] == entryId) {
        return EntryLocation(sectionKey: section.key, entry: entry);
      }
    }
  }
  return null;
}

Json? entryIn(Json document, String sectionKey, String entryId) {
  final section = sectionOf(document, sectionKey);
  if (section == null) return null;
  for (final entry in entriesOf(section)) {
    if (entry['id'] == entryId) return entry;
  }
  return null;
}

EntryLocation? linkedEntry(Json document, String projectId) {
  for (final MapEntry(:key, :value) in contentOf(document).entries) {
    for (final entry in entriesOf(asJson(value))) {
      if (entry['projectId'] == projectId) {
        return EntryLocation(sectionKey: key, entry: entry);
      }
    }
  }
  return null;
}

Set<String> linkedProjectIds(Json document) => {
  for (final section in contentOf(document).values)
    for (final entry in entriesOf(asJson(section)))
      if (entry['projectId'] case final String id) id,
};

List<Json> contactsOf(Json document) {
  final details = personalOf(document)['details'];
  return details == null
      ? const []
      : [for (final detail in asList(details)) asJson(detail)];
}

Json? photoOf(Json document) {
  final photo = personalOf(document)['photo'];
  return photo == null ? null : asJson(photo);
}

String entryLabel(String sectionType, Json entry) {
  final keys = switch (sectionType) {
    'work' => const ['jobTitle', 'employer'],
    'education' => const ['degree', 'school'],
    'skill' || 'language' => const ['name'],
    'certificate' || 'project' || 'custom' => const ['title'],
    _ => const <String>[],
  };
  for (final key in keys) {
    final value = entry[key];
    if (value is String && value.trim().isNotEmpty) return value.trim();
  }
  return '';
}

String entryDetail(String sectionType, Json entry) {
  final key = switch (sectionType) {
    'work' => 'employer',
    'education' => 'school',
    'certificate' => 'issuer',
    'project' || 'custom' => 'subtitle',
    _ => null,
  };
  final value = key == null ? null : entry[key];
  final detail = value is String ? value.trim() : '';
  return detail == entryLabel(sectionType, entry) ? '' : detail;
}
