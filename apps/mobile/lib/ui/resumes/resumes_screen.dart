import 'dart:async';

import 'package:go_router/go_router.dart';
import 'package:material_ui/material_ui.dart';
import 'package:provider/provider.dart';

import '../../document/resume.dart';
import '../../l10n/generated/messages.dart';
import '../core/app_state.dart';
import '../core/buttons.dart';
import '../core/dashed_box.dart';
import '../core/device_services.dart';
import '../core/failure_text.dart';
import '../core/notices.dart';
import '../core/page.dart';
import '../core/sheets.dart';
import '../core/unreadable_notice.dart';
import '../resume/share_sheet.dart';
import 'resume_actions.dart';
import 'resumes_view_model.dart';
import 'widgets/resume_card.dart';

class ResumesScreen extends StatelessWidget {
  const ResumesScreen({super.key});

  @override
  Widget build(BuildContext context) => ChangeNotifierProvider(
    create: (context) => ResumesViewModel(context.read(), context.read()),
    child: const _ResumesBody(),
  );
}

class _ResumesBody extends StatelessWidget {
  const _ResumesBody();

  @override
  Widget build(BuildContext context) {
    final messages = Messages.of(context);
    final model = context.watch<ResumesViewModel>();
    final state = context.watch<AppState>();
    final resumes = model.resumes;
    final failure = model.failure;
    return AppPage(
      onRefresh: model.refresh,
      children: [
        RootHeader(
          title: messages.listTitle,
          action: AppButton(
            label: messages.listCreate,
            icon: Icons.add,
            disabledReason: model.isFull ? messages.listResumeCap : null,
            onPressed: model.isFull ? null : () => context.go('/resumes/new'),
          ),
        ),
        if (model.isFull)
          Padding(
            padding: const EdgeInsets.only(bottom: 16),
            child: MutedText(messages.listResumeCap),
          ),
        for (final id in model.unreadable)
          UnreadableNotice(
            title: messages.resumeJournalUnreadable,
            text: model.unreadableText(id),
            onClose: () => model.dismissUnreadable(id),
          ),
        if (resumes == null)
          failure == null
              ? SkeletonList(
                  count: maxResumes,
                  height: 112,
                  label: messages.listLoading,
                )
              : ErrorState(
                  message: failureText(
                    messages,
                    failure,
                    fallback: messages.listUnavailable,
                  ),
                  onAction: () => unawaited(model.refresh()),
                )
        else ...[
          if (failure != null && !state.isOffline)
            Padding(
              padding: const EdgeInsets.only(bottom: 16),
              child: StatusBanner(
                title: failureText(
                  messages,
                  failure,
                  fallback: messages.listUnavailable,
                ),
                kind: BannerKind.error,
                action: messages.commonTryAgain,
                onAction: () => unawaited(model.refresh()),
              ),
            ),
          for (final summary in resumes)
            Padding(
              padding: const EdgeInsets.only(bottom: 16),
              child: ResumeCard(
                summary: summary,
                saveState: model.saveStateOf(summary.id),
                holdsRename: model.holdsRename(summary.id),
                showsPending: state.offers.changeReview,
                onOpen: () => unawaited(_open(context, model, summary)),
                onPending: () => context.go('/resumes/${summary.id}/proposals'),
                onMore: () => unawaited(_menu(context, model, summary)),
                onRetry: () => unawaited(model.retry(summary.id)),
              ),
            ),
          for (var slot = resumes.length; slot < maxResumes; slot += 1)
            Padding(
              padding: const EdgeInsets.only(bottom: 16),
              child: slot == 0
                  ? EmptyState(
                      title: messages.listEmpty,
                      body: messages.listEmptyHelp,
                    )
                  : DashedBox(
                      minHeight: 72,
                      child: Center(
                        heightFactor: 1,
                        child: MutedText(messages.listEmptySlot),
                      ),
                    ),
            ),
        ],
        WebLinkRow(
          title: messages.listMoreOnWeb,
          note: messages.listMoreOnWebNote,
          onPressed: () => _openWeb(context),
        ),
      ],
    );
  }

  static void _openWeb(BuildContext context) => unawaited(
    context.read<DeviceServices>().openInBrowser(
      context.read<AppState>().info.web('/app/resumes'),
    ),
  );

  static Future<void> _open(
    BuildContext context,
    ResumesViewModel model,
    ResumeSummary summary,
  ) async {
    final canOpen = await model.canOpen(summary.id);
    if (!context.mounted) return;
    if (canOpen) {
      context.go('/resumes/${summary.id}');
    } else {
      showNotice(context, Messages.of(context).listNotCached);
    }
  }

  static Future<void> _menu(
    BuildContext context,
    ResumesViewModel model,
    ResumeSummary summary,
  ) {
    final messages = Messages.of(context);
    final metadata = summary.metadata;
    return showRowMenu(
      context,
      title: metadata.title,
      items: [
        MenuItem(
          label: messages.listShare,
          icon: shareIcon(context),
          onSelected: () => unawaited(showShareSheet(context, metadata)),
        ),
        MenuItem(
          label: messages.listRenameAction,
          icon: Icons.edit_outlined,
          onSelected: () => unawaited(_rename(context, model, summary)),
        ),
        MenuItem(
          label: messages.listTwinOnWeb,
          icon: Icons.open_in_new,
          onSelected: () => _openWeb(context),
        ),
        MenuItem(
          label: messages.commonDelete,
          icon: Icons.delete_outline,
          isDestructive: true,
          onSelected: () => unawaited(
            confirmDeleteResume(
              context,
              summary,
              ({isResend = false}) => model.delete(summary, isResend: isResend),
            ),
          ),
        ),
      ],
    );
  }

  static Future<void> _rename(
    BuildContext context,
    ResumesViewModel model,
    ResumeSummary summary,
  ) async {
    final messages = Messages.of(context);
    final title = await askResumeTitle(context, summary.metadata.title);
    if (title == null || title == summary.metadata.title) return;
    final failure = await model.rename(summary.id, title);
    if (failure != null && context.mounted) {
      showNotice(context, failureText(messages, failure));
    }
  }
}
