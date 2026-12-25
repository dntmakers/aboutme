import 'dart:async';

import 'package:material_ui/material_ui.dart';
import 'package:provider/provider.dart';

import '../../l10n/generated/messages.dart';
import '../../repositories/outcome.dart';
import '../core/app_state.dart';
import '../core/colors.dart';
import '../core/device_services.dart';
import '../core/failure_text.dart';
import '../core/notices.dart';
import '../core/page.dart';
import '../resume/resume_view_model.dart';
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
        final width = constraints.maxWidth - 32;
        final pixels = width * MediaQuery.devicePixelRatioOf(context) * 2;
        WidgetsBinding.instance.addPostFrameCallback((_) {
          if (context.mounted) {
            context.read<PreviewViewModel>().width = pixels;
          }
        });
        return ColoredBox(
          color: context.colors.surfaceDim,
          child: Padding(
            padding: const EdgeInsets.all(16),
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
                  for (final (index, page) in pages.indexed)
                    Padding(
                      padding: const EdgeInsets.only(bottom: 16),
                      child: PreviewPage(
                        page: page,
                        number: index + 1,
                        total: pages.length,
                      ),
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

class PreviewPage extends StatefulWidget {
  const PreviewPage({
    required this.page,
    required this.number,
    required this.total,
    super.key,
  });

  final PdfPagePicture page;
  final int number;
  final int total;

  @override
  State<PreviewPage> createState() => _PreviewPageState();
}

class _PreviewPageState extends State<PreviewPage> {
  final TransformationController _zoom = TransformationController();
  Offset _tap = Offset.zero;
  bool _isZoomed = false;

  @override
  void initState() {
    super.initState();
    _zoom.addListener(_zoomChanged);
  }

  @override
  void dispose() {
    _zoom.dispose();
    super.dispose();
  }

  void _zoomChanged() {
    final isZoomed = _zoom.value.getMaxScaleOnAxis() > 1.01;
    if (isZoomed != _isZoomed) setState(() => _isZoomed = isZoomed);
  }

  void _toggle() {
    _zoom.value = _isZoomed
        ? Matrix4.identity()
        : (Matrix4.identity()
            ..translateByDouble(-_tap.dx, -_tap.dy, 0, 1)
            ..scaleByDouble(2, 2, 1, 1));
  }

  @override
  Widget build(BuildContext context) {
    final messages = Messages.of(context);
    return Semantics(
      image: true,
      label: messages.previewPage(widget.number, widget.total),
      hint: messages.previewPageHint,
      excludeSemantics: true,
      child: GestureDetector(
        onDoubleTapDown: (details) => _tap = details.localPosition,
        onDoubleTap: _toggle,
        child: DecoratedBox(
          decoration: BoxDecoration(
            color: context.brand.paper,
            borderRadius: BorderRadius.circular(2),
            boxShadow: context.brand.shadowPaper,
          ),
          child: ClipRRect(
            borderRadius: BorderRadius.circular(2),
            child: AspectRatio(
              aspectRatio: widget.page.aspectRatio,
              child: InteractiveViewer(
                transformationController: _zoom,
                panEnabled: _isZoomed,
                maxScale: 4,
                child: Image.memory(
                  widget.page.bytes,
                  fit: BoxFit.fill,
                  gaplessPlayback: true,
                ),
              ),
            ),
          ),
        ),
      ),
    );
  }
}
