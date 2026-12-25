import 'dart:async';

import 'package:go_router/go_router.dart';
import 'package:material_ui/material_ui.dart';
import 'package:provider/provider.dart';

import '../../../document/resume.dart';
import '../../../l10n/generated/messages.dart';
import '../../../repositories/outcome.dart';
import '../../../repositories/proposals.dart';
import '../../core/app_state.dart';
import '../../core/buttons.dart';
import '../../core/chips.dart';
import '../../core/colors.dart';
import '../../core/dashed_box.dart';
import '../../core/formats.dart';
import '../../core/notices.dart';
import '../../core/page.dart';
import '../../core/sheets.dart';
import '../../proposals/proposals_view_model.dart';
import '../../proposals/widgets/claims_block.dart';
import '../project_linking.dart';
import '../project_proposals_view_model.dart';
import '../project_screen.dart';
import '../project_view_model.dart';
import 'project_changes.dart';

class ProjectProposalsSection extends StatelessWidget {
  const ProjectProposalsSection({super.key});

  @override
  Widget build(BuildContext context) => ChangeNotifierProvider(
    create: (context) =>
        ProjectProposalsViewModel(context.read(), context.read()),
    child: const _Section(),
  );
}

class _Section extends StatelessWidget {
  const _Section();

  @override
  Widget build(BuildContext context) {
    final messages = Messages.of(context);
    final model = context.watch<ProjectProposalsViewModel>();
    final proposals = model.proposals;
    final notice = model.notice;
    final failure = model.failure;
    if (proposals.isEmpty && notice == null && failure == null) {
      return const SizedBox.shrink();
    }
    final public = model.publishedResumeIds.length;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        GroupTitle(messages.projectProposalsTitle),
        if (failure != null)
          StatusBanner(
            title: messages.projectProposalsLoadFailed,
            kind: BannerKind.error,
            action: messages.commonTryAgain,
            onAction: () => unawaited(model.load()),
          ),
        if (notice != null)
          StatusBanner(
            title: switch (notice) {
              ProjectDecisionNotice.accepted =>
                public > 0
                    ? messages.projectProposalsAcceptedPublic(public)
                    : messages.projectProposalsAccepted,
              ProjectDecisionNotice.gone => messages.proposalsGone,
            },
            kind: notice == ProjectDecisionNotice.accepted
                ? BannerKind.success
                : BannerKind.info,
          ),
        if (proposals.isNotEmpty && model.isBlocked)
          Padding(
            padding: const EdgeInsets.symmetric(vertical: 8),
            child: MutedText(messages.proposalsBlocked),
          ),
        for (final proposal in proposals)
          _ProposalCard(key: ValueKey(proposal.id), proposal: proposal),
      ],
    );
  }
}

class _ProposalCard extends StatelessWidget {
  const _ProposalCard({required this.proposal, super.key});

  final ProjectProposal proposal;

