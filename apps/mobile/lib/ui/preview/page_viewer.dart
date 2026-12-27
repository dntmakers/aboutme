import 'dart:async';
import 'dart:math' as math;

import 'package:material_ui/material_ui.dart';

import '../../l10n/generated/messages.dart';
import '../core/buttons.dart';
import '../core/colors.dart';
import '../core/device_services.dart';
import '../core/page.dart';

const double _maxZoom = 4;
const double _zoomStep = 1.5;

Future<void> showPreviewPages(
  BuildContext context,
  List<PdfPagePicture> pages,
  int index,
) => Navigator.of(context, rootNavigator: true).push(
  MaterialPageRoute<void>(
    fullscreenDialog: true,
    builder: (_) => PageViewer(pages: pages, index: index),
  ),
);

class PageViewer extends StatefulWidget {
  const PageViewer({required this.pages, required this.index, super.key});

  final List<PdfPagePicture> pages;
  final int index;

  @override
  State<PageViewer> createState() => _PageViewerState();
}

class _PageViewerState extends State<PageViewer> {
  final TransformationController _view = TransformationController();
  late int _index = widget.index;
  Size _room = Size.zero;
  Size _sheet = Size.zero;
  Offset _tap = Offset.zero;

  double get _zoom => _view.value.getMaxScaleOnAxis();

  @override
  void initState() {
    super.initState();
    _view.addListener(_redraw);
  }

  @override
  void dispose() {
    _view.dispose();
    super.dispose();
  }

  void _redraw() => setState(() {});

  void _open(int index) {
    _index = index;
    _view.value = Matrix4.identity();
    _redraw();
  }

  void _zoomTo(double wanted, Offset focus) {
    final zoom = wanted.clamp(1.0, _maxZoom);
    final last = _view.value.getTranslation();
    final change = zoom / _zoom;
    double placed(double from, double focus, double room, double sheet) =>
        (focus - (focus - from) * change).clamp(
          math.min(0, room - sheet * zoom),
          0,
        );
    _view.value = Matrix4.identity()
      ..translateByDouble(
        placed(last.x, focus.dx, _room.width, _sheet.width),
        placed(last.y, focus.dy, _room.height, _sheet.height),
        0,
        1,
      )
      ..scaleByDouble(zoom, zoom, 1, 1);
  }

  @override
  Widget build(BuildContext context) {
    final messages = Messages.of(context);
    final page = widget.pages[_index];
    final total = widget.pages.length;
    final centre = _room.center(Offset.zero);
    return AppPage(
      title: messages.previewPage(_index + 1, total),
      leading: const CloseLeading(),
      bottom: Wrap(
        alignment: WrapAlignment.center,
        spacing: 8,
        children: [
          if (total > 1)
            NamedIconButton(
              icon: Icons.navigate_before,
              name: messages.previewPrevious,
              onPressed: _index == 0 ? null : () => _open(_index - 1),
            ),
          NamedIconButton(
            icon: Icons.zoom_out,
            name: messages.editorZoomOut,
            onPressed: _zoom <= 1.01
                ? null
                : () => _zoomTo(_zoom / _zoomStep, centre),
          ),
          NamedIconButton(
            icon: Icons.zoom_in,
            name: messages.editorZoomIn,
            onPressed: _zoom >= _maxZoom - 0.01
                ? null
                : () => _zoomTo(_zoom * _zoomStep, centre),
          ),
          if (total > 1)
            NamedIconButton(
              icon: Icons.navigate_next,
              name: messages.previewNext,
              onPressed: _index == total - 1 ? null : () => _open(_index + 1),
            ),
        ],
      ),
      body: LayoutBuilder(
        builder: (context, constraints) {
          _room = constraints.biggest;
          final height = _room.width / page.aspectRatio;
          _sheet = Size(_room.width, math.max(_room.height, height));
          return ColoredBox(
            color: context.colors.surfaceDim,
            child: GestureDetector(
              onDoubleTapDown: (details) => _tap = details.localPosition,
              onDoubleTap: () => _zoomTo(_zoom > 1.01 ? 1 : 2, _tap),
              child: InteractiveViewer(
                transformationController: _view,
                constrained: false,
                minScale: 1,
                maxScale: _maxZoom,
                child: SizedBox.fromSize(
                  size: _sheet,
                  child: Center(
                    child: Semantics(
                      image: true,
                      label: messages.previewPage(_index + 1, total),
                      child: Container(
                        width: _room.width,
                        height: height,
                        color: context.brand.paper,
                        child: Image.memory(
                          page.bytes,
                          fit: BoxFit.fill,
                          gaplessPlayback: true,
                          excludeFromSemantics: true,
                        ),
                      ),
                    ),
                  ),
                ),
              ),
            ),
          );
        },
      ),
    );
  }
}

class PreviewPage extends StatelessWidget {
  const PreviewPage({required this.pages, required this.index, super.key});

  final List<PdfPagePicture> pages;
  final int index;

  @override
  Widget build(BuildContext context) {
    final messages = Messages.of(context);
    final page = pages[index];
    void open() => unawaited(showPreviewPages(context, pages, index));
    return Semantics(
      image: true,
      button: true,
      label: messages.previewPage(index + 1, pages.length),
      hint: messages.previewPageHint,
      onTapHint: messages.previewOpen(index + 1),
      onTap: open,
      excludeSemantics: true,
      child: GestureDetector(
        onTap: open,
        child: DecoratedBox(
          decoration: BoxDecoration(
            color: context.brand.paper,
            borderRadius: BorderRadius.circular(2),
            boxShadow: context.brand.shadowPaper,
          ),
          child: ClipRRect(
            borderRadius: BorderRadius.circular(2),
            child: AspectRatio(
              aspectRatio: page.aspectRatio,
              child: Image.memory(
                page.bytes,
                fit: BoxFit.fill,
                gaplessPlayback: true,
              ),
            ),
          ),
        ),
      ),
    );
  }
}
