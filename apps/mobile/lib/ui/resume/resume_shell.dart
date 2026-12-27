import 'dart:async';

import 'package:go_router/go_router.dart';
import 'package:material_ui/material_ui.dart';
import 'package:provider/provider.dart';

import '../../editing/resume_queue.dart';
import '../../l10n/generated/messages.dart';
import '../../repositories/outcome.dart';
import '../../repositories/unsent_text.dart';
import '../core/buttons.dart';
import '../core/colors.dart';
import '../core/failure_text.dart';
import '../core/notices.dart';
import '../core/page.dart';
import '../core/sheets.dart';
import '../core/status.dart';
import '../history/history_view_model.dart';
import 'resume_screen.dart';
import 'resume_view_model.dart';

class ResumeShell extends StatelessWidget {
  const ResumeShell({required this.resumeId, required this.child, super.key});

  final String resumeId;
  final Widget child;

  @override
  Widget build(BuildContext context) => ChangeNotifierProvider(
    key: ValueKey(resumeId),
    create: (context) => ResumeViewModel(context.read(), resumeId),
    child: ChangeNotifierProvider(
      create: (context) =>
          HistoryViewModel(context.read<ResumeViewModel>(), context.read()),
      child: _ResumeFrame(child: child),
    ),
  );
}

class _ResumeFrame extends StatefulWidget {
  const _ResumeFrame({required this.child});

  final Widget child;

  @override
  State<_ResumeFrame> createState() => _ResumeFrameState();
}

class _ResumeFrameState extends State<_ResumeFrame> {
  int _conflicts = 0;
  bool _wasFailing = false;

  void _say(String message) {
    WidgetsBinding.instance.addPostFrameCallback((_) {
      if (mounted) announce(context, message);
    });
  }

  void _followSaving(Messages messages, SaveState state) {
    final isFailing =
        state == SaveState.retrying ||
        state == SaveState.error ||
        state == SaveState.storageFailed;
    if (isFailing && !_wasFailing || !isFailing && _wasFailing) {
      if (isFailing || state == SaveState.saved) {
        _wasFailing = isFailing;
        _say(messages.commonSaveState(markLabel(messages, markOf(state))));
      }
    }
  }

  @override
  Widget build(BuildContext context) {
    final model = context.watch<ResumeViewModel>();
    final messages = Messages.of(context);
    final count = model.conflicts.length;
    if (count > _conflicts) _say(messages.resumeConflictBanner(count));
    _conflicts = count;
    if (model.isReady) _followSaving(messages, model.saveState);
    if (model.isGone) {
      return model.hasUnsent ? const _GoneResume() : const _MissingResume();
    }
    if (!model.isReady) {
      if (model.failure?.kind == FailureKind.notFound) {
        return const _MissingResume();
      }
      return _OpeningResume(failure: model.failure);
    }
    final isWide = MediaQuery.sizeOf(context).width >= wideLayout;
    if (!isWide) return widget.child;
    return Row(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        const SizedBox(width: 360, child: ResumeScreen(isPane: true)),
        VerticalDivider(width: 1, color: context.colors.outlineVariant),
        Expanded(child: widget.child),
      ],
    );
  }
}

class _OpeningResume extends StatelessWidget {
  const _OpeningResume({required this.failure});

  final Failure? failure;

  @override
  Widget build(BuildContext context) {
    final messages = Messages.of(context);
    final model = context.read<ResumeViewModel>();
    final failure = this.failure;
    return AppPage(
      title: messages.listTitle,
      leading: const BackToResumes(),
      children: [
        if (failure == null || model.isOpening)
          SkeletonList(
            count: 6,
            height: 56,
            label: messages.editorLoadingEditor,
          )
        else
          ErrorState(
            title: messages.editorEditorUnavailable,
            message: failureText(
              messages,
              failure,
              fallback: messages.editorEditorUnavailableDescription,
            ),
            onAction: () => unawaited(model.open()),
          ),
      ],
    );
  }
}

class _MissingResume extends StatelessWidget {
  const _MissingResume();

  @override
  Widget build(BuildContext context) {
    final messages = Messages.of(context);
    return AppPage(
      title: messages.listTitle,
      leading: const BackToResumes(),
      children: [
        NotFoundPanel(
          title: messages.editorResumeUnavailable,
          body: messages.editorResumeUnavailableDescription,
          action: messages.editorBackToResumes,
          onAction: () => context.go('/resumes'),
        ),
      ],
    );
  }
}

class _GoneResume extends StatelessWidget {
  const _GoneResume();

  @override
  Widget build(BuildContext context) {
    final messages = Messages.of(context);
    final model = context.read<ResumeViewModel>();
    return AppPage(
      title: messages.listTitle,
      leading: const BackToResumes(),
      children: [
        StatusBanner(
          title: messages.resumeGoneTitle,
          body: messages.resumeGoneBody,
          kind: BannerKind.error,
        ),
        const SizedBox(height: 16),
        ButtonGroup(
          children: [
            AppButton(
              label: messages.resumeGoneCopy,
              onPressed: () => unawaited(
                copyText(
                  context,
                  unsentText(model.metadata.title, model.queue!.unsent),
                ),
              ),
            ),
            AppButton(
              label: messages.resumeGoneDiscard,
              kind: ButtonKind.destructive,
              onPressed: () async {
                final router = GoRouter.of(context);
                await model.discardAndForget();
                router.go('/resumes');
              },
            ),
          ],
        ),
      ],
    );
  }
}

class BackToResumes extends StatelessWidget {
  const BackToResumes({super.key});

  @override
  Widget build(BuildContext context) =>
      BackButton(onPressed: () => context.go('/resumes'));
}
