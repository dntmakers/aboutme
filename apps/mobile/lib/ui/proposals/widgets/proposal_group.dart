import 'dart:async';

import 'package:material_ui/material_ui.dart';
import 'package:provider/provider.dart';

import '../../../l10n/generated/messages.dart';
import '../../../repositories/outcome.dart';
import '../../../repositories/proposals.dart';
import '../../core/app_state.dart';
import '../../core/buttons.dart';
import '../../core/colors.dart';
import '../../core/notices.dart';
import '../../core/page.dart';
import '../../core/sheets.dart';
import '../../resume/resume_view_model.dart';
import '../proposals_view_model.dart';
import 'change_card.dart';

const int _cardsShown = 20;

String expiryText(Messages messages, DateTime expiresAt) {
  final days = (expiresAt.difference(DateTime.now()).inHours / 24).ceil();
  return days <= 1 && expiresAt.difference(DateTime.now()).inHours < 24
      ? messages.proposalsExpiresToday
      : messages.proposalsExpires(days);
}

class ProposalGroup extends StatefulWidget {
  const ProposalGroup({
    required this.proposal,
    required this.focusOf,
    super.key,
  });

  final ResumeProposal proposal;
  final FocusNode Function(String changeId) focusOf;

  @override
  State<ProposalGroup> createState() => _ProposalGroupState();
}

class _ProposalGroupState extends State<ProposalGroup> {
  int _shown = _cardsShown;

  String _name(Messages messages) => widget.proposal.source.name.isEmpty
      ? messages.proposalsAssistantUnnamed
      : widget.proposal.source.name;

  @override
  Widget build(BuildContext context) {
    final messages = Messages.of(context);
    final model = context.watch<ProposalsViewModel>();
    final proposal = widget.proposal;
    final changes = proposal.changes;
    final shown = changes.length > _shown
        ? changes.sublist(0, _shown)
        : changes;
    final hidden = changes.length - shown.length;
    final isOffline = context.watch<AppState>().isOffline;
    final alert = model.alertOn(proposal.id);
    return Semantics(
      label: messages.proposalsGroupLabel(_name(messages)),
      container: true,
      explicitChildNodes: true,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          const SizedBox(height: 24),
          Row(
            children: [
              const Icon(Icons.smart_toy_outlined),
              const SizedBox(width: 8),
              Expanded(
                child: Semantics(
                  header: true,
                  child: Text(
                    _name(messages),
                    maxLines: 1,
                    overflow: TextOverflow.ellipsis,
                    style: context.text.titleMedium,
                  ),
                ),
              ),
              const SizedBox(width: 8),
              MutedText(messages.proposalsGroupCount(changes.length)),
            ],
          ),
          MutedText(
            expiryText(messages, proposal.source.expiresAt),
            style: context.text.bodySmall,
          ),
          if (!proposal.source.isConnected)
            MutedText(
              messages.proposalsDisconnected,
              style: context.text.bodySmall,
            ),
          if (proposal.open.length > 1 && model.isBlocked)
            ExcludeSemantics(child: BlockedReason(messages.proposalsBlocked)),
          Wrap(
            spacing: 8,
            runSpacing: 8,
            children: [
              if (proposal.open.length > 1)
                AppButton(
                  label: messages.proposalsAcceptAll,
                  kind: ButtonKind.outline,
                  needsConnection: true,
                  isOffline: isOffline,
                  disabledReason: model.isBlocked
                      ? messages.proposalsBlocked
                      : null,
                  showsReason: false,
                  onPressed:
                      model.isBusy ||
                          model.isBlocked ||
                          model.acceptable(proposal).isEmpty
                      ? null
                      : () => unawaited(_acceptAll(context, model)),
                ),
              if (changes.length > 1)
                AppButton(
                  label: messages.proposalsRejectAll,
                  kind: ButtonKind.text,
                  needsConnection: true,
                  isOffline: isOffline,
                  onPressed: model.isBusy
                      ? null
                      : () => unawaited(_rejectAll(context, model)),
                ),
            ],
          ),
          const SizedBox(height: 8),
          if (alert != null) ...[
            StatusBanner(
              title: alertText(messages, alert, isGroup: true),
              kind: BannerKind.error,
            ),
            const SizedBox(height: 12),
          ],
          for (final change in shown)
            ChangeCard(
              key: ValueKey(change.id),
              proposal: proposal,
              change: change,
              titleFocus: widget.focusOf(change.id),
            ),
          if (hidden > 0)
            AppButton(
              label: messages.proposalsMoreCards(
                hidden < _cardsShown ? hidden : _cardsShown,
              ),
              kind: ButtonKind.outline,
              onPressed: () => setState(() => _shown += _cardsShown),
            ),
        ],
      ),
    );
  }

  Future<void> _acceptAll(BuildContext context, ProposalsViewModel model) {
    final messages = Messages.of(context);
    final resume = context.read<ResumeViewModel>();
    final proposal = widget.proposal;
    final selected = model.acceptable(proposal);
    final stale = proposal.changes.length - proposal.open.length;
    final onWeb = proposal.open.length - selected.length;
    final unsourced = selected.where((change) => change.isUnsourced).length;
    return _ask(
      context,
      model,
      title: messages.proposalsAcceptAllTitle(selected.length, _name(messages)),
      paragraphs: [
        if (resume.isPublic)
          messages.proposalsAcceptAllPublic(resume.publicLink)
        else
          messages.proposalsAcceptAllPrivate,
        if (stale > 0) messages.proposalsAcceptAllStale(stale),
        if (unsourced > 0) messages.proposalsAcceptAllUnsourced(unsourced),
        if (onWeb > 0) messages.proposalsAcceptAllOnWeb(onWeb),
        messages.proposalsUndoNote,
      ],
      action: messages.proposalsAcceptAll,
      busyLabel: messages.proposalsAccepting,
      send: () => model.accept(proposal, selected, isGroup: true),
    );
  }

  Future<void> _rejectAll(BuildContext context, ProposalsViewModel model) {
    final messages = Messages.of(context);
    final proposal = widget.proposal;
    return _ask(
      context,
      model,
      title: messages.proposalsRejectAllTitle(
        proposal.changes.length,
        _name(messages),
      ),
      paragraphs: [messages.proposalsRejectAllBody],
      action: messages.proposalsRejectAll,
      busyLabel: messages.proposalsRejecting,
      kind: ButtonKind.destructive,
      send: () => model.reject(proposal, proposal.changes, isGroup: true),
    );
  }

  Future<void> _ask(
    BuildContext context,
    ProposalsViewModel model, {
    required String title,
    required List<String> paragraphs,
    required String action,
    required String busyLabel,
    required Future<Outcome<void>> Function() send,
    ButtonKind kind = ButtonKind.primary,
  }) async {
    final messages = Messages.of(context);
    model.hold();
    await showConfirm(
      context,
      title: title,
      paragraphs: paragraphs,
      action: action,
      busyLabel: busyLabel,
      kind: kind,
      onConfirm: () async {
        final outcome = await send();
        return switch (outcome) {
          Failed(:final failure) when failure.isUncertain => ActionFailed(
            messages.proposalsNetwork,
            nextAction: messages.commonTryAgain,
          ),
          _ => const ActionDone(),
        };
      },
    );
    model.release();
  }
}
