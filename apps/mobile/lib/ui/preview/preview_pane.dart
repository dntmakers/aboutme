import 'dart:async';

import 'package:material_ui/material_ui.dart';
import 'package:provider/provider.dart';

import '../../l10n/generated/messages.dart';
import '../../repositories/outcome.dart';
import '../core/app_state.dart';
import '../core/colors.dart';
import '../core/failure_text.dart';
import '../core/notices.dart';
import '../core/page.dart';
import '../resume/resume_view_model.dart';
import 'page_viewer.dart';
import 'preview_view_model.dart';

class PreviewPane extends StatelessWidget {
  const PreviewPane({super.key});

  @override
  Widget build(BuildContext context) => ChangeNotifierProvider(
    create: (context) => PreviewViewModel(
      context.read<ResumeViewModel>(),
      context.read(),
      context.read(),
      context.read<AppState>(),
    ),
    child: const _PreviewBody(),
  );
}

class _PreviewBody extends StatelessWidget {
  const _PreviewBody();

  @override
  Widget build(BuildContext context) {
    final messages = Messages.of(context);
    final model = context.watch<PreviewViewModel>();
    final isOffline = context.watch<AppState>().isOffline;
    final pages = model.pages;
    final failure = model.failure;
    return LayoutBuilder(
      builder: (context, constraints) {
        final width = constraints.maxWidth;
        final pixels = width * MediaQuery.devicePixelRatioOf(context) * 2;
        WidgetsBinding.instance.addPostFrameCallback((_) {
          if (context.mounted) {
            context.read<PreviewViewModel>().width = pixels;
          }
        });
        return ColoredBox(
          color: context.colors.surfaceDim,
          child: Padding(
            padding: const EdgeInsets.symmetric(vertical: 16),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                if (pages != null && isOffline)
                  _Note(messages.previewOfflineKept)
                else if (pages != null && !model.isLatest)
                  _Note(messages.previewNotLatest),
                if (failure != null && !(isOffline && pages != null))
                  ErrorState(
                    message: failure.kind == FailureKind.offline
                        ? messages.previewOfflineNone
                        : failureText(
                            messages,
                            failure,
                            fallback: messages.editorPreviewUnavailable,
                          ),
                    onAction: model.isWaiting
                        ? null
                        : () => unawaited(model.load()),
                  ),
                if (pages == null && failure == null)
                  _LoadingPage(width: width)
                else if (pages != null) ...[
                  for (var index = 0; index < pages.length; index += 1)
                    Padding(
                      padding: const EdgeInsets.only(bottom: 16),
                      child: PreviewPage(pages: pages, index: index),
                    ),
                  Center(
                    child: MutedText(messages.editorPageCount(pages.length)),
                  ),
                ],
              ],
            ),
          ),
        );
      },
    );
  }
}

class _Note extends StatelessWidget {
  const _Note(this.text);

  final String text;

  @override
  Widget build(BuildContext context) => Semantics(
    liveRegion: true,
    child: Padding(
      padding: const EdgeInsets.only(bottom: 12),
      child: Text(text, style: context.text.bodyMedium),
    ),
  );
}

class _LoadingPage extends StatelessWidget {
  const _LoadingPage({required this.width});

  final double width;

  @override
  Widget build(BuildContext context) => Column(
    children: [
      SkeletonList(
        count: 1,
        height: width * 1.414,
        label: Messages.of(context).previewLoading,
      ),
      MutedText(Messages.of(context).previewLoading),
    ],
  );
}
