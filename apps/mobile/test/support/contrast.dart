import 'dart:math';
import 'dart:typed_data';
import 'dart:ui' as ui;

import 'package:flutter/rendering.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';

double contrast(Color one, Color other) {
  final first = one.computeLuminance();
  final second = other.computeLuminance();
  return (max(first, second) + 0.05) / (min(first, second) + 0.05);
}

Future<List<String>> lowContrast(WidgetTester tester) async {
  final view = tester.binding.renderViews.first;
  final layer = view.debugLayer! as OffsetLayer;
  final screen = Offset.zero & view.size;
  late final ByteData pixels;
  late final int width;
  await tester.runAsync(() async {
    final image = await layer.toImage(screen);
    width = image.width;
    pixels = (await image.toByteData(format: ui.ImageByteFormat.rawRgba))!;
    image.dispose();
  });
  final problems = <String>[];
  for (final element in find.byType(RichText).evaluate()) {
    final paragraph = element.renderObject! as RenderParagraph;
    final span = paragraph.text;
    if (span is! TextSpan || span.toPlainText().trim().isEmpty) continue;
    if (_isDimmed(element) || !paragraph.hasSize) continue;
    final area = MatrixUtils.transformRect(
      paragraph.getTransformTo(null),
      Offset.zero & paragraph.size,
    );
    if (area.isEmpty || !_isWithin(area, screen)) continue;
    if (!_isOnTop(tester, paragraph, area.center)) continue;
    final style = span.style;
    final isIcon = element.findAncestorWidgetOfExactType<Icon>() != null;
    final ground = _mostFrequent(
      pixels,
      width,
      isIcon ? area.inflate(6).intersect(screen) : area,
    );
    final ink = Color.alphaBlend(
      style?.color ?? const Color(0xff000000),
      ground,
    );
    final size = paragraph.textScaler.scale(style?.fontSize ?? 14);
    final isBold =
        (style?.fontWeight ?? FontWeight.w400).value >= FontWeight.w700.value;
    final isLarge = size >= 24 || (isBold && size >= 18.66);
    final needed = isIcon || isLarge ? 3.0 : 4.5;
    final found = contrast(ink, ground);
    if (found < needed) {
      final name = isIcon ? 'icon ${area.topLeft}' : span.toPlainText();
      problems.add('$name: ${found.toStringAsFixed(2)} of $needed');
    }
  }
  return problems;
}

bool _isWithin(Rect area, Rect screen) =>
    area.left >= screen.left &&
    area.top >= screen.top &&
    area.right <= screen.right &&
    area.bottom <= screen.bottom;

bool _isDimmed(Element element) {
  final opacity = element.findAncestorWidgetOfExactType<Opacity>();
  if (opacity != null && opacity.opacity < 1) return true;
  var isFaded = false;
  element.visitAncestorElements((ancestor) {
    final widget = ancestor.widget;
    if (widget is FadeTransition && widget.opacity.value < 1) isFaded = true;
    return !isFaded;
  });
  if (isFaded) return true;
  final button = element.findAncestorWidgetOfExactType<IconButton>();
  return button != null && button.onPressed == null;
}

bool _isOnTop(WidgetTester tester, RenderObject target, Offset point) =>
    tester.hitTestOnBinding(point).path.any((entry) => entry.target == target);

Color _mostFrequent(ByteData pixels, int width, Rect area) {
  final counts = <int, int>{};
  for (var y = area.top.ceil(); y < area.bottom.floor(); y += 1) {
    for (var x = area.left.ceil(); x < area.right.floor(); x += 1) {
      final value = pixels.getUint32((y * width + x) * 4);
      counts.update(value, (count) => count + 1, ifAbsent: () => 1);
    }
  }
  if (counts.isEmpty) return const Color(0xffffffff);
  final value = counts.entries
      .reduce((best, next) => next.value > best.value ? next : best)
      .key;
  return Color.fromARGB(
    value & 0xff,
    value >> 24 & 0xff,
    value >> 16 & 0xff,
    value >> 8 & 0xff,
  );
}