  @override
  Widget build(BuildContext context) {
    final content = Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        ..._header(context),
        if (proposal.isStale) ..._stale(context) else ..._pending(context),
      ],
    );
    return Padding(
      padding: const EdgeInsets.only(top: 12),
      child: proposal.isStale
          ? DashedBox(strokeWidth: 1, child: content)
          : Material(
              color: context.colors.surface,
              shape: RoundedRectangleBorder(
                borderRadius: BorderRadius.circular(10),
                side: BorderSide(color: context.colors.outlineVariant),
              ),
              child: Padding(padding: const EdgeInsets.all(12), child: content),
            ),
    );
  }

  String _name(Messages messages) => proposal.source.name.isEmpty
      ? messages.proposalsAssistantUnnamed
      : proposal.source.name;

  List<Widget> _header(BuildContext context) {
    final messages = Messages.of(context);
    final model = context.watch<ProjectProposalsViewModel>();
    return [
      Row(
        children: [
          const Icon(Icons.smart_toy_outlined, size: 20),
          const SizedBox(width: 8),
          Expanded(
            child: Text(
              '${_name(messages)} · '
              '${Formats.of(context).time(proposal.updatedAt)}',
              style: context.text.labelMedium,
            ),
          ),
          if (model.wasUpdated(proposal.id)) Tag(messages.proposalsUpdatedTag),
        ],
      ),
      const SizedBox(height: 8),
    ];
  }

  List<Widget> _pending(BuildContext context) {
    final messages = Messages.of(context);
    final model = context.watch<ProjectProposalsViewModel>();
    final project = context.watch<ProjectViewModel>();
    final isOffline = context.watch<AppState>().isOffline;
    final decision = model.decisionOn(proposal.id);
    final published = model.publishedResumeIds;
    final linked = project.linkedResumeIds.length;
    final proposed = proposal.proposed;
    final changes = proposed == null
        ? const <ProjectChange>[]
        : projectChanges(Formats.of(context), model.current, proposed);
    final failed =
        model.alertOn(proposal.id)?.problem == DecisionProblem.network;
    return [
      Text(
        proposal.isDeletion
            ? messages.projectProposalsLeadDelete(_name(messages))
            : messages.projectProposalsLeadUpdate(_name(messages)),
        style: context.text.bodyLarge,
      ),
      if (proposal.isDeletion) ...[
        if (linked > 0) Text(messages.projectsDeleteLinked(linked)),
        if (published.isNotEmpty) Text(messages.projectProposalsDeletePages),
      ] else ...[
        MutedText(messages.projectProposalsChangedFields(changes.length)),
        ProjectChangeParts(changes),
      ],
      if (proposal.claims.isNotEmpty) ClaimsBlock(proposal.claims),
      const SizedBox(height: 12),
      Text(
        published.isEmpty
            ? messages.projectProposalsPrivateEffect
            : messages.projectProposalsPublicEffect(
                published.length,
                _titles(project, published),
              ),
        style: context.text.titleSmall,
      ),
      MutedText(messages.projectProposalsNoUndo),
      if (model.proposals.length > 1)
        MutedText(messages.projectProposalsSeveral),
      const SizedBox(height: 12),
      ..._alert(context),
      Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Expanded(
            child: AppButton(
              label: decision == Decision.accept
                  ? messages.proposalsAccepting
                  : failed
                  ? messages.commonTryAgain
                  : messages.proposalsAccept,
              semanticLabel: '${messages.proposalsAccept}: ${_name(messages)}',
              needsConnection: true,
              isOffline: isOffline,
              onPressed: model.isBusy || model.isBlocked
                  ? null
                  : () => unawaited(_accept(context, model, project)),
            ),
          ),
          const SizedBox(width: 8),
          Expanded(
            child: _RejectButton(
              proposal: proposal,
              label: decision == Decision.reject
                  ? messages.proposalsRejecting
                  : messages.proposalsReject,
            ),
          ),
        ],
      ),
    ];
  }

  static String _titles(ProjectViewModel project, List<String> ids) => [
    for (final summary in project.resumes ?? const <ResumeSummary>[])
      if (ids.contains(summary.id)) summary.metadata.title,
  ].join(', ');

  List<Widget> _stale(BuildContext context) {
    final messages = Messages.of(context);
    final model = context.watch<ProjectProposalsViewModel>();
    final proposed = proposal.proposed;
    return [
      Text(messages.projectProposalsStale, style: context.text.bodyMedium),
      if (proposed != null)
        Disclosure(
          label: messages.proposalsStaleShow,
          child: ProjectChangeParts(
            projectChanges(
              Formats.of(context),
              model.current,
              proposed,
              isProposedOnly: true,
            ),
          ),
        ),
      if (proposal.claims.isNotEmpty) ClaimsBlock(proposal.claims),
      const SizedBox(height: 8),
      ..._alert(context),
      Align(
        alignment: AlignmentDirectional.centerStart,
        child: _RejectButton(
          proposal: proposal,
          label: model.decisionOn(proposal.id) == null
              ? messages.proposalsDismiss
              : messages.proposalsDismissing,
        ),
      ),
    ];
  }

  List<Widget> _alert(BuildContext context) {
    final messages = Messages.of(context);
    final alert = context.watch<ProjectProposalsViewModel>().alertOn(
      proposal.id,
    );
    if (alert == null) return const [];
    return [
      StatusBanner(
        title: switch (alert.address) {
          AddressProblem.taken => messages.projectsSlugTaken,
          AddressProblem.held => messages.projectsSlugHeld,
          null => switch (alert.problem) {
            DecisionProblem.changed => messages.proposalsChanged,
            DecisionProblem.stale => messages.projectProposalsStaleNow,
            DecisionProblem.revision => messages.trackAddProjectChanged,
            DecisionProblem.invalid => messages.projectProposalsInvalid,
            DecisionProblem.network => messages.proposalsNetwork,
            DecisionProblem.busy => messages.proposalsBusy,
            DecisionProblem.failed => messages.proposalsFailed,
          },
        },
        kind: BannerKind.error,
        isAssertive: true,
      ),
      const SizedBox(height: 12),
    ];
  }

  Future<void> _accept(
    BuildContext context,
    ProjectProposalsViewModel model,
    ProjectViewModel project,
  ) async {
    if (!proposal.isDeletion) {
      final outcome = await model.accept(proposal);
      if (outcome
          case Failed(failure: Failure(kind: FailureKind.reauthRequired))
          when context.mounted) {
        await showReauth(context);
      }
      return;
    }
    final messages = Messages.of(context);
    final router = GoRouter.of(context);
    final name = projectName(messages, project.saved);
    final isDeleted = await confirmDeleteProject(
      context,
      project,
      () => model.accept(proposal),
      fallback: messages.proposalsFailed,
    );
    if (!isDeleted) return;
    if (context.mounted) {
      showNotice(context, messages.projectProposalsDeletedByAccept(name));
    }
    router.go('/projects');
  }
}

class _RejectButton extends StatelessWidget {
  const _RejectButton({required this.proposal, required this.label});

  final ProjectProposal proposal;
  final String label;

  @override
  Widget build(BuildContext context) {
    final messages = Messages.of(context);
    final model = context.watch<ProjectProposalsViewModel>();
    return AppButton(
      label: label,
      kind: ButtonKind.outline,
      needsConnection: true,
      isOffline: context.watch<AppState>().isOffline,
      onPressed: model.isBusy
          ? null
          : () => unawaited(_reject(context, model, messages)),
    );
  }

  Future<void> _reject(
    BuildContext context,
    ProjectProposalsViewModel model,
    Messages messages,
  ) async {
    final outcome = await model.reject(proposal);
    if (outcome is Done && context.mounted) {
      showNotice(
        context,
        proposal.isStale
            ? messages.projectProposalsDismissed
            : messages.projectProposalsRejected,
      );
    }
  }
}
