import 'package:material_ui/material_ui.dart';

import '../../../document/document_view.dart';
import '../../../document/fields.dart';
import '../../../document/json.dart';
import '../../../l10n/generated/messages.dart';
import '../../core/chips.dart';
import '../../core/colors.dart';
import '../../core/formats.dart';
import '../../core/page.dart';
import '../../core/rich_text_view.dart';
import '../../resume/field_labels.dart';
import '../../resume/section_labels.dart';

class DocumentOutline extends StatelessWidget {
  const DocumentOutline({
    required this.title,
    required this.lng,
    required this.document,
    super.key,
  });

  final String title;
  final String lng;
  final Json document;

  @override
  Widget build(BuildContext context) {
    final messages = Messages.of(context);
    final personal = personalOf(document);
    final locale = Locale(lng);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        LabelledValue(label: messages.createTitle, value: title),
        LabelledValue(
          label: messages.fieldsLanguageResumeLanguage,
          value: Formats.of(context).languageName(lng),
        ),
        GroupTitle(messages.editorPersonalDetails),
        for (final field in const ['fullName', 'headline'])
          if (personal[field] case final String value when value.isNotEmpty)
            LabelledValue(
              label: personalFieldLabel(messages, field),
              value: value,
              locale: locale,
            ),
        for (final contact in contactsOf(document))
          LabelledValue(
            label: contactTypeName(messages, contact['type']! as String),
            value: contact['value'] as String? ?? '',
            isHidden: contact['isHidden'] == true,
          ),
        for (final section in placedSections(document)) ...[
          GroupTitle(sectionName(messages, section.fields)),
          if (section.entries.isEmpty) MutedText(messages.versionEmptySection),
          for (final entry in section.entries)
            EntryOutline(type: section.type, entry: entry, locale: locale),
        ],
      ],
    );
  }
}

class EntryOutline extends StatelessWidget {
  const EntryOutline({
    required this.type,
    required this.entry,
    this.locale,
    super.key,
  });

  final String type;
  final Json entry;
  final Locale? locale;

  @override
  Widget build(BuildContext context) {
    final messages = Messages.of(context);
    final formats = Formats.of(context);
    return Padding(
      padding: const EdgeInsets.only(bottom: 16),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          if (entry['isHidden'] == true)
            Align(
              alignment: AlignmentDirectional.centerStart,
              child: Tag(messages.fieldsEntryCardHidden),
            ),
          for (final field in entryFields[type] ?? const <EntryField>[])
            if (entry[field.path] != null && entry[field.path] != '')
              LabelledValue(
                label: entryFieldLabel(messages, type, field.path),
                value: field.kind == FieldKind.richText
                    ? null
                    : fieldValueText(
                        formats,
                        type,
                        field.path,
                        entry[field.path],
                      ),
                richText: field.kind == FieldKind.richText
                    ? entry[field.path]! as String
                    : null,
                locale: locale,
              ),
        ],
      ),
    );
  }
}

class LabelledValue extends StatelessWidget {
  const LabelledValue({
    required this.label,
    this.value,
    this.richText,
    this.locale,
    this.isHidden = false,
    super.key,
  });

  final String label;
  final String? value;
  final String? richText;
  final Locale? locale;
  final bool isHidden;

  @override
  Widget build(BuildContext context) => Padding(
    padding: const EdgeInsets.only(bottom: 8),
    child: MergeSemantics(
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          MutedText(
            isHidden
                ? '$label · ${Messages.of(context).fieldsEntryCardHidden}'
                : label,
            style: context.text.labelMedium,
          ),
          if (richText case final String source)
            RichTextView(source, locale: locale, showsAddresses: true)
          else
            Text(value ?? '', locale: locale, style: context.text.bodyLarge),
        ],
      ),
    ),
  );
}
