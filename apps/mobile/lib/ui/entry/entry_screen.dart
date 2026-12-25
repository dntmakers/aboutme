import 'dart:async';

import 'package:go_router/go_router.dart';
import 'package:material_ui/material_ui.dart';
import 'package:provider/provider.dart';

import '../../document/dates.dart';
import '../../document/document_view.dart';
import '../../document/fields.dart';
import '../../document/json.dart';
import '../../editing/intents.dart';
import '../../l10n/generated/messages.dart';
import '../core/buttons.dart';
import '../core/choices.dart';
import '../core/fields.dart';
import '../core/month_year_field.dart';
import '../core/page.dart';
import '../core/sheets.dart';
import '../resume/field_labels.dart';
import '../resume/resume_screen.dart';
import '../resume/resume_view_model.dart';
import '../resume/section_labels.dart';
import '../resume/widgets/resume_banners.dart';
import 'text_screen.dart';
import 'widgets/project_note.dart';

class EntryScreen extends StatelessWidget {
  const EntryScreen({
    required this.sectionKey,
    required this.entryId,
    super.key,
  });

  final String sectionKey;
  final String entryId;

  String _sectionPath(ResumeViewModel model) =>
      '/resumes/${model.resumeId}/sections/${Uri.encodeComponent(sectionKey)}';

  @override
  Widget build(BuildContext context) {
    final messages = Messages.of(context);
    final model = context.watch<ResumeViewModel>();
    final section = sectionOf(model.document, sectionKey);
    final entries = section == null ? const <Json>[] : entriesOf(section);
    final index = entries.indexWhere((entry) => entry['id'] == entryId);
    if (section == null || index < 0) {
      return AppPage(
        title: messages.controlsSections,
        children: [
          NotFoundPanel(
            title: messages.editorConflictControlSelectEntry,
            body: messages.fieldsSectionEntryChanged,
            action: messages.commonBack,
            onAction: () => context.go(_sectionPath(model)),
          ),
        ],
      );
    }
    final type = section['sectionType']! as String;
    final entry = entries[index];
    final name = entryName(messages, type, entry, index);
    final fields = entryFields[type] ?? const <EntryField>[];
    return AppPage(
      title: name,
      children: [
        const ConflictBanner(),
        if (type == 'project' && entry['projectId'] != null) ...[
          LinkedProjectNote(sectionKey: sectionKey, entry: entry),
          const SizedBox(height: 16),
        ],
        for (final (position, field) in fields.indexed)
          _EntryFieldEditor(
            key: ValueKey('$entryId.${field.path}'),
            sectionKey: sectionKey,
            sectionType: type,
            entry: entry,
            field: field,
            isLast: !fields
                .skip(position + 1)
                .any(
                  (next) =>
                      next.kind == FieldKind.text ||
                      next.kind == FieldKind.link,
                ),
          ),
        SwitchRow(
          label: messages.entryHideSwitch,
          value: entry['isHidden'] == true,
          onChanged: (isHidden) => model.edit(
            EntryFieldEdit(
              sectionKey: sectionKey,
              entryId: entryId,
              path: 'isHidden',
              value: Presence.of(isHidden),
            ),
          ),
        ),
        if (type == 'project' && entry['projectId'] == null) ...[
          const SizedBox(height: 16),
          UnlinkedProjectActions(sectionKey: sectionKey, entry: entry),
        ],
        const SizedBox(height: 24),
        AppButton(
          label: messages.fieldsSectionDeleteEntry,
          kind: ButtonKind.destructive,
          onPressed: () => unawaited(_delete(context, model, name)),
        ),
      ],
    );
  }

  Future<void> _delete(
    BuildContext context,
    ResumeViewModel model,
    String name,
  ) async {
    final messages = Messages.of(context);
    final router = GoRouter.of(context);
    final path = _sectionPath(model);
    final isDeleted = await showConfirm(
      context,
      title: messages.fieldsSectionDeleteEntry,
      paragraphs: [
        messages.fieldsSectionDeleteDescription(name),
        if (model.isPublic) messages.entryDeletePublic(model.publicLink),
      ],
      action: messages.fieldsSectionDelete,
      kind: ButtonKind.destructive,
      needsConnection: false,
      onConfirm: () async {
        final isQueued = model.edit(EntryDelete(sectionKey, entryId));
        return isQueued
            ? const ActionDone()
            : ActionFailed(messages.resumeJournalFull);
      },
    );
    if (isDeleted) router.go(path);
  }
}

