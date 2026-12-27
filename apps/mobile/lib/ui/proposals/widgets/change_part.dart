import 'package:material_ui/material_ui.dart';
import 'package:provider/provider.dart';

import '../../../document/document_view.dart';
import '../../../document/fields.dart';
import '../../../document/json.dart';
import '../../../l10n/generated/messages.dart';
import '../../../repositories/proposals.dart';
import '../../core/colors.dart';
import '../../core/formats.dart';
import '../../core/marked_values.dart';
import '../../core/page.dart';
import '../../core/rich_text_view.dart';
import '../../core/value_compare.dart';
import '../../history/widgets/document_outline.dart';
import '../../resume/field_labels.dart';
import '../../resume/resume_view_model.dart';
import '../../resume/section_labels.dart';
import '../part_forms.dart';
import 'ordered_list.dart';
import 'photo_part.dart';
import 'project_content.dart';

class PartHeading extends StatelessWidget {
  const PartHeading(this.text, {super.key});

  final String text;

  @override
  Widget build(BuildContext context) => Padding(
    padding: const EdgeInsets.only(top: 12, bottom: 6),
    child: Text(text, style: context.text.labelMedium),
  );
}

List<ProposalItem> shownItems(ProposalChange change) => [
  for (final item in change.items)
    if (!_isOrderOnly(item)) item,
];

bool _isOrderOnly(ProposalItem item) => switch (item.kind) {
  'entryOrder' => onlyInsertsAndDeletes(
    asList(item.current ?? const <Object?>[]),
    asList(item.proposed ?? const <Object?>[]),
  ),
  'structure' => () {
    final current = asJson(item.current);
    final proposed = asJson(item.proposed);
    final before = {
      for (final column in SectionColumn.values)
        for (final ref in asList(current[column.name])) refId(ref): column,
    };
    return SectionColumn.values.every((column) {
      final now = asList(proposed[column.name]);
      return now.every(
            (ref) =>
                !before.containsKey(refId(ref)) || before[refId(ref)] == column,
          ) &&
          onlyInsertsAndDeletes(asList(current[column.name]), now);
    });
  }(),
  _ => false,
};

class ChangePart extends StatelessWidget {
  const ChangePart({
    required this.item,
    required this.change,
    this.isProposedOnly = false,
    super.key,
  });

  final ProposalItem item;
  final ProposalChange change;
  final bool isProposedOnly;

