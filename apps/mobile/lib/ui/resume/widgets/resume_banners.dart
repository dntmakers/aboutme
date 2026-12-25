import 'dart:async';

import 'package:go_router/go_router.dart';
import 'package:material_ui/material_ui.dart';
import 'package:provider/provider.dart';

import '../../../l10n/generated/messages.dart';
import '../../core/app_state.dart';
import '../../core/notices.dart';
import '../../core/unreadable_notice.dart';
import '../conflict_screen.dart';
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
        const ConflictBanner(),
        for (final banner in [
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
          if (model.journalIsFull)
            StatusBanner(
              title: messages.resumeJournalFull,
              kind: BannerKind.error,
            ),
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
