import 'dart:async';

import 'package:go_router/go_router.dart';
import 'package:material_ui/material_ui.dart';
import 'package:provider/provider.dart';

import '../../document/project.dart';
import '../../editing/resume_queue.dart';
import '../../l10n/generated/messages.dart';
import '../core/app_state.dart';
import '../core/buttons.dart';
import '../core/chips.dart';
import '../core/colors.dart';
import '../core/failure_text.dart';
import '../core/formats.dart';
import '../core/notices.dart';
import '../core/page.dart';
import '../core/status.dart';
import '../core/unreadable_notice.dart';
import 'new_project_sheet.dart';
import 'project_linking.dart';
import 'projects_view_model.dart';

class ProjectsScreen extends StatelessWidget {
  const ProjectsScreen({super.key});

  @override
  Widget build(BuildContext context) => ChangeNotifierProvider(
    create: (context) => ProjectsViewModel(context.read()),
    child: const _Projects(),
  );
}

class _Projects extends StatelessWidget {
  const _Projects();

  @override
  Widget build(BuildContext context) {
    final messages = Messages.of(context);
    final model = context.watch<ProjectsViewModel>();
    final state = context.watch<AppState>();
    final projects = model.projects;
    final failure = model.failure;
    final reason = messages.projectsLimitReached(maxProjects);
    return AppPage(
      onRefresh: model.refresh,
      children: [
        RootHeader(
          title: messages.projectsTitle,
          detail: projects == null
              ? null
              : messages.projectsCount(projects.length, maxProjects),
          action: AppButton(
            label: messages.projectsNewProject,
            icon: Icons.add,
            needsConnection: true,
            isOffline: state.isOffline,
            disabledReason: model.isFull ? reason : null,
            onPressed: model.isFull
                ? null
                : () => unawaited(showNewProject(context)),
          ),
        ),
        MutedText(messages.projectsLead),
        const SizedBox(height: 16),
        for (final id in model.unreadable)
          UnreadableNotice(
            title: messages.projectJournalUnreadable,
            text: model.unreadableText(id),
            onClose: () => model.dismissUnreadable(id),
          ),
        if (projects == null)
          failure == null
              ? SkeletonList(
                  count: 3,
                  height: 88,
                  label: messages.projectsLoading,
                )
              : ErrorState(
                  message: failureText(
                    messages,
                    failure,
                    fallback: messages.projectsUnavailable,
                  ),
                  action: messages.commonTryAgain,
                  onAction: () => unawaited(model.refresh()),
                )
        else if (projects.isEmpty)
          EmptyState(title: messages.projectsEmpty)
        else
          Semantics(
            label: messages.projectsListLabel,
            container: true,
            explicitChildNodes: true,
            child: Material(
              color: context.colors.surface,
              clipBehavior: Clip.antiAlias,
              shape: RoundedRectangleBorder(
                borderRadius: BorderRadius.circular(10),
                side: BorderSide(color: context.colors.outlineVariant),
              ),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  for (final (index, project) in projects.indexed) ...[
                    if (index > 0) const Divider(height: 1),
                    _ProjectRow(
                      project: project,
                      saveState: model.saveStateOf(project.id),
                      showsPending: state.offers.changeReview,
                    ),
                  ],
                ],
              ),
            ),
          ),
      ],
    );
  }
}

class TechnologyChips extends StatelessWidget {
  const TechnologyChips(this.technologies, {super.key});

  final List<String> technologies;

  @override
  Widget build(BuildContext context) => Wrap(
    spacing: 6,
    runSpacing: 4,
    children: [
      for (final item in technologies.take(3)) Tag(item),
      if (technologies.length > 3)
        Tag(
          Messages.of(context)
              .projectsMoreTechnologies(technologies.length - 3),
        ),
    ],
  );
}

class _ProjectRow extends StatelessWidget {
  const _ProjectRow({
    required this.project,
    required this.saveState,
    required this.showsPending,
  });

  final LibraryProject project;
  final SaveState saveState;
  final bool showsPending;

  @override
  Widget build(BuildContext context) {
    final messages = Messages.of(context);
    final name = projectName(messages, project);
    final locale = Locale(project.defaultLanguage);
    final role = project.textOf(project.defaultLanguage, 'role');
    final pending = project.pendingProposalCount;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        MergeSemantics(
          child: InkWell(
            onTap: () => context.go('/projects/${project.id}'),
            child: Padding(
              padding: const EdgeInsets.all(16),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Text(name, locale: locale, style: context.text.titleMedium),
                  if (role.isNotEmpty) MutedText(role),
                  if (project.technologies.isNotEmpty) ...[
                    const SizedBox(height: 6),
                    TechnologyChips(project.technologies),
                  ],
                  const SizedBox(height: 6),
                  if (saveState == SaveState.saved)
                    MutedText(
                      messages.projectsUpdated(
                        Formats.of(context).relative(project.updatedAt),
                      ),
                      style: context.text.bodySmall,
                    )
                  else
                    StateMark(markOf(saveState)),
                ],
              ),
            ),
          ),
        ),
        if (showsPending && pending > 0)
          Padding(
            padding: const EdgeInsets.fromLTRB(16, 0, 16, 12),
            child: Align(
              alignment: AlignmentDirectional.centerStart,
              child: AppButton(
                label: messages.projectsPending(pending),
                semanticLabel: messages.projectsPendingName(pending, name),
                kind: ButtonKind.outline,
                onPressed: () => context.go('/projects/${project.id}'),
              ),
            ),
          ),
      ],
    );
  }
}
