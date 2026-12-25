import 'dart:async';

import 'package:material_ui/material_ui.dart';
import 'package:provider/provider.dart';

import '../../../l10n/generated/messages.dart';
import '../../../repositories/proposals.dart';
import '../../core/app_state.dart';
import '../../core/buttons.dart';
import '../../core/chips.dart';
import '../../core/colors.dart';
import '../../core/dashed_box.dart';
import '../../core/formats.dart';
import '../../core/notices.dart';
import '../../core/page.dart';
import '../../resume/resume_screen.dart';
import '../../resume/resume_view_model.dart';
import '../part_forms.dart';
import '../proposals_view_model.dart';
import 'change_part.dart';
import 'claims_block.dart';

const int _partsShown = 6;

String alertText(
  Messages messages,
  DecisionAlert alert, {
  bool isGroup = false,
}) => switch (alert.problem) {
  DecisionProblem.changed =>
    isGroup ? messages.proposalsChangedAll : messages.proposalsChanged,
  DecisionProblem.stale =>
    isGroup
        ? messages.proposalsStaleAll(alert.staleCount)
        : messages.proposalsStaleNow,
  DecisionProblem.revision => messages.proposalsRevisionChanged,
  DecisionProblem.invalid =>
    isGroup ? messages.proposalsInvalidAll : messages.proposalsInvalid,
  DecisionProblem.linked => messages.proposalsProjectLinked,
  DecisionProblem.network => messages.proposalsNetwork,
  DecisionProblem.busy => messages.proposalsBusy,
  DecisionProblem.failed => messages.proposalsFailed,
};

class ChangeCard extends StatefulWidget {
  const ChangeCard({
    required this.proposal,
    required this.change,
    required this.titleFocus,
    super.key,
  });

  final ResumeProposal proposal;
  final ProposalChange change;
  final FocusNode titleFocus;

  @override
  State<ChangeCard> createState() => _ChangeCardState();
}

class _ChangeCardState extends State<ChangeCard> {
  bool _showsAllParts = false;

