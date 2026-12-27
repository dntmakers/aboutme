import 'dart:async';

import 'package:go_router/go_router.dart';
import 'package:material_ui/material_ui.dart';
import 'package:provider/provider.dart';

import '../../../document/document_view.dart';
import '../../../document/json.dart';
import '../../../document/project.dart';
import '../../../document/project_from_entry.dart';
import '../../../editing/intents.dart';
import '../../../editing/project_commands.dart';
import '../../../l10n/generated/messages.dart';
import '../../../repositories/outcome.dart';
import '../../../repositories/project_repository.dart';
import '../../core/buttons.dart';
import '../../core/colors.dart';
import '../../core/failure_text.dart';
import '../../core/formats.dart';
import '../../core/notices.dart';
import '../../core/page.dart';
import '../../core/sheets.dart';
import '../../projects/project_linking.dart';
import '../../resume/resume_view_model.dart';

class LinkedProjectNote extends StatefulWidget {
  const LinkedProjectNote({
    required this.sectionKey,
    required this.entry,
    super.key,
  });

  final String sectionKey;
  final Json entry;

  @override
  State<LinkedProjectNote> createState() => _LinkedProjectNoteState();
}

class _LinkedProjectNoteState extends State<LinkedProjectNote> {
  @override
  void initState() {
    super.initState();
    final projects = context.read<ProjectRepository>();
    if (projects.projects == null) {
      unawaited(
        projects.load().then((_) {
          if (mounted) setState(() {});
        }),
      );
    }
  }

  Future<void> _refresh(ResumeViewModel model) async {
    final messages = Messages.of(context);
    final entryId = widget.entry['id']! as String;
    final isAsked = await showConfirm(
      context,
      title: messages.fieldsProjectLinksRefresh,
      paragraphs: [
        messages.fieldsProjectLinksRefreshQuestion,
        if (model.isPublic) messages.entryRefreshPublic,
      ],
      action: messages.fieldsProjectLinksReplace,
      onConfirm: () async => const ActionDone(),
    );
    if (!isAsked) return;
    model.edit(ProjectRefresh(widget.sectionKey, entryId));
    await model.queue?.settle();
    final notice = model.takeNotice();
    if (!mounted || notice == null) return;
    showNotice(context, switch (notice) {
      ProjectNotice.refreshChanged =>
        messages.fieldsProjectLinksChangedElsewhere,
      ProjectNotice.refreshRefused ||
      ProjectNotice.linkRefused => messages.projectsTryAgain,
    });
  }

  @override
  Widget build(BuildContext context) {
    final messages = Messages.of(context);
    final model = context.watch<ResumeViewModel>();
    final projectId = widget.entry['projectId']! as String;
    final project = context.read<ProjectRepository>().find(projectId);
    final language = project?.defaultLanguage;
    return DecoratedBox(
      decoration: BoxDecoration(
        color: context.colors.surfaceDim,
        borderRadius: BorderRadius.circular(10),
      ),
      child: Padding(
        padding: const EdgeInsets.all(12),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text(
              project == null
                  ? messages.fieldsEntryCardLibraryMark
                  : messages.fieldsProjectLinksNote(
                      projectName(messages, project),
                    ),
              style: context.text.bodyMedium,
            ),
            if (project != null &&
                language != null &&
                !project.text.containsKey(model.metadata.lng))
              Text(
                messages.fieldsProjectLinksPageUses(
                  Formats.of(context).languageName(language),
                ),
                style: context.text.bodyMedium,
              ),
            Wrap(
              children: [
                AppButton(
                  label: messages.fieldsProjectLinksRefresh,
                  kind: ButtonKind.text,
                  onPressed: () => unawaited(_refresh(model)),
                ),
                AppButton(
                  label: messages.fieldsProjectLinksOpenProject,
                  kind: ButtonKind.text,
                  onPressed: () =>
                      context.go(withOrigin(context, '/projects/$projectId')),
                ),
              ],
            ),
          ],
        ),
      ),
    );
  }
}

class UnlinkedProjectActions extends StatefulWidget {
  const UnlinkedProjectActions({
    required this.sectionKey,
    required this.entry,
    super.key,
  });

  final String sectionKey;
  final Json entry;

  @override
  State<UnlinkedProjectActions> createState() => _UnlinkedProjectActionsState();
}

class _UnlinkedProjectActionsState extends State<UnlinkedProjectActions> {
  String? _busy;
  String? _error;

  Future<bool?> _link(ResumeViewModel model, LibraryProject project) async {
    if (!await confirmSharedProject(context, project, model.resumeId)) {
      return null;
    }
    final linked = await linkToResume(
      model.queue!,
      ProjectLinkEntry(
        sectionKey: widget.sectionKey,
        entryId: widget.entry['id']! as String,
        projectId: project.id,
      ),
      project.id,
    );
    model.takeNotice();
    return linked != null;
  }

  Future<void> _choose(ResumeViewModel model) async {
    final messages = Messages.of(context);
    final project = await pickProject(
      context,
      title: messages.fieldsProjectLinksLinkToProject,
      without: linkedProjectIds(model.document),
    );
    if (project == null || !mounted) return;
    setState(() {
      _busy = messages.fieldsProjectLinksLinkingEntry;
      _error = null;
    });
    final isLinked = await _link(model, project);
    if (!mounted) return;
    setState(() {
      _busy = null;
      _error = (isLinked ?? true) || model.hasUnsent
          ? null
          : messages.fieldsProjectLinksEntryNotLinked;
    });
  }

  Future<void> _save(ResumeViewModel model) async {
    final messages = Messages.of(context);
    final content = projectFromEntry(
      widget.entry,
      lng: model.metadata.lng,
      fallback: messages.localeName,
    );
    if (content == null) {
      setState(
        () => _error = messages.fieldsProjectLinksSaveNeedsTitle(
          maxProjectNameLength,
        ),
      );
      return;
    }
    setState(() {
      _busy = messages.fieldsProjectLinksSaving;
      _error = null;
    });
    final outcome = await context.read<ProjectRepository>().createFrom(content);
    if (!mounted) return;
    switch (outcome) {
      case Failed(:final failure):
        setState(() {
          _busy = null;
          _error = failureText(
            messages,
            failure,
            fallback: messages.fieldsProjectLinksSaveFailed,
          );
        });
      case Done(:final value):
        final isLinked = await _link(model, value);
        if (!mounted) return;
        setState(() {
          _busy = null;
          _error = isLinked ?? false
              ? null
              : messages.fieldsProjectLinksSavedNotLinked;
        });
        if (isLinked ?? false) {
          showNotice(context, messages.fieldsProjectLinksSaved);
        }
    }
  }

  @override
  Widget build(BuildContext context) {
    final messages = Messages.of(context);
    final model = context.watch<ResumeViewModel>();
    final count = context.read<ProjectRepository>().projects?.length ?? 0;
    final isBusy = _busy != null;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        AppButton(
          label: messages.fieldsProjectLinksLinkToProject,
          kind: ButtonKind.text,
          icon: Icons.link,
          onPressed: isBusy ? null : () => unawaited(_choose(model)),
        ),
        if (count >= maxProjects)
          MutedText(messages.projectsLimitReached(maxProjects))
        else
          AppButton(
            label: messages.fieldsProjectLinksSaveToProjects,
            kind: ButtonKind.text,
            icon: Icons.create_new_folder_outlined,
            onPressed: isBusy ? null : () => unawaited(_save(model)),
          ),
        if (_busy case final String busy) MutedText(busy),
        if (_error case final String error)
          StatusBanner(title: error, kind: BannerKind.error),
      ],
    );
  }
}