class _EntryFieldEditor extends StatefulWidget {
  const _EntryFieldEditor({
    required this.sectionKey,
    required this.sectionType,
    required this.entry,
    required this.field,
    required this.isLast,
    super.key,
  });

  final String sectionKey;
  final String sectionType;
  final Json entry;
  final EntryField field;
  final bool isLast;

  @override
  State<_EntryFieldEditor> createState() => _EntryFieldEditorState();
}

class _EntryFieldEditorState extends State<_EntryFieldEditor> {
  String? _heldLink;

  String get _entryId => widget.entry['id']! as String;

  String get _path => widget.field.path;

  bool _owns(EditIntent intent) =>
      intent is EntryFieldEdit &&
      intent.entryId == _entryId &&
      intent.path == _path;

  void _write(ResumeViewModel model, Object? value) => model.edit(
    EntryFieldEdit(
      sectionKey: widget.sectionKey,
      entryId: _entryId,
      path: _path,
      value: value == null ? const Presence.absent() : Presence.of(value),
    ),
  );

  void _writeText(ResumeViewModel model, String value) {
    final text = value.trim();
    if (widget.field.kind == FieldKind.link && !isDraftLink(text)) {
      if (mounted) setState(() => _heldLink = text);
      return;
    }
    _heldLink = null;
    _write(model, text.isEmpty ? null : text);
  }

  Future<void> _chooseLevel(ResumeViewModel model, int? level) async {
    final messages = Messages.of(context);
    final chosen = await showChoices<int>(
      context,
      title: entryFieldLabel(messages, widget.sectionType, _path),
      selected: level ?? -1,
      choices: [
        Choice(-1, messages.fieldsLevelsUnset),
        for (var value = 0; value <= maxLevel; value += 1)
          Choice(value, levelName(messages, widget.sectionType, value)),
      ],
    );
    if (chosen != null) _write(model, chosen < 0 ? null : chosen);
  }

  @override
  Widget build(BuildContext context) {
    final messages = Messages.of(context);
    final model = context.watch<ResumeViewModel>();
    final label = entryFieldLabel(messages, widget.sectionType, _path);
    final value = widget.entry[_path];
    final isMarked = model.conflictWhere(_owns) != null;
    final issue = model.issuesWhere(_owns).firstOrNull;
    final error = issue == null ? null : issueText(messages, issue);
    switch (widget.field.kind) {
      case FieldKind.text:
      case FieldKind.link:
        final isLink = widget.field.kind == FieldKind.link;
        return CommitField(
          label: label,
          value: _heldLink ?? value as String? ?? '',
          keyboardType: isLink ? TextInputType.url : null,
          capitalization: isLink
              ? TextCapitalization.none
              : TextCapitalization.sentences,
          maxLength: widget.field.maxLength,
          isMarked: isMarked,
          isLast: widget.isLast,
          error: _heldLink != null
              ? messages.fieldsLinksInvalid
              : _isTooLong(value)
              ? messages.fieldsSectionTooLong
              : error,
          onCommit: (text) => _writeText(model, text),
        );
      case FieldKind.richText:
        return RichTextField(
          isMarked: isMarked,
          error: error,
          target: TextTarget(
            label: label,
            source: value as String? ?? '',
            locale: Locale(model.metadata.lng),
            onCommit: (text) => _write(model, text),
            onEditOnWeb: () => openResumeOnWeb(context, model.resumeId),
          ),
        );
      case FieldKind.dateRange:
        return DateRangeField(
          value: DateRangeDraft.fromJson(value),
          isMarked: isMarked,
          error: error,
          onCommit: (range) =>
              _write(model, range.isEmpty ? null : range.toJson()),
        );
      case FieldKind.yearMonth:
        return MonthYearField(
          label: label,
          value: value == null ? null : YearMonth.fromJson(asJson(value)),
          isMarked: isMarked,
          error: error,
          onChanged: (date) => _write(model, date?.toJson()),
        );
      case FieldKind.level:
        final level = value as int?;
        return PickerField(
          label: label,
          value: levelName(messages, widget.sectionType, level ?? -1),
          isMarked: isMarked,
          error: error,
          onPressed: () => unawaited(_chooseLevel(model, level)),
        );
    }
  }

  bool _isTooLong(Object? value) =>
      value is String &&
      widget.field.maxLength > 0 &&
      codePoints(value) > widget.field.maxLength;
}
