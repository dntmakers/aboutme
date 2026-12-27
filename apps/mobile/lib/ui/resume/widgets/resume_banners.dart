import 'dart:async';

import 'package:go_router/go_router.dart';
import 'package:material_ui/material_ui.dart';
import 'package:provider/provider.dart';

import '../../../l10n/generated/messages.dart';
import '../../core/app_state.dart';
import '../../core/notices.dart';
import '../../core/page.dart';
import '../../core/status.dart';
import '../../core/unreadable_notice.dart';
import '../conflict_screen.dart';
import '../field_labels.dart';
import '../resume_view_model.dart';

class ConflictBanner extends StatelessWidget {
  const ConflictBanner({super.key});

  @override
  Widget build(BuildContext context) {
    final messages = Messages.of(context);
    final model = context.watch<ResumeViewModel>();
    final count = model.conflicts.length;
    if (count == 0) return const SizedBox.shrink();
    return Padding(
      padding: const EdgeInsets.only(bottom: 12),
      child: StatusBanner(
        title: messages.resumeConflictBanner(count),
        kind: BannerKind.error,
        action: messages.resumeReview,
        onAction: () => unawaited(showConflicts(context, model)),
      ),
    );
  }
}

class SavingBanners extends StatelessWidget {
  const SavingBanners({super.key});

  @override
  Widget build(BuildContext context) {
    final messages = Messages.of(context);
    final model = context.watch<ResumeViewModel>();
    final refused = {
      for (final intent in model.refusedEdits)
        editTarget(messages, model.document, intent),
    };
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        const ConflictBanner(),
        for (final banner in [
          if (refused.isNotEmpty)
            StatusBanner(
              title: messages.editorCheckFields,
              body: refused.join('\n'),
              kind: BannerKind.error,
            ),
          if (model.isHeldTooLong)
            StatusBanner(
              title: messages.editorUnknownWriteTitle,
              body: messages.resumeHeldBody,
              kind: BannerKind.error,
              action: messages.editorRetryNow,
              onAction: () => unawaited(model.retry()),
            ),
          if (model.isRebasedTooOften)
            StatusBanner(
              title: messages.editorStaleWriteTitle,
              body: messages.editorStaleWriteDescription,
              kind: BannerKind.error,
              action: messages.commonTryAgain,
              onAction: () => unawaited(model.retry()),
            ),
        ])
          Padding(padding: const EdgeInsets.only(bottom: 12), child: banner),
      ],
    );
  }
}

class ResumeMark extends StatelessWidget {
  const ResumeMark({super.key});

  @override
  Widget build(BuildContext context) =>
      StateMark(markOf(context.watch<ResumeViewModel>().saveState));
}

class EditPage extends StatelessWidget {
  const EditPage({
    required this.title,
    required this.children,
    this.leading,
    this.actions = const [],
    this.bottom,
    this.backTo,
    this.onRefresh,
    this.isPane = false,
    super.key,
  });

  final String title;
  final List<Widget> children;
  final Widget? leading;
  final List<Widget> actions;
  final Widget? bottom;
  final String? backTo;
  final Future<void> Function()? onRefresh;
  final bool isPane;

  @override
  Widget build(BuildContext context) {
    final model = context.watch<ResumeViewModel>();
    return AppPage(
      title: title,
      titleDetail: const ResumeMark(),
      leading: leading,
      actions: actions,
      bottom: bottom,
      backTo: backTo,
      onRefresh: onRefresh,
      result: model.journalIsFull && !isPane
          ? StatusBanner(
              title: Messages.of(context).resumeJournalFull,
              kind: BannerKind.error,
              onClose: model.dismissJournalFull,
            )
          : null,
      children: children,
    );
  }
}

class ResumeBanners extends StatelessWidget {
  const ResumeBanners({super.key});

  @override
  Widget build(BuildContext context) {
    final messages = Messages.of(context);
    final model = context.watch<ResumeViewModel>();
    final state = context.watch<AppState>();
    final pending = model.savedMetadata.pendingChangeCount;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        const SavingBanners(),
        for (final banner in [
          if (model.wasUnreadable)
            UnreadableNotice(
              title: messages.resumeJournalUnreadable,
              text: model.unreadableText,
              onClose: model.dismissUnreadable,
            ),
          if (state.offers.changeReview && pending > 0)
            StatusBanner(
              title: messages.proposalsCountName(pending),
              action: messages.resumeReview,
              onAction: () =>
                  context.go('/resumes/${model.resumeId}/proposals'),
            ),
        ])
          Padding(padding: const EdgeInsets.only(bottom: 12), child: banner),
      ],
    );
  }
}
