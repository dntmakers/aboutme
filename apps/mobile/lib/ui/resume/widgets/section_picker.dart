import 'package:material_ui/material_ui.dart';

import '../../../document/document_view.dart';
import '../../../document/fields.dart';
import '../../../document/ids.dart';
import '../../../editing/intents.dart';
import '../../../l10n/generated/messages.dart';
import '../../core/buttons.dart';
import '../../core/choices.dart';
import '../../core/colors.dart';
import '../../core/page.dart';
import '../../core/sheets.dart';
import '../resume_view_model.dart';
import '../section_labels.dart';

Future<String?> addSection(BuildContext context, ResumeViewModel model) async {
  final choice = await showAppSheet<({String type, SectionColumn column})>(
    context,
    title: Messages.of(context).controlsAddSectionTitle,
    builder: (context) => _SectionPicker(model: model),
  );
  if (choice == null) return null;
  final key = builtInSectionKey(choice.type) ?? newUuid();
  final keys = columnKeys(model.document, choice.column);
  final isAdded = model.edit(
    StructureIntent([
      CreateSection(
        key: key,
        sectionType: choice.type,
        column: choice.column.name,
        index: keys.length,
        iconKey: builtInSectionIcon(choice.type),
      ),
    ]),
  );
  return isAdded ? key : null;
}

class _SectionPicker extends StatefulWidget {
  const _SectionPicker({required this.model});

  final ResumeViewModel model;

  @override
  State<_SectionPicker> createState() => _SectionPickerState();
}

class _SectionPickerState extends State<_SectionPicker> {
  SectionColumn _column = SectionColumn.main;

  @override
  Widget build(BuildContext context) {
    final messages = Messages.of(context);
    final sections = widget.model.sections;
    final used = {
      for (final section in sections)
        if (section.type != 'custom') section.type,
    };
    final isFull = sections.length >= maxSections;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Text(messages.controlsColumn, style: context.text.labelMedium),
        const SizedBox(height: 6),
        SegmentedPill(
          choices: [
            Choice(SectionColumn.main, messages.controlsMain),
            Choice(SectionColumn.sidebar, messages.controlsSidebar),
          ],
          selected: _column,
          onSelected: (column) => setState(() => _column = column),
        ),
        const SizedBox(height: 16),
        Text(messages.controlsSectionType, style: context.text.labelMedium),
        for (final type in sectionTypes)
          AppRow(
            title: sectionTypeName(messages, type),
            icon: sectionIcon(type),
            lines: [
              if (used.contains(type)) messages.controlsSectionCreateDuplicate,
            ],
            onPressed: used.contains(type) || isFull
                ? null
                : () =>
                      Navigator.of(context).pop((type: type, column: _column)),
          ),
        if (isFull) MutedText(messages.editorIssueLimit),
      ],
    );
  }
}
