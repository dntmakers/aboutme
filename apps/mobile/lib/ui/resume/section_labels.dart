import 'package:material_ui/material_ui.dart';

import '../../document/document_view.dart';
import '../../document/json.dart';
import '../../l10n/generated/messages.dart';

String sectionTypeName(Messages messages, String type) => switch (type) {
  'profile' => messages.sectionsSectionTypesProfile,
  'work' => messages.sectionsSectionTypesWork,
  'education' => messages.sectionsSectionTypesEducation,
  'skill' => messages.sectionsSectionTypesSkill,
  'language' => messages.sectionsSectionTypesLanguage,
  'certificate' => messages.sectionsSectionTypesCertificate,
  'project' => messages.sectionsSectionTypesProject,
  _ => messages.sectionsSectionTypesCustom,
};

String sectionName(Messages messages, Json section) {
  final name = (section['displayName'] as String? ?? '').trim();
  return name.isEmpty
      ? sectionTypeName(messages, section['sectionType'] as String? ?? '')
      : name;
}

String nameOfSection(Messages messages, Json document, String key) {
  final section = sectionOf(document, key);
  return section == null ? key : sectionName(messages, section);
}

IconData sectionIcon(String type) => switch (type) {
  'profile' => Icons.person_outline,
  'work' => Icons.work_outline,
  'education' => Icons.school_outlined,
  'skill' => Icons.code,
  'language' => Icons.translate,
  'certificate' => Icons.workspace_premium_outlined,
  'project' => Icons.folder_outlined,
  _ => Icons.list_alt,
};

String entryName(Messages messages, String type, Json entry, int index) {
  final label = entryLabel(type, entry);
  return label.isEmpty ? messages.sectionsEntry(index + 1) : label;
}
