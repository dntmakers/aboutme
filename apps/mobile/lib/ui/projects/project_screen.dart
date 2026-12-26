import 'dart:async';

import 'package:go_router/go_router.dart';
import 'package:material_ui/material_ui.dart';
import 'package:provider/provider.dart';

import '../../document/dates.dart';
import '../../document/fields.dart';
import '../../document/project.dart';
import '../../document/resume.dart';
import '../../editing/resume_queue.dart';
import '../../l10n/generated/messages.dart';
import '../../repositories/outcome.dart';
import '../core/app_state.dart';
import '../core/buttons.dart';
import '../core/chips.dart';
import '../core/failure_text.dart';
import '../core/fields.dart';
import '../core/month_year_field.dart';
import '../core/notices.dart';
import '../core/page.dart';
import '../core/sheets.dart';
import '../resume/field_labels.dart';
import 'project_conflict_screen.dart';
import 'project_linking.dart';
import 'project_view_model.dart';
import 'widgets/address_sheet.dart';
import 'widgets/project_evidence.dart';
import 'widgets/project_proposals.dart';
import 'widgets/project_resumes.dart';
import 'widgets/project_texts.dart';
import 'widgets/project_tracks.dart';

class ProjectScreen extends StatelessWidget {
  const ProjectScreen({required this.projectId, super.key});

  final String projectId;

  @override
  Widget build(BuildContext context) => ChangeNotifierProvider(
    key: ValueKey(projectId),
    create: (context) => ProjectViewModel(
      context.read(),
      context.read(),
      context.read<AppState>(),
      projectId,
    ),
    child: const _Project(),
  );
}

class _Project extends StatelessWidget {
  const _Project();

  @override
  Widget build(BuildContext context) {
    final messages = Messages.of(context);
    final model = context.watch<ProjectViewModel>();
    if (model.isGone) {
      return AppPage(
        title: messages.projectsTitle,
        children: [
          NotFoundPanel(
            title: messages.projectsNotFoundTitle,
            body: messages.projectsNotFoundDescription,
            action: messages.projectsBackToProjects,
            onAction: () => context.go('/projects'),
          ),
        ],
      );
    }
    if (!model.isReady) return _opening(context, model);
    final project = model.project;
    final state = context.watch<AppState>();
    final public = model.publicResumes;
    return AppPage(
      title: projectName(messages, project),
      titleDetail: const ProjectMark(),
      backTo: originOf(context),
      result: model.journalIsFull
          ? StatusBanner(
              title: messages.resumeJournalFull,
              kind: BannerKind.error,
              onClose: model.dismissJournalFull,
            )
          : null,
      children: [
        ..._banners(context, model),
        if (public.isNotEmpty) ...[
          MutedText(
            messages.projectPublicNote(
              public.map((item) => item.metadata.title).join(', '),
            ),
          ),
          const SizedBox(height: 8),
        ],
        if (state.offers.changeReview) const ProjectProposalsSection(),
        const ProjectTexts(),
        const _Details(),
        if (state.offers.githubEvidence) const ProjectEvidenceSection(),
        const ProjectResumesSection(),
        if (state.offers.tracks) ProjectTracksSection(project.id),
        GroupTitle(messages.projectsAddressSection),
        Text(project.slug),
        const SizedBox(height: 8),
        Align(
          alignment: AlignmentDirectional.centerStart,
          child: AppButton(
            label: messages.projectsChangeAddress,
            kind: ButtonKind.outline,
            needsConnection: true,
            isOffline: state.isOffline,
            onPressed: () => unawaited(showAddressSheet(context, model)),
          ),
        ),
        GroupTitle(messages.projectsDeleteSection),
        MutedText(messages.projectsDeleteHelp),
        const SizedBox(height: 8),
        AppButton(
          label: messages.projectsDeleteProject,
          kind: ButtonKind.destructive,
          needsConnection: true,
          isOffline: state.isOffline,
          onPressed: () => unawaited(_delete(context, model)),
        ),
      ],
    );
  }

  static Widget _opening(BuildContext context, ProjectViewModel model) {
    final messages = Messages.of(context);
    final failure = model.failure;
    return AppPage(
      title: messages.projectsTitle,
      children: [
        if (failure == null)
          SkeletonList(
            count: 4,
            height: 64,
            label: messages.projectsLoadingProject,
          )
        else
          ErrorState(
            message: failureText(
              messages,
              failure,
              fallback: messages.projectsProjectUnavailable,
            ),
            action: messages.commonTryAgain,
            onAction: () => unawaited(model.open()),
          ),
      ],
    );
  }