  @override
  Widget build(BuildContext context) {
    final change = widget.change;
    final content = Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        _header(context),
        if (change.isStale) ..._stale(context) else ..._pending(context),
      ],
    );
    return Padding(
      padding: const EdgeInsets.only(bottom: 12),
      child: change.isStale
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

  Widget _header(BuildContext context) {
    final messages = Messages.of(context);
    final formats = Formats.of(context);
    final change = widget.change;
    final name = widget.proposal.source.name;
    final at = change.updatedAt;
    final isRecent = DateTime.now().difference(at) < const Duration(days: 7);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Focus(
          focusNode: widget.titleFocus,
          child: Semantics(
            header: true,
            child: Text(
              changeTitle(messages, change),
              maxLines: 2,
              overflow: TextOverflow.ellipsis,
              style: context.text.titleSmall,
            ),
          ),
        ),
        if (context.watch<ProposalsViewModel>().wasUpdated(change.id)) ...[
          const SizedBox(height: 4),
          Tag(messages.proposalsUpdatedTag),
        ],
        const SizedBox(height: 2),
        MutedText(
          [
            if (name.isEmpty) messages.proposalsAssistantUnnamed else name,
            formats.time(at),
            if (isRecent) formats.relative(at),
          ].join(' · '),
          style: context.text.bodySmall,
        ),
      ],
    );
  }

  List<Widget> _parts(BuildContext context, {bool isProposedOnly = false}) {
    final messages = Messages.of(context);
    final items = shownItems(widget.change);
    final shown = _showsAllParts || items.length <= _partsShown
        ? items
        : items.sublist(0, _partsShown);
    return [
      for (final item in shown)
        ChangePart(
          key: ValueKey(item.key),
          item: item,
          change: widget.change,
          isProposedOnly: isProposedOnly,
        ),
      if (shown.length < items.length)
        AppButton(
          label: messages.proposalsMoreParts(items.length - shown.length),
          kind: ButtonKind.text,
          onPressed: () => setState(() => _showsAllParts = true),
        ),
      if (widget.change.claims.isNotEmpty) ClaimsBlock(widget.change.claims),
      if (!isProposedOnly && widget.change.projects.isNotEmpty)
        ProjectParts(change: widget.change),
    ];
  }

  List<Widget> _stale(BuildContext context) {
    final messages = Messages.of(context);
    final model = context.watch<ProposalsViewModel>();
    final isWorking = model.decisionOn(widget.change.id) != null;
    return [
      const SizedBox(height: 8),
      Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          const Icon(Icons.link_off, size: 20),
          const SizedBox(width: 8),
          Expanded(
            child: Text(
              messages.proposalsStale,
              style: context.text.bodyMedium,
            ),
          ),
        ],
      ),
      Disclosure(
        label: messages.proposalsStaleShow,
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: _parts(context, isProposedOnly: true),
        ),
      ),
      ..._alert(context),
      Align(
        alignment: AlignmentDirectional.centerStart,
        child: AppButton(
          label: isWorking
              ? messages.proposalsDismissing
              : messages.proposalsDismiss,
          semanticLabel: _named(messages.proposalsDismiss, messages),
          kind: ButtonKind.outline,
          needsConnection: true,
          isOffline: context.watch<AppState>().isOffline,
          onPressed: model.isBusy ? null : () => unawaited(_reject(model)),
        ),
      ),
    ];
  }

  List<Widget> _pending(BuildContext context) {
    final messages = Messages.of(context);
    final model = context.watch<ProposalsViewModel>();
    final change = widget.change;
    final isOffline = context.watch<AppState>().isOffline;
    final decision = model.decisionOn(change.id);
    final isShowable = canShow(change);
    final failed = model.alertOn(change.id)?.problem == DecisionProblem.network;
    final reject = AppButton(
      label: decision == Decision.reject
          ? messages.proposalsRejecting
          : messages.proposalsReject,
      semanticLabel: _named(messages.proposalsReject, messages),
      kind: ButtonKind.outline,
      needsConnection: true,
      isOffline: isOffline,
      onPressed: model.isBusy ? null : () => unawaited(_reject(model)),
    );
    final accept = AppButton(
      label: decision == Decision.accept
          ? messages.proposalsAccepting
          : failed
          ? messages.commonTryAgain
          : messages.proposalsAccept,
      semanticLabel: _named(messages.proposalsAccept, messages),
      needsConnection: true,
      isOffline: isOffline,
      disabledReason: model.isBlocked ? messages.proposalsBlocked : null,
      showsReason: false,
      onPressed: model.isBusy || model.isBlocked
          ? null
          : () => unawaited(model.accept(widget.proposal, [change])),
    );
    return [
      ..._parts(context),
      const SizedBox(height: 12),
      ..._alert(context),
      if (!isShowable) ...[
        MutedText(messages.proposalsOnWebNote),
        WebLinkRow(
          title: messages.proposalsReviewOnWeb,
          onPressed: () => openResumeOnWeb(
            context,
            context.read<ResumeViewModel>().resumeId,
            panel: 'proposals',
          ),
        ),
        const SizedBox(height: 8),
        reject,
      ] else ...[
        if (model.isBlocked)
          ExcludeSemantics(child: BlockedReason(messages.proposalsBlocked)),
        Row(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Expanded(child: accept),
            const SizedBox(width: 8),
            Expanded(child: reject),
          ],
        ),
      ],
    ];
  }

  String _named(String action, Messages messages) =>
      '$action: ${changeTitle(messages, widget.change)}';

  Future<void> _reject(ProposalsViewModel model) =>
      model.reject(widget.proposal, [widget.change]);

  List<Widget> _alert(BuildContext context) {
    final alert = context.watch<ProposalsViewModel>().alertOn(widget.change.id);
    if (alert == null) return const [];
    return [
      StatusBanner(
        title: alertText(Messages.of(context), alert),
        kind: BannerKind.error,
      ),
      const SizedBox(height: 12),
    ];
  }
}
