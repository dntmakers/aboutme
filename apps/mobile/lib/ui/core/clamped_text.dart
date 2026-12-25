import 'package:material_ui/material_ui.dart';

class ClampedText extends StatelessWidget {
  const ClampedText(
    this.text, {
    required this.style,
    this.maxLines = 1,
    this.locale,
    super.key,
  });

  final String text;
  final TextStyle? style;
  final int maxLines;
  final Locale? locale;

  @override
  Widget build(BuildContext context) {
    final base = DefaultTextStyle.of(context).style.merge(style);
    final size = MediaQuery.textScalerOf(context).scale(base.fontSize ?? 14);
    final room = (size * 0.3).ceilToDouble();
    return ClipRect(
      clipper: _RoomClipper(room),
      child: Text(
        text,
        style: base,
        maxLines: maxLines,
        overflow: TextOverflow.ellipsis,
        locale: locale,
      ),
    );
  }
}

class _RoomClipper extends CustomClipper<Rect> {
  const _RoomClipper(this.room);

  final double room;

  @override
  Rect getClip(Size size) =>
      Rect.fromLTRB(0, -room, size.width, size.height + room);

  @override
  bool shouldReclip(_RoomClipper old) => old.room != room;
}
