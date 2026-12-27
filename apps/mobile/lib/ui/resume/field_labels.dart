import '../../document/dates.dart';
import '../../document/document_view.dart';
import '../../document/json.dart';
import '../../document/rich_text.dart';
import '../../editing/gateway.dart';
import '../../editing/intents.dart';
import '../../l10n/generated/messages.dart';
import '../core/formats.dart';
import 'section_labels.dart';

String entryFieldLabel(Messages messages, String type, String path) => switch ((
  type,
  path,
)) {
  ('profile', 'text') => messages.fieldsEntryProfileText,
  ('work', 'jobTitle') => messages.fieldsEntryWorkJobTitle,
  ('work', 'employer') => messages.fieldsEntryWorkEmployer,
  ('work', 'employerLink') => messages.fieldsEntryWorkEmployerLink,
  ('work', 'city') => messages.fieldsEntryWorkCity,
  ('work', 'country') => messages.fieldsEntryWorkCountry,
  ('work', 'description') => messages.fieldsEntryWorkDescription,
  ('education', 'degree') => messages.fieldsEntryEducationDegree,
  ('education', 'school') => messages.fieldsEntryEducationSchool,
  ('education', 'schoolLink') => messages.fieldsEntryEducationSchoolLink,
  ('education', 'city') => messages.fieldsEntryEducationCity,
  ('education', 'country') => messages.fieldsEntryEducationCountry,
  ('education', 'description') => messages.fieldsEntryEducationDescription,
  ('skill', 'name') => messages.fieldsEntrySkillName,
  ('skill', 'level') => messages.fieldsEntrySkillLevel,
  ('skill', 'infoHtml') => messages.fieldsEntrySkillInfoHtml,
  ('language', 'name') => messages.fieldsEntryLanguageName,
  ('language', 'level') => messages.fieldsEntryLanguageLevel,
  ('certificate', 'title') => messages.fieldsEntryCertificateTitle,
  ('certificate', 'titleLink') => messages.fieldsEntryCertificateTitleLink,
  ('certificate', 'issuer') => messages.fieldsEntryCertificateIssuer,
  ('certificate', 'date') => messages.fieldsEntryCertificateDate,
  ('certificate', 'description') => messages.fieldsEntryCertificateDescription,
  ('project', 'title') => messages.fieldsEntryProjectTitle,
  ('project', 'subtitle') => messages.fieldsEntryProjectSubtitle,
  ('project', 'link') => messages.fieldsEntryProjectLink,
  ('project', 'description') => messages.fieldsEntryProjectDescription,
  ('custom', 'title') => messages.fieldsEntryCustomTitle,
  ('custom', 'titleLink') => messages.fieldsEntryCustomTitleLink,
  ('custom', 'subtitle') => messages.fieldsEntryCustomSubtitle,
  ('custom', 'city') => messages.fieldsEntryCustomCity,
  ('custom', 'description') => messages.fieldsEntryCustomDescription,
  (_, 'dates') => messages.fieldsDatesDateRange,
  (_, 'isHidden') => messages.entryHideSwitch,
  _ => path,
};

String personalFieldLabel(Messages messages, String path) => switch (path) {
  'fullName' => messages.fieldsPersonalFullName,
  'headline' => messages.fieldsPersonalHeadline,
  'details' => messages.fieldsPersonalContactDetails,
  _ => messages.editorPersonalDetails,
};

String contactTypeName(Messages messages, String type) => switch (type) {
  'email' => messages.fieldsPersonalEmail,
  'phone' => messages.fieldsPersonalPhone,
  'location' => messages.fieldsPersonalLocation,
  'website' => messages.fieldsPersonalWebsite,
  'linkedin' => messages.fieldsPersonalLinkedin,
  'github' => messages.fieldsPersonalGithub,
  'twitter' => messages.fieldsPersonalTwitter,
  _ => messages.fieldsPersonalCustom,
};

String levelName(Messages messages, String type, int level) =>
    switch ((type == 'language', level)) {
      (true, 0) => messages.fieldsLevelsLanguage0,
      (true, 1) => messages.fieldsLevelsLanguage1,
      (true, 2) => messages.fieldsLevelsLanguage2,
      (true, 3) => messages.fieldsLevelsLanguage3,
      (true, 4) => messages.fieldsLevelsLanguage4,
      (true, 5) => messages.fieldsLevelsLanguage5,
      (false, 0) => messages.fieldsLevelsSkill0,
      (false, 1) => messages.fieldsLevelsSkill1,
      (false, 2) => messages.fieldsLevelsSkill2,
      (false, 3) => messages.fieldsLevelsSkill3,
      (false, 4) => messages.fieldsLevelsSkill4,
      (false, 5) => messages.fieldsLevelsSkill5,
      _ => messages.fieldsLevelsUnset,
    };

String dateRangeText(Formats formats, Object? value) {
  final range = DateRangeDraft.fromJson(value);
  if (range.isEmpty) return '';
  final end = range.present
      ? formats.messages.fieldsDatesPresent
      : formats.yearMonth(range.end);
  final start = formats.yearMonth(range.start);
  return start == end || end.isEmpty ? start : '$start – $end';
}

String contactText(Messages messages, Json contact) {
  final type = contactTypeName(messages, contact['type'] as String? ?? '');
  final label = contact['label'] as String? ?? '';
  return '$type: ${contact['value'] ?? ''}${label.isEmpty ? '' : ' ($label)'}';
}

