import 'dart:async';

import 'package:go_router/go_router.dart';
import 'package:material_ui/material_ui.dart';
import 'package:provider/provider.dart';

import '../../l10n/generated/messages.dart';
import '../../repositories/proposals.dart';
import '../core/app_state.dart';
import '../core/colors.dart';
import '../core/failure_text.dart';
import '../core/formats.dart';
import '../core/notices.dart';
import '../core/page.dart';
import '../resume/resume_view_model.dart';
import 'proposals_view_model.dart';
import 'widgets/proposal_group.dart';

class ProposalsScreen extends StatelessWidget {
  const ProposalsScreen({super.key});

  @override
  Widget build(BuildContext context) => ChangeNotifierProvider(
    create: (context) =>
        ProposalsViewModel(context.read<ResumeViewModel>(), context.read()),
    child: const _Proposals(),
  );
}

class _Proposals extends StatefulWidget {
  const _Proposals();

  @override
  State<_Proposals> createState() => _ProposalsState();
}

class _ProposalsState extends State<_Proposals> {
  final Map<String, FocusNode> _titles = {};
  final FocusNode _banner = FocusNode();
  late final AppLifecycleListener _lifecycle;
  late final ProposalsViewModel _model = context.read<ProposalsViewModel>();
  List<String> _order = const [];

  @override
  void initState() {
    super.initState();
    _lifecycle = AppLifecycleListener(onResume: () => unawaited(_model.load()));
    _model.addListener(_follow);
  }

  @override
  void dispose() {
    _model.removeListener(_follow);
    _lifecycle.dispose();
    _banner.dispose();
    for (final node in _titles.values) {
      node.dispose();
    }
    super.dispose();
  }

  FocusNode _focusOf(String id) => _titles[id] ??= FocusNode();

  void _follow() {
    if (!mounted) return;
    final messages = Messages.of(context);
    for (final MapEntry(key: name, value: count)
        in _model.takeArrivals().entries) {
      announce(
        context,
        messages.proposalsArrived(
          count,
          name.isEmpty ? messages.proposalsAssistantUnnamed : name,
        ),
      );
    }
    if (_model.takeWithdrawals()) {
      announce(context, messages.proposalsWithdrawn);
    }
    final next = [
      for (final proposal in _model.proposals ?? const <ResumeProposal>[])
        for (final change in proposal.changes) change.id,
    ];
    final gone = _order.indexWhere((id) => !next.contains(id));
    if (gone >= 0) {
      final after = _order.skip(gone).where(next.contains).firstOrNull;
      final before = _order.take(gone).where(next.contains).lastOrNull;
      final target = after ?? before;
      WidgetsBinding.instance.addPostFrameCallback((_) {
        if (!mounted) return;
        (target == null ? _banner : _focusOf(target)).requestFocus();
      });
    }
    _order = next;
  }

  @override
  Widget build(BuildContext context) {
    final messages = Messages.of(context);
    final model = context.watch<ProposalsViewModel>();
    final proposals = model.proposals;
    final failure = model.failure;
    final isOffline = context.watch<AppState>().isOffline;
    return AppPage(
      title: messages.editorProposals,
      onRefresh: model.load,
      result: _result(messages, model),
      actions: [
        if (model.count > 0)
          Padding(
            padding: const EdgeInsetsDirectional.only(end: 16),
            child: MutedText(
              messages.proposalsCount(model.count),
              name: messages.proposalsCountName(model.count),
            ),
          ),
      ],
      children: [
        MutedText(messages.proposalsLead),
        const SizedBox(height: 12),
        if (proposals == null)
          if (failure == null)
            SkeletonList(count: 3, height: 96, label: messages.proposalsLoading)
          else
            ErrorState(
              message: isOffline
                  ? messages.commonNeedsConnection
                  : failureText(
                      messages,
                      failure,
                      fallback: messages.proposalsLoadFailed,
                    ),
              action: messages.commonTryAgain,
              onAction: () => unawaited(model.load()),
            )
        else
          ..._loaded(context, model, proposals),
      ],
    );
  }

