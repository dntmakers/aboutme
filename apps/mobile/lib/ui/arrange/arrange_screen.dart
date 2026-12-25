import 'dart:async';

import 'package:material_ui/material_ui.dart';
import 'package:provider/provider.dart';

import '../../document/document_view.dart';
import '../../editing/intents.dart';
import '../../l10n/generated/messages.dart';
import '../core/buttons.dart';
import '../core/colors.dart';
import '../core/notices.dart';
import '../core/page.dart';
import '../core/reorder_list.dart';
import '../core/sheets.dart';
import '../resume/resume_view_model.dart';
import '../resume/section_labels.dart';
import '../resume/widgets/resume_banners.dart';
import '../resume/widgets/section_picker.dart';

Future<bool> confirmDeleteSection(
  BuildContext context,
  ResumeViewModel model,
  String key,
) {
  final messages = Messages.of(context);
  final name = nameOfSection(messages, model.document, key);
  return showConfirm(
    context,
    title: messages.controlsDeleteSectionTitle,
    paragraphs: [
      messages.controlsDeleteSectionDescription(name),
      if (model.isPublic) messages.sectionDeletePublic(model.publicLink),
    ],
    action: messages.controlsDeleteSection,
    kind: ButtonKind.destructive,
    needsConnection: false,
    onConfirm: () async => model.edit(StructureIntent([DeleteSection(key)]))
        ? const ActionDone()
        : ActionFailed(messages.resumeJournalFull),
  );
}

class ArrangeScreen extends StatelessWidget {
  const ArrangeScreen({super.key});

  @override
  Widget build(BuildContext context) {
    final messages = Messages.of(context);
    final model = context.watch<ResumeViewModel>();
    return AppPage(
      title: messages.resumeArrange,
      bottom: AppButton(
        label: messages.editorAddSection,
        icon: Icons.add,
        onPressed: () => unawaited(addSection(context, model)),
      ),
      children: [
        const ConflictBanner(),
        MutedText(messages.arrangeLead, style: context.text.bodyLarge),
        for (final column in SectionColumn.values) ...[
          GroupTitle(
            column == SectionColumn.main
                ? messages.arrangeMainGroup
                : messages.arrangeSidebarGroup,
          ),
          _ColumnList(column: column),
        ],
        const SizedBox(height: 16),
        MutedText(messages.arrangeColumnsNote),
      ],
    );
  }
}

class _ColumnList extends StatelessWidget {
  const _ColumnList({required this.column});

  final SectionColumn column;

  SectionColumn get _other =>
      column == SectionColumn.main ? SectionColumn.sidebar : SectionColumn.main;

  void _place(
    BuildContext context,
    ResumeViewModel model,
    String key,
    SectionColumn to,
    int index,
  ) {
    model.edit(
      StructureIntent([MoveSection(key: key, column: to.name, index: index)]),
    );
    if (to == column) return;
    final messages = Messages.of(context);
    final name = nameOfSection(messages, model.document, key);
    announce(
      context,
      to == SectionColumn.main
          ? messages.controlsMovedToMain(name)
          : messages.controlsMovedToSidebar(name),
    );
  }

  Future<void> _more(
    BuildContext context,
    ResumeViewModel model,
    List<String> keys,
    int index,
  ) {
    final messages = Messages.of(context);
    final key = keys[index];
    return showRowMenu(
      context,
      title: nameOfSection(messages, model.document, key),
      items: [
        if (index > 0) ...[
          MenuItem(
            label: messages.controlsMoveUp,
            icon: Icons.arrow_upward,
            onSelected: () => _place(context, model, key, column, index - 1),
          ),
          MenuItem(
            label: messages.controlsMoveStart,
            icon: Icons.vertical_align_top,
            onSelected: () => _place(context, model, key, column, 0),
          ),
        ],
        if (index < keys.length - 1)
          MenuItem(
            label: messages.controlsMoveDown,
            icon: Icons.arrow_downward,
            onSelected: () => _place(context, model, key, column, index + 1),
          ),
        MenuItem(
          label: _other == SectionColumn.main
              ? messages.controlsMoveMain
              : messages.controlsMoveSidebar,
          icon: Icons.swap_horiz,
          onSelected: () => _place(
            context,
            model,
            key,
            _other,
            columnKeys(model.document, _other).length,
          ),
        ),
        MenuItem(
          label: messages.controlsDeleteSection,
          icon: Icons.delete_outline,
          isDestructive: true,
          onSelected: () =>
              unawaited(confirmDeleteSection(context, model, key)),
        ),
      ],
    );
  }

  @override
  Widget build(BuildContext context) {
    final messages = Messages.of(context);
    final model = context.watch<ResumeViewModel>();
    final keys = columnKeys(model.document, column);
    if (keys.isEmpty) return MutedText(messages.arrangeEmptyGroup);
    return ReorderList(
      onMoved: (from, to) => _place(context, model, keys[from], column, to),
      rows: [
        for (final (index, key) in keys.indexed)
          ReorderRow(
            id: key,
            name: nameOfSection(messages, model.document, key),
            child: Text(
              nameOfSection(messages, model.document, key),
              style: context.text.titleMedium,
            ),
            trailing: NamedIconButton(
              icon: moreIcon(context),
              name: messages.commonMore,
              onPressed: () => unawaited(_more(context, model, keys, index)),
            ),
          ),
      ],
    );
  }
}
