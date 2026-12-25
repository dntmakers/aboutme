import 'dart:async';

import 'package:go_router/go_router.dart';
import 'package:material_ui/material_ui.dart';
import 'package:provider/provider.dart';

import '../../document/document_view.dart';
import '../../document/fields.dart';
import '../../document/ids.dart';
import '../../document/json.dart';
import '../../document/project.dart';
import '../../editing/intents.dart';
import '../../l10n/generated/messages.dart';
import '../../repositories/project_repository.dart';
import '../arrange/arrange_screen.dart';
import '../core/buttons.dart';
import '../core/chips.dart';
import '../core/colors.dart';
import '../core/fields.dart';
import '../core/formats.dart';
import '../core/notices.dart';
import '../core/page.dart';
import '../core/reorder_list.dart';
import '../core/sheets.dart';
import '../projects/project_linking.dart';
import '../resume/field_labels.dart';
import '../resume/resume_view_model.dart';
import '../resume/section_labels.dart';
import '../resume/widgets/resume_banners.dart';

class SectionScreen extends StatelessWidget {
  const SectionScreen({required this.sectionKey, super.key});

  final String sectionKey;

  String _path(ResumeViewModel model, String entryId) =>
      '/resumes/${model.resumeId}/sections/'
      '${Uri.encodeComponent(sectionKey)}/entries/$entryId';

  @override
  Widget build(BuildContext context) {
    final messages = Messages.of(context);
    final model = context.watch<ResumeViewModel>();
    final section = sectionOf(model.document, sectionKey);
    if (section == null) {
      return AppPage(
        title: messages.controlsSections,
        children: [
          NotFoundPanel(
            title: messages.controlsSections,
            body: messages.controlsSectionMissing,
            action: messages.commonBack,
            onAction: () => context.go('/resumes/${model.resumeId}'),
          ),
        ],
      );
    }
    final type = section['sectionType']! as String;
    final entries = entriesOf(section);
    bool ownsName(EditIntent intent) =>
        intent is SectionMetadata && intent.sectionKey == sectionKey;
    final nameIssue = model.issuesWhere(ownsName).firstOrNull;
    return AppPage(
      title: sectionName(messages, section),
      actions: [
        NamedIconButton(
          icon: moreIcon(context),
          name: messages.commonMore,
          onPressed: () => unawaited(_more(context, model)),
        ),
      ],
      bottom: AppButton(
        label: messages.fieldsSectionAddEntry,
        icon: Icons.add,
        disabledReason: entries.length >= maxEntries
            ? messages.fieldsSectionTooMany
            : null,
        onPressed: entries.length >= maxEntries
            ? null
            : () => unawaited(_add(context, model, type, entries)),
      ),
      children: [
        const ConflictBanner(),
        CommitField(
          label: messages.controlsSectionName,
          value: section['displayName'] as String? ?? '',
          hint: messages.sectionHeadingHint(sectionTypeName(messages, type)),
          isLast: true,
          isMarked: model.conflictWhere(ownsName) != null,
          error: nameIssue == null ? null : issueText(messages, nameIssue),
          onCommit: (value) => model.edit(
            SectionMetadata(
              sectionKey,
              'displayName',
              value.trim().isEmpty ? null : value.trim(),
            ),
          ),
        ),
        if (entries.isEmpty)
          MutedText(messages.sectionEmpty)
        else
          ReorderList(
            onMoved: (from, to) {
              final ids = [for (final entry in entries) entry['id']! as String];
              final moved = ids.removeAt(from);
              ids.insert(to, moved);
              model.edit(EntryReorder(sectionKey, ids));
            },
            rows: [
              for (final (index, entry) in entries.indexed)
                ReorderRow(
                  id: entry['id']! as String,
                  name: entryName(messages, type, entry, index),
                  minHeight: 64,
                  onPressed: () =>
                      context.go(_path(model, entry['id']! as String)),
                  trailing: const ExcludeSemantics(
                    child: Icon(Icons.chevron_right),
                  ),
                  child: _EntrySummary(
                    type: type,
                    entry: entry,
                    index: index,
                    locale: Locale(model.metadata.lng),
                    isMarked: _isMarked(model, entry['id']! as String),
                  ),
                ),
            ],
          ),
      ],
    );
  }

  static bool _isMarked(ResumeViewModel model, String entryId) =>
      model.conflictWhere(
        (intent) => switch (intent) {
          EntryFieldEdit(entryId: final id) ||
          EntryDelete(entryId: final id) => id == entryId,
          _ => false,
        },
      ) !=
      null;

  Future<void> _more(BuildContext context, ResumeViewModel model) {
    final messages = Messages.of(context);
    return showRowMenu(
      context,
      title: nameOfSection(messages, model.document, sectionKey),
      items: [
        MenuItem(
          label: messages.controlsDeleteSection,
          icon: Icons.delete_outline,
          isDestructive: true,
          onSelected: () async {
            final router = GoRouter.of(context);
            final isDone = await confirmDeleteSection(
              context,
              model,
              sectionKey,
            );
            if (isDone) router.go('/resumes/${model.resumeId}');
          },
        ),
      ],
    );
  }

