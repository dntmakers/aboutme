import 'dart:math' as math;

import 'package:material_ui/material_ui.dart';

import 'colors.dart';

const double _markHeight = 32;
const double _markWidth = 30;
const double _logoWidth = 170;
const String _bowl = 'a4.85 4.85 0 1 0 9.7 0a4.85 4.85 0 1 0-9.7 0';
const String _wordmark =
    'M36.4 19.05${_bowl}M46.1 14.2v9.7M51.5 8.7v15.2m0-4.85$_bowl'
    'm14.9 0${_bowl}M81.5 14.2v5.6a4.1 4.1 0 0 0 8.2 0m0-5.6v9.7'
    'M95.1 10.1v11.3a2.5 2.5 0 0 0 2.5 2.5h.7m-3.2-9.7h3.2'
    'M103.5 23.9v-9.7m0 3.7a3.7 3.7 0 0 1 7.4 0v6m0-6a3.7 3.7 0 0 1 '
    '7.4 0v6M124 19.95h9.5a4.85 4.85 0 1 0-3.1 3.65'
    'M145.5 14.2l4.85 9.7l4.85-9.7M160.4 23.9v-9.7m0 3.7a3.7 3.7 0 0 1 '
    '7.4 0v6';

class AppLogo extends StatelessWidget {
  const AppLogo({this.height = 32, super.key});

  final double height;

  @override
  Widget build(BuildContext context) => Semantics(
    image: true,
    label: 'aboutme.vn',
    child: CustomPaint(
      size: Size(height * _logoWidth / _markHeight, height),
      painter: _LogoPainter(
        mark: context.brand.logoMark,
        ink: context.colors.onSurface,
        isSmall: false,
      ),
    ),
  );
}

class LogoMark extends StatelessWidget {
  const LogoMark({
    required this.size,
    this.color,
    this.isSmall = false,
    this.name,
    super.key,
  });

  final double size;
  final Color? color;
  final bool isSmall;
  final String? name;

  @override
  Widget build(BuildContext context) {
    final mark = CustomPaint(
      size: Size(size * _markWidth / _markHeight, size),
      painter: _LogoPainter(
        mark: color ?? context.brand.logoMark,
        isSmall: isSmall,
      ),
    );
    return name == null
        ? ExcludeSemantics(child: mark)
        : Semantics(image: true, label: name, child: mark);
  }
}

class _LogoPainter extends CustomPainter {
  const _LogoPainter({required this.mark, required this.isSmall, this.ink});

  final Color mark;
  final Color? ink;
  final bool isSmall;

  @override
  void paint(Canvas canvas, Size size) {
    canvas
      ..save()
      ..scale(size.height / _markHeight);
    _paintMark(canvas);
    final ink = this.ink;
    if (ink != null) {
      canvas
        ..drawPath(
          _parse(_wordmark),
          Paint()
            ..color = ink
            ..style = PaintingStyle.stroke
            ..strokeWidth = 4.2
            ..strokeCap = StrokeCap.round
            ..strokeJoin = StrokeJoin.round,
        )
        ..drawCircle(const Offset(139.6, 23.2), 2.8, Paint()..color = mark);
    }
    canvas.restore();
  }

  void _paintMark(Canvas canvas) {
    const centre = Offset(15, 16);
    final stroke = Paint()
      ..color = mark
      ..style = PaintingStyle.stroke;
    canvas
      ..save()
      ..translate(centre.dx, centre.dy)
      ..rotate(-8 * math.pi / 180)
      ..translate(-centre.dx, -centre.dy)
      ..drawCircle(centre, 13.4, stroke..strokeWidth = 2.6);
    if (!isSmall) canvas.drawCircle(centre, 9.6, stroke..strokeWidth = 1);
    stroke
      ..strokeWidth = 3.2
      ..strokeCap = StrokeCap.round;
    canvas
      ..drawCircle(const Offset(13.4, 17.2), 3.7, stroke)
      ..drawLine(const Offset(17.1, 13.2), const Offset(17.1, 21), stroke)
      ..restore();
  }

  @override
  bool shouldRepaint(_LogoPainter old) =>
      old.mark != mark || old.ink != ink || old.isSmall != isSmall;
}

Path _parse(String source) {
  final path = Path();
  final commands = RegExp('([MmlvhaL])([^MmlvhaL]*)').allMatches(source);
  for (final command in commands) {
    final n = [
      for (final number in RegExp(
        r'-?(?:\d+\.?\d*|\.\d+)',
      ).allMatches(command[2]!))
        double.parse(number[0]!),
    ];
    switch (command[1]) {
      case 'M':
        path.moveTo(n[0], n[1]);
      case 'm':
        path.relativeMoveTo(n[0], n[1]);
      case 'l':
        path.relativeLineTo(n[0], n[1]);
      case 'v':
        path.relativeLineTo(0, n[0]);
      case 'h':
        path.relativeLineTo(n[0], 0);
      case 'a':
        path.relativeArcToPoint(
          Offset(n[5], n[6]),
          radius: Radius.circular(n[0]),
          largeArc: n[3] == 1,
          clockwise: n[4] == 1,
        );
    }
  }
  return path;
}
