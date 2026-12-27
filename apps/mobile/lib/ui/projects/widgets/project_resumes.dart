import 'dart:async';

import 'package:go_router/go_router.dart';
import 'package:material_ui/material_ui.dart';
import 'package:provider/provider.dart';

import '../../../document/document_view.dart';
import '../../../document/resume.dart';
import '../../../l10n/generated/messages.dart';
import '../../../repositories/resume_repository.dart';
import '../../core/app_state.dart';
import '../../core/buttons.dart';
import '../../core/colors.dart';
import '../../core/formats.dart';
import '../../core/notices.dart';
import '../../core/page.dart';
import '../project_linking.dart';
import '../project_view_model.dart';

class ProjectResumesSection extends StatelessWidget {
  const ProjectResumesSection({super.key});

  @override
  Widget build(BuildContext context) {
    final messages = Messages.of(context);
    final model = context.watch<ProjectViewModel>();
    final resumes = model.resumes;
    final problem = model.linkProblem;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        GroupTitle(messages.projectsResumesSection),
        if (resumes == null)
          MutedText(messages.projectsResumesLoading)
        else if (resumes.isEmpty)
          MutedText(messages.projectsNoResumes)
        else
          for (final summary in resumes) _ResumeRow(summary: summary),
        if (problem != null)
          StatusBanner(
            title: switch (problem.problem) {
              LinkProblem.cannotTake => messages.projectsCannotTake(
                problem.title,
              ),
              LinkProblem.busy => messages.projectsResumeBusy(problem.title),
              LinkProblem.needsConnection => messages.commonNeedsConnection,
            },
            kind: BannerKind.error,
          ),
        MutedText(messages.projectsRemoveInResume),
      ],
    );
  }
}

class _ResumeRow extends StatelessWidget {
  const _ResumeRow({required this.summary});

  final ResumeSummary summary;

  @override
  Widget build(BuildContext context) {
    final messages = Messages.of(context);
    final model = context.watch<ProjectViewModel>();
    final metadata = summary.metadata;
    final isLinked = model.linkedResumeIds.contains(summary.id);
    final project = model.project;
    final fallback = project.text.containsKey(metadata.lng.split('-').first)
        ? null
        : messages.projectsPageUses(
            Formats.of(context).languageName(project.defaultLanguage),
          );
    final mark = metadata.isPublic
        ? messages.projectsPublicMark
        : messages.projectsDraftMark;
    return Padding(
      padding: const EdgeInsets.symmetric(vertical: 8),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Text(metadata.title, style: context.text.titleMedium),
          MutedText(isLinked ? '$mark · ${messages.projectsShown}' : mark),
          if (fallback != null)
            MutedText(fallback, style: context.text.bodySmall),
          if (isLinked)
            AppButton(
              label: messages.projectsOpenInEditor,
              semanticLabel:
                  '${messages.projectsOpenInEditor}: ${metadata.title}',
              kind: ButtonKind.text,
              onPressed: () => _open(context, model),
            )
          else
            AppButton(
              label: model.linking == summary.id
                  ? messages.projectsWorking
                  : messages.projectsAddToResume,
              semanticLabel:
                  '${messages.projectsAddToResume}: ${metadata.title}',
              kind: ButtonKind.outline,
              needsConnection: true,
              isOffline: context.watch<AppState>().isOffline,
              disabledReason: model.isBlocked
                  ? messages.trackProjectUnsent
                  : null,
              onPressed: model.isBlocked || model.linking != null
                  ? null
                  : () => unawaited(_add(context, model)),
            ),
        ],
      ),
    );
  }

  void _open(BuildContext context, ProjectViewModel model) {
    final document = context
        .read<ResumeRepository>()
        .queueOf(summary.id)
        ?.current
        .document;
    final entry = document == null
        ? null
        : linkedEntry(document, model.projectId);
    context.go(
      withOrigin(
        context,
        entry == null
            ? '/resumes/${summary.id}'
            : '/resumes/${summary.id}/sections/'
                  '${Uri.encodeComponent(entry.sectionKey)}'
                  '/entries/${entry.entryId}',
      ),
    );
  }

  Future<void> _add(BuildContext context, ProjectViewModel model) async {
    final messages = Messages.of(context);
    if (!await confirmSharedProject(context, model.project, summary.id)) return;
    final title = await model.addTo(summary);
    if (title != null && context.mounted) {
      showNotice(context, messages.projectsLinkedTo(title));
    }
  }
}