  Future<void> _add(
    BuildContext context,
    ResumeViewModel model,
    String type,
    List<Json> entries,
  ) async {
    if (type != 'project') {
      _addBlank(context, model, entries);
      return;
    }
    final messages = Messages.of(context);
    await showRowMenu(
      context,
      title: messages.fieldsSectionAddEntry,
      items: [
        MenuItem(
          label: messages.fieldsProjectLinksBlankEntry,
          icon: Icons.add,
          onSelected: () => _addBlank(context, model, entries),
        ),
        MenuItem(
          label: messages.fieldsProjectLinksFromProjects,
          icon: Icons.folder_outlined,
          onSelected: () => unawaited(_addFromProjects(context, model)),
        ),
      ],
    );
  }

  void _addBlank(
    BuildContext context,
    ResumeViewModel model,
    List<Json> entries,
  ) {
    final id = newUuid();
    final isAdded = model.edit(
      EntryUpsert(sectionKey, {'id': id, 'isHidden': false}),
    );
    if (isAdded) context.go(_path(model, id));
  }

  Future<void> _addFromProjects(
    BuildContext context,
    ResumeViewModel model,
  ) async {
    final messages = Messages.of(context);
    final router = GoRouter.of(context);
    final project = await pickProject(
      context,
      title: messages.fieldsProjectLinksFromProjects,
      without: linkedProjectIds(model.document),
    );
    if (project == null || !context.mounted) return;
    final match = matchingEntry(model.document, project);
    EditIntent intent = ProjectLink(project.id);
    if (match != null) {
      final choice = await _askDuplicate(context, match);
      if (choice == null || !context.mounted) return;
      if (choice) {
        intent = ProjectLinkEntry(
          sectionKey: match.sectionKey,
          entryId: match.entryId,
          projectId: project.id,
        );
      }
    }
    if (!await confirmSharedProject(context, project, model.resumeId)) return;
    if (!context.mounted) return;
    showNotice(context, messages.fieldsProjectLinksAdding);
    final added = await linkToResume(model.queue!, intent, project.id);
    model.takeNotice();
    if (!context.mounted) return;
    if (added == null) {
      showNotice(
        context,
        model.hasUnsent
            ? messages.commonOffline
            : messages.fieldsProjectLinksNotAdded,
      );
      return;
    }
    unawaited(context.read<ProjectRepository>().load());
    router.go(
      '/resumes/${model.resumeId}/sections/'
      '${Uri.encodeComponent(added.sectionKey)}/entries/${added.entryId}',
    );
  }

  Future<bool?> _askDuplicate(BuildContext context, EntryLocation match) {
    final messages = Messages.of(context);
    return showDialog<bool>(
      context: context,
      barrierColor: context.brand.overlay,
      builder: (context) => DialogFrame(
        title: messages.fieldsProjectLinksFromProjects,
        children: [
          Text(
            messages.fieldsProjectLinksDuplicateQuestion(
              match.entry['title'] as String? ?? '',
            ),
            style: context.text.bodyMedium,
          ),
          const SizedBox(height: 16),
          ButtonGroup(
            children: [
              AppButton(
                label: messages.fieldsProjectLinksLinkThatEntry,
                onPressed: () => Navigator.of(context).pop(true),
              ),
              AppButton(
                label: messages.fieldsProjectLinksAddNewEntry,
                kind: ButtonKind.outline,
                onPressed: () => Navigator.of(context).pop(false),
              ),
              AppButton(
                label: messages.commonCancel,
                kind: ButtonKind.text,
                onPressed: () => Navigator.of(context).pop(),
              ),
            ],
          ),
        ],
      ),
    );
  }
}

class _EntrySummary extends StatelessWidget {
  const _EntrySummary({
    required this.type,
    required this.entry,
    required this.index,
    required this.locale,
    required this.isMarked,
  });

  final String type;
  final Json entry;
  final int index;
  final Locale locale;
  final bool isMarked;

  @override
  Widget build(BuildContext context) {
    final messages = Messages.of(context);
    final detail = type == 'profile'
        ? fieldValueText(
            Formats.of(context),
            type,
            'text',
            entry['text'],
          ).split('\n').first
        : entryDetail(type, entry);
    final project = _project(context);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Text(
          entryName(messages, type, entry, index),
          locale: locale,
          style: context.text.titleMedium,
        ),
        if (detail.isNotEmpty)
          Text(
            detail,
            locale: locale,
            maxLines: 2,
            overflow: TextOverflow.ellipsis,
            style: context.text.bodyMedium?.copyWith(
              color: context.colors.onSurfaceVariant,
            ),
          ),
        if (entry['isHidden'] == true ||
            entry['projectId'] != null ||
            isMarked) ...[
          const SizedBox(height: 4),
          Wrap(
            spacing: 6,
            runSpacing: 4,
            children: [
              if (isMarked)
                Tag(messages.resumeReview, icon: Icons.error_outline),
              if (entry['isHidden'] == true)
                Tag(messages.fieldsEntryCardHidden),
              if (entry['projectId'] != null)
                Tag(
                  project == null
                      ? messages.fieldsEntryCardLibraryMark
                      : projectName(messages, project),
                  icon: Icons.folder_outlined,
                ),
            ],
          ),
        ],
      ],
    );
  }

  LibraryProject? _project(BuildContext context) =>
      switch (entry['projectId']) {
        final String id => context.read<ProjectRepository>().find(id),
        _ => null,
      };
}