String fieldValueText(
  Formats formats,
  String type,
  String path,
  Object? value,
) {
  if (value == null) return '';
  final messages = formats.messages;
  return switch (path) {
    'dates' => dateRangeText(formats, value),
    'date' => formats.yearMonth(YearMonth.fromJson(asJson(value))),
    'level' => levelName(messages, type, value as int),
    'isHidden' =>
      value == true ? messages.proposalsHidden : messages.proposalsShown,
    _ when value is String =>
      value.startsWith('<') ? RichTextDocument.parse(value).plainText : value,
    _ => '$value',
  };
}

String issueText(Messages messages, FieldIssue issue) => switch (issue.code) {
  'required' => messages.editorIssueRequired,
  'too_long' || 'too_many' || 'limit' => messages.editorIssueLimit,
  'invalid_format' || 'invalid' || 'format' => messages.editorIssueFormat,
  _ => messages.editorIssueGeneric,
};

String editTarget(Messages messages, Json document, EditIntent intent) {
  String section(String key) => nameOfSection(messages, document, key);
  String entry(String sectionKey, String entryId) {
    final fields = sectionOf(document, sectionKey);
    if (fields == null) return section(sectionKey);
    final entries = entriesOf(fields);
    final index = entries.indexWhere((item) => item['id'] == entryId);
    final name = index < 0
        ? messages.fieldsSectionDeleteEntry
        : entryName(
            messages,
            fields['sectionType']! as String,
            entries[index],
            index,
          );
    return '${section(sectionKey)} · $name';
  }

  return switch (intent) {
    MetadataField(:final field) =>
      field == 'title'
          ? messages.createTitle
          : messages.fieldsLanguageResumeLanguage,
    PersonalField(:final path) =>
      '${messages.editorPersonalDetails} · '
          '${personalFieldLabel(messages, path)}',
    EntryFieldEdit(:final sectionKey, :final entryId, :final path) =>
      '${entry(sectionKey, entryId)} · '
          '${entryFieldLabel(messages, _typeOf(document, sectionKey), path)}',
    EntryUpsert(:final sectionKey) => section(sectionKey),
    EntryDelete(:final sectionKey, :final entryId) =>
      '${entry(sectionKey, entryId)} · ${messages.fieldsEntryCardDelete}',
    EntryReorder(:final sectionKey) =>
      '${section(sectionKey)} · ${messages.controlsEntryOrder}',
    SectionMetadata(:final sectionKey) =>
      '${section(sectionKey)} · ${messages.controlsSectionName}',
    StructureIntent() => messages.editorStructure,
    PhotoCropIntent() => messages.controlsCropPhoto,
    ProjectLink() => messages.fieldsProjectLinksLinkToProject,
    ProjectLinkEntry(:final sectionKey, :final entryId) =>
      '${entry(sectionKey, entryId)} · '
          '${messages.fieldsProjectLinksLinkToProject}',
    ProjectRefresh(:final sectionKey, :final entryId) =>
      '${entry(sectionKey, entryId)} · ${messages.fieldsProjectLinksRefresh}',
  };
}

String _typeOf(Json document, String sectionKey) =>
    sectionOf(document, sectionKey)?['sectionType'] as String? ?? '';

String editValueText(
  Formats formats,
  Json document,
  EditIntent intent,
  Presence value,
) {
  if (!value.present || value.value == null) return '';
  final messages = formats.messages;
  final content = value.value;
  switch (intent) {
    case PersonalField(path: 'details'):
      return [
        for (final item in asList(content)) contactText(messages, asJson(item)),
      ].join('\n');
    case EntryFieldEdit(:final sectionKey, :final path):
      return fieldValueText(
        formats,
        _typeOf(document, sectionKey),
        path,
        content,
      );
    case EntryUpsert(:final sectionKey):
    case EntryDelete(:final sectionKey):
      return entryText(formats, _typeOf(document, sectionKey), asJson(content));
    case EntryReorder(:final sectionKey):
      final section = sectionOf(document, sectionKey);
      final entries = section == null ? const <Json>[] : entriesOf(section);
      return [
        for (final (index, id) in asList(content).indexed)
          '${index + 1}. ${_nameIn(messages, document, sectionKey, entries, id)}',
      ].join('\n');
    case StructureIntent():
      return placementText(messages, document, asJson(content)['placement']);
    case ProjectRefresh(:final sectionKey):
      return entryText(formats, _typeOf(document, sectionKey), asJson(content));
    case PhotoCropIntent():
    case ProjectLink():
    case ProjectLinkEntry():
      return '';
    case MetadataField(field: 'lng'):
      return formats.languageName(content.toString());
    default:
      return content.toString();
  }
}

String _nameIn(
  Messages messages,
  Json document,
  String sectionKey,
  List<Json> entries,
  Object? id,
) {
  final index = entries.indexWhere((entry) => entry['id'] == id);
  return index < 0
      ? '…'
      : entryName(
          messages,
          _typeOf(document, sectionKey),
          entries[index],
          index,
        );
}

String entryText(Formats formats, String type, Json entry) => [
  for (final MapEntry(:key, :value) in entry.entries)
    if (!const {'id', 'projectId', 'isHidden'}.contains(key) && value != null)
      '${entryFieldLabel(formats.messages, type, key)}: '
          '${fieldValueText(formats, type, key, value)}',
].join('\n');

String placementText(Messages messages, Json document, Object? placement) {
  if (placement is! Map<String, Object?>) return '';
  return [
    for (final column in SectionColumn.values) ...[
      column == SectionColumn.main
          ? messages.arrangeMainGroup
          : messages.arrangeSidebarGroup,
      for (final (index, key) in asList(placement[column.name]).indexed)
        '${index + 1}. ${nameOfSection(messages, document, '$key')}',
    ],
  ].join('\n');
}
