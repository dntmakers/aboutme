import 'dart:async';

import 'package:go_router/go_router.dart';
import 'package:material_ui/material_ui.dart';
import 'package:provider/provider.dart';

import '../../l10n/generated/messages.dart';
import '../../repositories/history_repository.dart';
import '../../repositories/outcome.dart';
import '../core/app_state.dart';
import '../core/buttons.dart';
import '../core/failure_text.dart';
import '../core/formats.dart';
import '../core/notices.dart';
import '../core/page.dart';
import '../core/sheets.dart';
import '../resume/resume_view_model.dart';
import 'history_view_model.dart';
import 'restore_dialog.dart';
import 'version_view_model.dart';
import 'widgets/document_outline.dart';

class VersionScreen extends StatelessWidget {
  const VersionScreen({required this.checkpointId, super.key});

  final String checkpointId;

  @override
  Widget build(BuildContext context) => ChangeNotifierProvider(
    create: (context) => VersionViewModel(
      context.read<HistoryRepository>(),
      context.read<ResumeViewModel>().resumeId,
      checkpointId,
    ),
    child: const _Version(),
  );
}

class _Version extends StatelessWidget {
  const _Version();

  @override
  Widget build(BuildContext context) {
    final messages = Messages.of(context);
    final model = context.watch<VersionViewModel>();
    final resume = context.watch<ResumeViewModel>();
    final content = model.content;
    final failure = model.failure;
    final listPath = '/resumes/${resume.resumeId}/history';
    if (content == null) {
      return AppPage(
        title: messages.editorHistory,
        children: [
          if (failure == null)
            SkeletonList(
              count: 4,
              height: 64,
              label: messages.historyPreviewLoading,
            )
          else if (model.isGone)
            ErrorState(
              message: messages.historyVersionGone,
              action: messages.commonBack,
              onAction: () => context.go(listPath),
            )
          else
            ErrorState(
              message: failure.kind == FailureKind.offline
                  ? messages.historyOffline
                  : failureText(
                      messages,
                      failure,
                      fallback: messages.historyPreviewFailed,
                    ),
              action: messages.commonTryAgain,
              onAction: () => unawaited(model.load()),
            ),
        ],
      );
    }
    final time = Formats.of(context).time(content.summary.startedAt);
    final isBlocked = resume.isBlocked;
    return AppPage(
      title: messages.historyVersionTitle(time),
      actions: [
        NamedIconButton(
          icon: moreIcon(context),
          name: messages.commonMore,
          onPressed: () => unawaited(
            showRowMenu(
              context,
              title: messages.historyVersionTitle(time),
              items: [
                MenuItem(
                  label: messages.historyDeleteVersionLabel,
                  icon: Icons.delete_outline,
                  isDestructive: true,
                  onSelected: () =>
                      unawaited(_delete(context, model, time, listPath)),
                ),
              ],
            ),
          ),
        ),
      ],
      bottom: AppButton(
        label: messages.historyRestore,
        icon: Icons.restore,
        needsConnection: true,
        isOffline: context.watch<AppState>().isOffline,
        disabledReason: isBlocked ? messages.versionRestoreBlocked : null,
        onPressed: isBlocked
            ? null
            : () => unawaited(_restore(context, resume, content, listPath)),
      ),
      children: [
        StatusBanner(title: messages.versionOutlineNote),
        const SizedBox(height: 16),
        DocumentOutline(
          title: content.summary.title,
          lng: content.lng,
          document: content.document,
        ),
      ],
    );
  }

  static Future<void> _restore(
    BuildContext context,
    ResumeViewModel resume,
    CheckpointContent content,
    String listPath,
  ) async {
    final history = context.read<HistoryViewModel>();
    final router = GoRouter.of(context);
    if (!await confirmRestore(context, resume, content)) return;
    history.noteRestored(content.summary.startedAt);
    router.go(listPath);
  }

  static Future<void> _delete(
    BuildContext context,
    VersionViewModel model,
    String time,
    String listPath,
  ) async {
    final messages = Messages.of(context);
    final history = context.read<HistoryViewModel>();
    final router = GoRouter.of(context);
    final isDone = await showConfirm(
      context,
      title: messages.historyDeleteTitle(time),
      paragraphs: [messages.historyDeleteBody],
      action: messages.historyDeleteConfirm,
      busyLabel: messages.historyDeleting,
      kind: ButtonKind.destructive,
      onConfirm: () async => switch (await model.delete()) {
        Done() || Failed(failure: Failure(kind: FailureKind.notFound)) =>
          const ActionDone(),
        Failed(:final failure) => ActionFailed(
          failureText(
            messages,
            failure,
            fallback: messages.historyDeleteFailed,
          ),
        ),
      },
    );
    if (!isDone) return;
    if (context.mounted) showNotice(context, messages.historyDeleted(time));
    unawaited(history.load());
    router.go(listPath);
  }
}
