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

class HistoryScreen extends StatefulWidget {
  const HistoryScreen({super.key});

  @override
  State<HistoryScreen> createState() => _HistoryScreenState();
}

class _HistoryScreenState extends State<HistoryScreen> {
  late final HistoryViewModel _history = context.read<HistoryViewModel>();

  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addPostFrameCallback((_) => _history.open());
  }

  @override
  void dispose() {
    _history.close();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final messages = Messages.of(context);
    final model = context.watch<HistoryViewModel>();
    final versions = model.versions;
    return AppPage(
      title: messages.editorHistory,
      actions: [
        if (versions != null && versions.isNotEmpty)
          Padding(
            padding: const EdgeInsetsDirectional.only(end: 16),
            child: MutedText(
              messages.historyCount(versions.length),
              name: messages.historyCountName(versions.length),
            ),
          ),
      ],
      onRefresh: model.load,
      children: [
        MutedText(messages.historyLead),
        const SizedBox(height: 16),
        if (model.restored case final RestoredVersion restored) ...[
          _RestoredBanner(model: model, restored: restored),
          const SizedBox(height: 16),
        ],
        ..._content(context, model),
      ],
    );
  }

  List<Widget> _content(BuildContext context, HistoryViewModel model) {
    final messages = Messages.of(context);
    final versions = model.versions;
    final failure = model.failure;
    if (versions == null) {
      if (failure == null) {
        return [
          SkeletonList(count: 3, height: 64, label: messages.historyLoading),
        ];
      }
      return [
        ErrorState(
          message: failure.kind == FailureKind.offline
              ? messages.historyOffline
              : failureText(
                  messages,
                  failure,
                  fallback: messages.historyLoadFailed,
                ),
          action: messages.commonTryAgain,
          onAction: () => unawaited(model.load()),
        ),
      ];
    }
    if (versions.isEmpty) {
      return [
        EmptyState(
          title: messages.historyEmptyTitle,
          body: messages.historyEmptyBody,
        ),
      ];
    }
    final formats = Formats.of(context);
    final id = context.read<ResumeViewModel>().resumeId;
    return [
      Semantics(
        label: messages.historyListLabel,
        container: true,
        explicitChildNodes: true,
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            AppRow(
              title: messages.historyCurrent,
              lines: [messages.historyCurrentDetail],
              icon: Icons.description_outlined,
              onPressed: () => context.go('/resumes/$id'),
            ),
            const Divider(),
            for (final version in versions)
              AppRow(
                title: _when(formats, version.startedAt),
                lines: [_cause(messages, version)],
                icon: _icon(version.cause),
                onPressed: () =>
                    context.go('/resumes/$id/history/${version.id}'),
              ),
          ],
        ),
      ),
      const SizedBox(height: 24),
      MutedText(messages.historyRetention),
      const SizedBox(height: 16),
      const Divider(),
      const SizedBox(height: 16),
      AppButton(
        label: messages.historyClear,
        kind: ButtonKind.destructive,
        needsConnection: true,
        isOffline: context.watch<AppState>().isOffline,
        onPressed: () => unawaited(_clear(context, model, versions.length)),
      ),
    ];
  }

  static String _when(Formats formats, DateTime instant) {
    final time = formats.time(instant);
    final isRecent =
        DateTime.now().difference(instant) < const Duration(days: 7);
    return isRecent ? '$time · ${formats.relative(instant)}' : time;
  }

  static String _cause(Messages messages, Checkpoint version) =>
      switch (version.cause) {
        CheckpointCause.edit => messages.historyCauseEdit,
        CheckpointCause.assistant => switch (version.assistantName) {
          null || '' => messages.historyCauseAssistantUnnamed,
          final String name => messages.historyCauseAssistant(name),
        },
        CheckpointCause.restore => messages.historyCauseRestore,
        CheckpointCause.accept => messages.historyCauseAccept,
      };

  static IconData _icon(CheckpointCause cause) => switch (cause) {
    CheckpointCause.edit => Icons.edit_outlined,
    CheckpointCause.assistant => Icons.smart_toy_outlined,
    CheckpointCause.restore => Icons.restore,
    CheckpointCause.accept => Icons.done_all,
  };

  static Future<void> _clear(
    BuildContext context,
    HistoryViewModel model,
    int count,
  ) async {
    final messages = Messages.of(context);
    final isDone = await showConfirm(
      context,
      title: messages.historyClearTitle,
      paragraphs: [messages.historyClearBody(count)],
      action: messages.historyClearConfirm,
      busyLabel: messages.historyClearing,
      kind: ButtonKind.destructive,
      onConfirm: () async => switch (await model.clear()) {
        Done() => const ActionDone(),
        Failed(:final failure) => ActionFailed(
          failureText(messages, failure, fallback: messages.historyClearFailed),
        ),
      },
    );
    if (isDone && context.mounted) {
      showNotice(context, messages.historyCleared);
    }
  }
}

class _RestoredBanner extends StatelessWidget {
  const _RestoredBanner({required this.model, required this.restored});

  final HistoryViewModel model;
  final RestoredVersion restored;

  @override
  Widget build(BuildContext context) {
    final messages = Messages.of(context);
    final resume = context.watch<ResumeViewModel>();
    final time = Formats.of(context).time(restored.startedAt);
    final undo = restored.undo;
    return StatusBanner(
      title: resume.isPublic
          ? messages.historyRestoredPublic(time, resume.publicLink)
          : messages.historyRestoredPrivate(time),
      kind: BannerKind.success,
      action: undo == null ? null : messages.historyUndo,
      onAction: undo == null
          ? null
          : () => unawaited(_undo(context, resume, undo)),
    );
  }

  Future<void> _undo(
    BuildContext context,
    ResumeViewModel resume,
    Checkpoint version,
  ) async {
    final messages = Messages.of(context);
    final outcome = await model.read(version);
    if (!context.mounted) return;
    switch (outcome) {
      case Failed(:final failure):
        showNotice(
          context,
          failureText(
            messages,
            failure,
            fallback: failure.kind == FailureKind.notFound
                ? messages.historyVersionGone
                : messages.historyPreviewFailed,
          ),
        );
      case Done(:final value):
        if (await confirmRestore(context, resume, value)) {
          model.noteRestored(version.startedAt);
        }
    }
  }
}
