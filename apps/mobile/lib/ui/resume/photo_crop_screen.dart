import 'dart:async';
import 'dart:typed_data';
import 'dart:ui' as ui;

import 'package:material_ui/material_ui.dart';

import '../../document/photo_crop.dart';
import '../../l10n/generated/messages.dart';
import '../core/buttons.dart';
import '../core/colors.dart';
import '../core/large_text.dart';
import '../core/page.dart';

const double _nudge = 0.02;
const double _zoomStep = 0.2;

Future<({PhotoCrop? crop})?> showPhotoCrop(
  BuildContext context,
  Uint8List bytes,
  PhotoCrop? crop,
) => Navigator.of(context, rootNavigator: true).push(
  MaterialPageRoute<({PhotoCrop? crop})>(
    fullscreenDialog: true,
    builder: (_) => PhotoCropScreen(bytes: bytes, crop: crop),
  ),
);

class PhotoCropScreen extends StatefulWidget {
  const PhotoCropScreen({required this.bytes, required this.crop, super.key});

  final Uint8List bytes;
  final PhotoCrop? crop;

  @override
  State<PhotoCropScreen> createState() => _PhotoCropScreenState();
}

class _PhotoCropScreenState extends State<PhotoCropScreen> {
  Size? _image;
  PhotoCrop? _crop;
  double _startZoom = 1;

  @override
  void initState() {
    super.initState();
    unawaited(_measure());
  }

  Future<void> _measure() async {
    try {
      final buffer = await ui.ImmutableBuffer.fromUint8List(widget.bytes);
      final image = await ui.ImageDescriptor.encoded(buffer);
      final size = Size(image.width.toDouble(), image.height.toDouble());
      image.dispose();
      buffer.dispose();
      if (!mounted) return;
      setState(() {
        _image = size;
        _crop = widget.crop ?? PhotoCrop.initial(size.width, size.height);
      });
    } on Object {
      if (mounted) Navigator.of(context).pop();
    }
  }

  void _move(double dx, double dy) =>
      setState(() => _crop = _crop?.movedBy(dx, dy));

  void _zoomTo(double zoom) {
    final image = _image;
    if (image == null) return;
    setState(
      () => _crop = _crop?.withZoom(
        image.width,
        image.height,
        zoom.clamp(minCropZoom, maxCropZoom),
      ),
    );
  }

  double get _zoom {
    final image = _image;
    return image == null
        ? minCropZoom
        : _crop?.zoom(image.width, image.height) ?? minCropZoom;
  }

  @override
  Widget build(BuildContext context) {
    final messages = Messages.of(context);
    final image = _image;
    final crop = _crop;
    final isStacked = hasLargeText(context);
    final save = AppButton(
      label: messages.controlsSaveCrop,
      kind: isStacked ? ButtonKind.primary : ButtonKind.text,
      onPressed: crop == null
          ? null
          : () => Navigator.of(context).pop((crop: crop)),
    );
    return AppPage(
      title: messages.controlsCropPhoto,
      leading: CloseLeading(name: messages.commonCancel),
      actions: [if (!isStacked) save],
      body: LayoutBuilder(
        builder: (context, constraints) {
          final picture = image == null || crop == null
              ? const SizedBox.expand()
              : Center(
                  child: AspectRatio(
                    aspectRatio: image.width / image.height,
                    child: _picture(crop),
                  ),
                );
          final controls = SingleChildScrollView(
            padding: const EdgeInsets.all(16),
            child: _controls(messages, isStacked ? save : null),
          );
          final room = constraints.biggest;
          return room.width > room.height
              ? Row(
                  children: [
                    Expanded(child: picture),
                    SizedBox(width: 280, child: controls),
                  ],
                )
              : Column(
                  children: [
                    Expanded(child: picture),
                    ConstrainedBox(
                      constraints: BoxConstraints(maxHeight: room.height * 0.6),
                      child: controls,
                    ),
                  ],
                );
        },
      ),
    );
  }

  Widget _picture(PhotoCrop crop) => LayoutBuilder(
    builder: (context, constraints) {
      final size = constraints.biggest;
      return GestureDetector(
        behavior: HitTestBehavior.opaque,
        onScaleStart: (_) => _startZoom = _zoom,
        onScaleUpdate: (details) {
          if (details.pointerCount > 1) _zoomTo(_startZoom * details.scale);
          _move(
            details.focalPointDelta.dx / size.width,
            details.focalPointDelta.dy / size.height,
          );
        },
        child: Stack(
          fit: StackFit.expand,
          children: [
            Image.memory(widget.bytes, fit: BoxFit.fill),
            CustomPaint(painter: _FramePainter(crop, context.brand.overlay)),
          ],
        ),
      );
    },
  );

  Widget _controls(Messages messages, Widget? save) => Column(
    crossAxisAlignment: CrossAxisAlignment.stretch,
    children: [
      MutedText(messages.photoCropHintTouch),
      const SizedBox(height: 8),
      Wrap(
        alignment: WrapAlignment.center,
        spacing: 8,
        runSpacing: 8,
        children: [
          NamedIconButton(
            icon: Icons.arrow_upward,
            name: messages.photoNudgeUp,
            onPressed: () => _move(0, -_nudge),
          ),
          NamedIconButton(
            icon: Icons.arrow_downward,
            name: messages.photoNudgeDown,
            onPressed: () => _move(0, _nudge),
          ),
          NamedIconButton(
            icon: Icons.arrow_back,
            name: messages.photoNudgeLeft,
            onPressed: () => _move(-_nudge, 0),
          ),
          NamedIconButton(
            icon: Icons.arrow_forward,
            name: messages.photoNudgeRight,
            onPressed: () => _move(_nudge, 0),
          ),
          NamedIconButton(
            icon: Icons.zoom_out,
            name: messages.editorZoomOut,
            onPressed: _zoom <= minCropZoom
                ? null
                : () => _zoomTo(_zoom - _zoomStep),
          ),
          NamedIconButton(
            icon: Icons.zoom_in,
            name: messages.editorZoomIn,
            onPressed: _zoom >= maxCropZoom
                ? null
                : () => _zoomTo(_zoom + _zoomStep),
          ),
        ],
      ),
      const SizedBox(height: 8),
      if (save != null) ...[save, const SizedBox(height: 8)],
      AppButton(
        label: messages.controlsClearCrop,
        kind: ButtonKind.outline,
        onPressed: widget.crop == null
            ? null
            : () => Navigator.of(context).pop((crop: null)),
      ),
    ],
  );
}

class _FramePainter extends CustomPainter {
  const _FramePainter(this.crop, this.shade);

  final PhotoCrop crop;
  final Color shade;

  @override
  void paint(Canvas canvas, Size size) {
    final frame = Rect.fromLTWH(
      crop.x * size.width,
      crop.y * size.height,
      crop.width * size.width,
      crop.height * size.height,
    );
    canvas
      ..drawPath(
        Path.combine(
          PathOperation.difference,
          Path()..addRect(Offset.zero & size),
          Path()..addRect(frame),
        ),
        Paint()..color = shade,
      )
      ..drawRect(
        frame,
        Paint()
          ..color = const Color(0xFFFFFFFF)
          ..style = PaintingStyle.stroke
          ..strokeWidth = 2,
      );
  }

  @override
  bool shouldRepaint(_FramePainter old) => old.crop != crop;
}