  static List<Widget> _banners(BuildContext context, ProjectViewModel model) {
    final messages = Messages.of(context);
    final conflicts = model.conflicts.length;
    final saveState = model.saveState;
    return [
      for (final banner in [
        if (conflicts > 0)
          StatusBanner(
            title: messages.resumeConflictBanner(conflicts),
            kind: BannerKind.error,
            action: messages.resumeReview,
            onAction: () => unawaited(showProjectConflicts(context, model)),
          ),
        if (saveState == SaveState.error && conflicts == 0)
          StatusBanner(
            title: messages.projectsSaveInvalid,
            kind: BannerKind.error,
            action: messages.commonTryAgain,
            onAction: () => unawaited(model.queue?.retry()),
          ),
      ])
        Padding(padding: const EdgeInsets.only(bottom: 12), child: banner),
    ];
  }

  static Future<void> _delete(
    BuildContext context,
    ProjectViewModel model,
  ) async {
    final router = GoRouter.of(context);
    final isDeleted = await confirmDeleteProject(context, model, model.delete);
    if (isDeleted) router.go('/projects');
  }
}

Future<bool> confirmDeleteProject(
  BuildContext context,
  ProjectViewModel model,
  Send<void> send, {
  String? fallback,
}) {
  final messages = Messages.of(context);
  final linked = model.linkedResumeIds;
  final titles = [
    for (final summary in model.resumes ?? const <ResumeSummary>[])
      if (linked.contains(summary.id)) summary.metadata.title,
  ];
  Future<ActionResult> delete({bool isResend = false}) async =>
      switch (await send(isResend: isResend)) {
        Done() => const ActionDone(),
        Failed(failure: Failure(kind: FailureKind.reauthRequired)) =>
          ActionNeedsReauth(() => delete(isResend: true)),
        Failed(:final failure) => ActionFailed(
          failureText(
            messages,
            failure,
            fallback: failure.kind == FailureKind.changed
                ? messages.trackAddProjectChanged
                : fallback ?? messages.projectsTryAgain,
          ),
        ),
      };
  return showConfirm(
    context,
    title: messages.projectsDeleteTitle,
    paragraphs: [
      messages.projectsDeleteDescription(projectName(messages, model.project)),
      if (linked.isNotEmpty) messages.projectsDeleteLinked(linked.length),
      if (titles.isNotEmpty) titles.join(', '),
      if (model.publicResumes.isNotEmpty) messages.projectProposalsDeletePages,
    ],
    action: messages.projectsDeleteProject,
    busyLabel: messages.projectsWorking,
    kind: ButtonKind.destructive,
    onConfirm: delete,
  );
}

class _Details extends StatelessWidget {
  const _Details();

  @override
  Widget build(BuildContext context) {
    final messages = Messages.of(context);
    final model = context.watch<ProjectViewModel>();
    final project = model.project;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        GroupTitle(messages.projectsDetailsSection),
        DateRangeField(
          value: DateRangeDraft.fromJson(project.dates),
          isMarked: model.conflictsAt(const ['dates']),
          holdAs: '${model.projectId}.dates',
          onCommit: (range) => model.edit(const [
            'dates',
          ], range.isEmpty ? null : range.toJson()),
        ),
        _LinkField(
          path: 'repositoryUrl',
          label: messages.projectsRepositoryUrl,
          value: project.repositoryUrl,
        ),
        _LinkField(
          path: 'demoUrl',
          label: messages.projectsDemoUrl,
          value: project.demoUrl,
        ),
        ChipInput(
          label: messages.projectsTechnologies,
          values: project.technologies,
          hint: messages.projectTechnologiesHintTouch,
          maxCount: maxTechnologies,
          maxLength: maxTechnologyLength,
          fullMessage: messages.projectsTechnologiesFull(maxTechnologies),
          tooLongMessage: messages.projectsTechnologyTooLong(
            maxTechnologyLength,
          ),
          removeName: messages.projectsRemoveTechnology,
          onChanged: (values) => model.edit(const [
            'technologies',
          ], values.isEmpty ? null : values),
        ),
      ],
    );
  }
}

class _LinkField extends StatelessWidget {
  const _LinkField({
    required this.path,
    required this.label,
    required this.value,
  });

  final String path;
  final String label;
  final String value;

  @override
  Widget build(BuildContext context) {
    final messages = Messages.of(context);
    final model = context.watch<ProjectViewModel>();
    final path = [this.path];
    final issue = model.issueAt(path);
    return CommitField(
      label: label,
      value: value,
      hint: messages.projectsLinkHint,
      keyboardType: TextInputType.url,
      isMarked: model.conflictsAt(path),
      error: issue == null ? null : issueText(messages, issue),
      holdAs: '${model.projectId}.${this.path}',
      normalize: withScheme,
      check: (link) => isHttpsLink(link) ? null : messages.projectsErrorsHttps,
      onCommit: (link) => model.edit(path, link.isEmpty ? null : link),
    );
  }
}