  Widget? _result(Messages messages, ProposalsViewModel model) {
    final decided = model.decided;
    if (decided != null) {
      return Focus(
        focusNode: _banner,
        child: _DecidedBanner(decided: decided, onClose: model.closeResult),
      );
    }
    return model.isGone
        ? StatusBanner(
            title: messages.proposalsGone,
            kind: BannerKind.error,
            onClose: model.closeResult,
          )
        : null;
  }

  List<Widget> _loaded(
    BuildContext context,
    ProposalsViewModel model,
    List<ResumeProposal> proposals,
  ) {
    final messages = Messages.of(context);
    final resume = context.watch<ResumeViewModel>();
    final isOffline = context.watch<AppState>().isOffline;
    final metadata = resume.savedMetadata;
    final isReviewOn = metadata.reviewEnabled ?? true;
    Widget spaced(Widget child) =>
        Padding(padding: const EdgeInsets.only(bottom: 12), child: child);
    final loadedAt = model.loadedAt;
    return [
      if (proposals.isNotEmpty) ...[
        spaced(
          Text(
            resume.isPublic
                ? messages.proposalsPublicNote(resume.publicLink)
                : messages.proposalsPrivateNote,
            style: context.text.bodyLarge?.copyWith(
              fontWeight: FontWeight.w600,
              fontVariations: const [FontVariation('wght', 600)],
            ),
          ),
        ),
        if (!resume.isPublic)
          spaced(StatusBanner(title: messages.proposalsUnpublishedNote))
        else if (!isReviewOn)
          spaced(StatusBanner(title: messages.proposalsReviewOffNote)),
      ],
      if (isOffline && loadedAt != null)
        spaced(
          StatusBanner(
            title: messages.proposalsOffline(
              Formats.of(context).time(loadedAt),
            ),
          ),
        )
      else if (model.failure != null)
        spaced(
          StatusBanner(
            title: messages.proposalsLoadFailed,
            kind: BannerKind.error,
            action: messages.commonTryAgain,
            onAction: () => unawaited(model.load()),
          ),
        ),
      if (proposals.isEmpty)
        EmptyState(
          title: messages.proposalsEmptyTitle,
          body: !resume.isPublic
              ? messages.proposalsEmptyUnpublished
              : isReviewOn
              ? messages.proposalsEmptyOn
              : messages.proposalsEmptyOff,
          action: resume.isPublic && !isReviewOn
              ? messages.proposalsOpenPublish
              : null,
          onAction: resume.isPublic && !isReviewOn
              ? () => context.go('/resumes/${resume.resumeId}/publish')
              : null,
        )
      else ...[
        for (final proposal in proposals)
          ProposalGroup(
            key: ValueKey(proposal.id),
            proposal: proposal,
            focusOf: _focusOf,
          ),
        MutedText(messages.proposalsRetention, style: context.text.bodySmall),
      ],
    ];
  }
}

class _DecidedBanner extends StatelessWidget {
  const _DecidedBanner({required this.decided, required this.onClose});

  final Decided decided;
  final VoidCallback onClose;

  @override
  Widget build(BuildContext context) {
    final messages = Messages.of(context);
    final resume = context.watch<ResumeViewModel>();
    final isAccepted = decided.decision == Decision.accept;
    return StatusBanner(
      title: switch (decided.decision) {
        Decision.accept =>
          resume.isPublic
              ? messages.proposalsAcceptedPublic(
                  decided.count,
                  resume.publicLink,
                )
              : messages.proposalsAcceptedPrivate(decided.count),
        Decision.reject => messages.proposalsRejected(decided.count),
        Decision.dismiss => messages.proposalsDismissed,
      },
      kind: BannerKind.success,
      onClose: onClose,
      action: isAccepted ? messages.proposalsOpenHistory : null,
      onAction: isAccepted
          ? () => context.go('/resumes/${resume.resumeId}/history')
          : null,
    );
  }
}
