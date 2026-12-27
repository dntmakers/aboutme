import 'package:material_ui/material_ui.dart';

import 'colors.dart';

class DashedBox extends StatelessWidget {
  const DashedBox({
    required this.child,
    this.minHeight = 0,
    this.radius = 10,
    this.strokeWidth = 2,
    this.padding = const EdgeInsets.all(12),
    super.key,
  });

  final Widget child;
  final double minHeight;
  final double radius;
  final double strokeWidth;
  final EdgeInsets padding;

  @override
  Widget build(BuildContext context) => CustomPaint(
    painter: _DashPainter(context.colors.outline, radius, strokeWidth),
    child: ConstrainedBox(
      constraints: BoxConstraints(minHeight: minHeight),
      child: Padding(padding: padding, child: child),
    ),
  );
}

class _DashPainter extends CustomPainter {
  const _DashPainter(this.color, this.radius, this.strokeWidth);

  final Color color;
  final double radius;
  final double strokeWidth;

  @override
  void paint(Canvas canvas, Size size) {
    final outline = Path()
      ..addRRect(
        RRect.fromRectAndRadius(
          (Offset.zero & size).deflate(strokeWidth / 2),
          Radius.circular(radius),
        ),
      );
    final paint = Paint()
      ..color = color
      ..style = PaintingStyle.stroke
      ..strokeWidth = strokeWidth;
    for (final metric in outline.computeMetrics()) {
      for (var at = 0.0; at < metric.length; at += 10) {
        canvas.drawPath(metric.extractPath(at, at + 6), paint);
      }
    }
  }

  @override
  bool shouldRepaint(_DashPainter old) =>
      old.color != color ||
      old.radius != radius ||
      old.strokeWidth != strokeWidth;
}