  @override
  Widget build(BuildContext context) {
    final messages = Messages.of(context);
    if (!canShowItem(item)) {
      return Padding(
        padding: const EdgeInsets.only(top: 12),
        child: MutedText(messages.proposalsOnWebPart),
      );
    }
    final (heading, body) = _content(context, messages);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [PartHeading(heading), body],
    );
  }

  (String, Widget) _content(BuildContext context, Messages messages) {
    final formats = Formats.of(context);
    final locale = Locale(context.read<ResumeViewModel>().metadata.lng);
    final type = item.sectionType ?? '';
    Widget words() => isProposedOnly
        ? _text(context, '${item.proposed ?? ''}', locale)
        : WordCompare(
            current: '${item.current ?? ''}',
            proposed: '${item.proposed ?? ''}',
            locale: locale,
          );
    Widget short(String Function(Object? value) textOf) {
      final proposed = textOf(item.proposed);
      return isProposedOnly
          ? _text(context, proposed, null)
          : ShortRow(
              current: _orEmpty(messages, textOf(item.current)),
              proposed: _orEmpty(messages, proposed),
            );
    }

    switch (item.kind) {
      case 'title':
        return (messages.createTitle, words());
      case 'language':
        return (
          messages.fieldsLanguageResumeLanguage,
          short((value) => value is String ? formats.languageName(value) : ''),
        );
      case 'fullName':
      case 'headline':
        return (personalFieldLabel(messages, item.kind), words());
      case 'sectionName':
        return (
          messages.controlsSectionName,
          short((value) => value as String? ?? ''),
        );
      case 'details':
        return (messages.fieldsPersonalContactDetails, _contacts(messages));
      case 'photo':
        return (
          messages.proposalsPhotoDelete,
          PhotoRemovalPart(isProposedOnly: isProposedOnly),
        );
      case 'photoCrop':
        return (
          messages.proposalsPhotoCrop,
          PhotoCropPart(item: item, isProposedOnly: isProposedOnly),
        );
      case 'structure':
        return (messages.proposalsPlacement, _structure(messages));
      case 'entryOrder':
        return (messages.controlsEntryOrder, _order(messages));
      case 'section':
        return _section(messages);
      case 'entry':
        return _entry(messages, type, locale);
      default:
        return _field(context, messages, formats, type, locale, short, words);
    }
  }

  static String _orEmpty(Messages messages, String text) =>
      text.isEmpty ? messages.proposalsEmpty : text;

  static Widget _text(BuildContext context, String text, Locale? locale) =>
      text.isEmpty
      ? MutedText(
          Messages.of(context).proposalsEmpty,
          style: context.text.bodyLarge,
        )
      : Text(text, locale: locale, style: context.text.bodyLarge);

  (String, Widget) _field(
    BuildContext context,
    Messages messages,
    Formats formats,
    String type,
    Locale locale,
    Widget Function(String Function(Object? value) textOf) short,
    Widget Function() words,
  ) {
    final path = item.field ?? '';
    final label = entryFieldLabel(messages, type, path);
    if (path == 'projectId') {
      final project = _projectOf(item.entryId);
      return (
        messages.proposalsProjectLink(project?.name ?? ''),
        const SizedBox.shrink(),
      );
    }
    return switch (fieldKindOf(type, path)) {
      FieldKind.richText => (
        label,
        isProposedOnly
            ? RichTextView(
                item.proposed as String? ?? '',
                locale: locale,
                showsAddresses: true,
              )
            : RichCompare(
                current: item.current as String? ?? '',
                proposed: item.proposed as String? ?? '',
                locale: locale,
              ),
      ),
      FieldKind.text => (label, words()),
      _ => (
        label,
        short(
          (value) => path == 'isHidden'
              ? value == true
                    ? messages.proposalsHidden
                    : messages.proposalsShown
              : fieldValueText(formats, type, path, value),
        ),
      ),
    };
  }

  Widget _contacts(Messages messages) {
    List<String> rows(Object? value) => [
      for (final row in asList(value ?? const <Object?>[]))
        _contactRow(messages, asJson(row)),
    ];
    return isProposedOnly
        ? NumberedRows([for (final row in rows(item.proposed)) ListRow(row)])
        : RowsCompare(
            current: rows(item.current),
            proposed: rows(item.proposed),
          );
  }

  static String _contactRow(Messages messages, Json contact) => [
    contactText(messages, contact),
    if (contact['display'] == 'full') messages.fieldsPersonalFullAddress,
    if (contact['display'] == 'label') messages.fieldsPersonalLabelDisplay,
    if (contact['isHidden'] == true) messages.proposalsHidden,
  ].join(' · ');

  Widget _order(Messages messages) {
    final current = asList(item.current ?? const <Object?>[]);
    final proposed = asList(item.proposed ?? const <Object?>[]);
    final before = [for (final ref in current) refId(ref)];
    final rows = [
      for (final (index, ref) in proposed.indexed)
        _moved(messages, ref, index, before.indexOf(refId(ref))),
    ];
    return isProposedOnly
        ? NumberedRows(rows)
        : MarkedPair(
            current: NumberedRows([
              for (final ref in current) ListRow(refName(messages, ref)),
            ]),
            proposed: NumberedRows(rows),
          );
  }

  static ListRow _moved(Messages messages, Object? ref, int index, int from) {
    final isMoved = from != index;
    return ListRow(
      refName(messages, ref),
      note: isMoved && from >= 0 ? messages.proposalsMovedFrom(from + 1) : null,
      mark: isMoved ? BlockMark.changed : BlockMark.none,
    );
  }

  Widget _structure(Messages messages) {
    final current = asJson(item.current);
    final proposed = asJson(item.proposed);
    final places = <String, (SectionColumn, int)>{
      for (final column in SectionColumn.values)
        for (final (index, ref) in asList(current[column.name]).indexed)
          refId(ref): (column, index),
    };
    Widget columns(Widget Function(SectionColumn column) rowsOf) => Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        for (final column in SectionColumn.values) ...[
          MutedText(_columnName(messages, column)),
          rowsOf(column),
          const SizedBox(height: 8),
        ],
      ],
    );
    final after = columns(
      (column) => NumberedRows([
        for (final (index, ref) in asList(proposed[column.name]).indexed)
          switch (places[refId(ref)]) {
            (final from, final position) when from != column => ListRow(
              refName(messages, ref),
              note: messages.proposalsMovedFromColumn(
                _columnName(messages, from),
                position + 1,
              ),
              mark: BlockMark.changed,
            ),
            final place => _moved(messages, ref, index, place?.$2 ?? -1),
          },
      ]),
    );
    if (isProposedOnly) return after;
    return MarkedPair(
      current: columns(
        (column) => NumberedRows([
          for (final ref in asList(current[column.name]))
            ListRow(refName(messages, ref)),
        ]),
      ),
      proposed: after,
    );
  }

  static String _columnName(Messages messages, SectionColumn column) =>
      column == SectionColumn.main
      ? messages.arrangeMainGroup
      : messages.arrangeSidebarGroup;

  ProposedProject? _projectOf(String? entryId) =>
      change.projects.where((item) => item.entryId == entryId).firstOrNull;

  String? _position(Messages messages) {
    final order = change.items
        .where(
          (other) =>
              other.kind == 'entryOrder' && other.sectionKey == item.sectionKey,
        )
        .firstOrNull;
    if (order == null) return null;
    final refs = asList(order.proposed ?? const <Object?>[]);
    final index = refs.indexWhere((ref) => refId(ref) == item.entryId);
    return index < 0
        ? null
        : messages.proposalsPosition(index + 1, refs.length);
  }

  (String, Widget) _entry(Messages messages, String type, Locale locale) {
    final title = partEntryName(messages, item);
    final proposed = item.proposed;
    if (proposed == null) {
      return (
        '${messages.proposalsDeletedEntry}: $title',
        Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            if (item.current != null)
              Disclosure(
                label: messages.proposalsEntryDetails,
                child: EntryOutline(
                  type: type,
                  entry: asJson(item.current),
                  locale: locale,
                ),
              ),
            Text(messages.proposalsDeleteEntryNote),
          ],
        ),
      );
    }
    final project = _projectOf(item.entryId);
    final position = _position(messages);
    return (
      project == null
          ? '${messages.proposalsNewEntry}: $title'
          : messages.proposalsProjectLink(project.name),
      Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          EntryOutline(type: type, entry: asJson(proposed), locale: locale),
          if (position != null) MutedText(position),
        ],
      ),
    );
  }

  (String, Widget) _section(Messages messages) {
    final name = partSectionName(messages, item);
    final isInsertion = item.proposed != null;
    final section = asJson(
      item.proposed ?? item.current ?? const <String, Object?>{},
    );
    final type = section['sectionType'] as String? ?? item.sectionType ?? '';
    final entries = section['entries'] == null
        ? const <Json>[]
        : entriesOf(section);
    return (
      isInsertion
          ? '${messages.proposalsNewSection}: $name'
          : '${messages.proposalsDeletedSection}: $name',
      Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Text(
            [
              sectionTypeName(messages, type),
              if (isInsertion) ?_placement(messages),
            ].join(' · '),
          ),
          if (entries.isNotEmpty)
            Disclosure(
              label: messages.proposalsSectionEntries(entries.length),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  for (final entry in entries)
                    EntryOutline(type: type, entry: entry),
                ],
              ),
            ),
          if (!isInsertion)
            Text(messages.proposalsDeleteSectionNote(entries.length)),
        ],
      ),
    );
  }

  String? _placement(Messages messages) {
    final structure = change.items
        .where((other) => other.kind == 'structure')
        .firstOrNull;
    if (structure == null) return null;
    final proposed = asJson(structure.proposed);
    for (final column in SectionColumn.values) {
      final refs = asList(proposed[column.name]);
      final index = refs.indexWhere((ref) => refId(ref) == item.sectionKey);
      if (index >= 0) {
        return '${_columnName(messages, column)} · '
            '${messages.proposalsPosition(index + 1, refs.length)}';
      }
    }
    return null;
  }
}

class ProjectParts extends StatelessWidget {
  const ProjectParts({required this.change, super.key});

  final ProposalChange change;

  bool _isLink(ProposedProject project) => change.items.any(
    (item) =>
        item.entryId == project.entryId &&
            (item.kind == 'entry' || item.field == 'projectId') ||
        item.kind == 'section' && item.current == null,
  );

  @override
  Widget build(BuildContext context) {
    final messages = Messages.of(context);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        for (final project in change.projects) ...[
          if (!_isLink(project)) ...[
            PartHeading(messages.proposalsProjectRefresh(project.name)),
            Text(messages.proposalsProjectRefreshNote),
          ],
          const SizedBox(height: 8),
          PinnedProject(project: project),
        ],
      ],
    );
  }
}
