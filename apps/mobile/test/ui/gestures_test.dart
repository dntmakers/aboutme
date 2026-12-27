import 'dart:typed_data';
import 'dart:ui' as ui;

import 'package:aboutme/document/document_view.dart';
import 'package:aboutme/document/photo_crop.dart';
import 'package:aboutme/ui/core/page.dart';
import 'package:aboutme/ui/preview/page_viewer.dart';
import 'package:aboutme/ui/resume/photo_crop_screen.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';

import '../support/samples.dart';
import '../support/test_app.dart';

const _resume = '/resumes/$publicResumeId';

Future<Uint8List> _picture(int width, int height) async {
  final recorder = ui.PictureRecorder();
  ui.Canvas(recorder).drawRect(
    ui.Rect.fromLTWH(0, 0, width.toDouble(), height.toDouble()),
    ui.Paint(),
  );
  final image = await recorder.endRecording().toImage(width, height);
  final data = await image.toByteData(format: ui.ImageByteFormat.png);
  return data!.buffer.asUint8List();
}

void main() {
  testWidgets('a preview page is as wide as the design says', (tester) async {
    final app = await TestApp.open(tester);
    await app.go(_resume);
    await app.tapText(app.words.editorPreview);
    await app.reach(find.byType(PreviewPage));
    expect(tester.getSize(find.byType(PreviewPage).first).width, 390 - 32);
    await app.stop();
  });

  testWidgets('a zoomed page is read by dragging it', (tester) async {
    final app = await TestApp.open(tester);
    final words = app.words;
    await app.go(_resume);
    await app.tapText(words.editorPreview);
    await app.tap(find.byType(PreviewPage));
    expect(find.byType(PageViewer), findsOneWidget);
    Matrix4 view() => tester
        .widget<InteractiveViewer>(find.byType(InteractiveViewer))
        .transformationController!
        .value;
    await app.tap(find.byTooltip(words.editorZoomIn));
    await app.tap(find.byTooltip(words.editorZoomIn));
    final before = view().getTranslation().y;
    await tester.drag(find.byType(InteractiveViewer), const Offset(0, -90));
    await tester.pump();
    expect(view().getTranslation().y, lessThan(before - 40));
    expect(find.byType(Scrollable), findsNothing);
    await app.tap(find.byTooltip(words.previewNext));
    expect(find.text(words.previewPage(2, 2)), findsOneWidget);
    expect(view().getMaxScaleOnAxis(), 1);
    await app.tap(find.byTooltip(words.commonClose));
    expect(find.byType(PageViewer), findsNothing);
    await app.stop();
  });

  testWidgets('the crop frame follows an upward drag', (tester) async {
    final app = await TestApp.open(tester);
    final bytes = await tester.runAsync(() => _picture(300, 600));
    showPhotoCrop(
      tester.element(find.byType(Scaffold).last),
      bytes!,
      null,
    ).ignore();
    await tester.runAsync(
      () => Future<void>.delayed(const Duration(milliseconds: 200)),
    );
    await app.settle();
    final frame = find.descendant(
      of: find.byType(PhotoCropScreen),
      matching: find.byWidgetPredicate(
        (widget) =>
            widget is CustomPaint &&
            '${widget.painter.runtimeType}' == '_FramePainter',
      ),
    );
    PhotoCrop crop() =>
        (tester.widget<CustomPaint>(frame).painter as dynamic).crop
            as PhotoCrop;
    final before = crop().y;
    final place = tester.getTopLeft(frame);
    await tester.drag(frame, const Offset(0, -80));
    await tester.pump();
    expect(crop().y, lessThan(before - 0.05));
    expect(tester.getTopLeft(frame), place);
    await app.stop();
  });

  testWidgets('entries move with a visible control', (tester) async {
    final app = await TestApp.open(tester);
    final words = app.words;
    List<Object?> ids() => [
      for (final entry in entriesOf(sectionOf(app.saved().document, 'work')!))
        entry['id'],
    ];
    final before = ids();
    await app.go('$_resume/sections/work');
    await app.tap(
      find.byWidgetPredicate(
        (widget) =>
            widget is IconButton &&
            (widget.tooltip ?? '').startsWith('Tùy chọn cho'),
      ),
    );
    await app.tapText(words.controlsMoveDown);
    await app.save();
    expect(ids(), before.reversed);
    await app.stop();
  });

  testWidgets('text stops growing at twice its size', (tester) async {
    tester.platformDispatcher.textScaleFactorTestValue = 3.1;
    addTearDown(tester.platformDispatcher.clearAllTestValues);
    final app = await TestApp.open(tester);
    final context = tester.element(find.byType(AppPage).last);
    expect(MediaQuery.textScalerOf(context).scale(10), 20);
    await app.stop();
  });

  testWidgets('the action bar gives way to the keyboard on a short screen', (
    tester,
  ) async {
    final app = await TestApp.open(tester);
    final words = app.words;
    await app.go('/tracks/new');
    tester.view
      ..physicalSize = const Size(780, 360)
      ..viewInsets = const FakeViewPadding(bottom: 200);
    await app.settle();
    expect(find.text(words.commonSave).hitTestable(), findsNothing);
    tester.view.viewInsets = FakeViewPadding.zero;
    await app.settle();
    expect(find.text(words.commonSave).hitTestable(), findsOneWidget);
    await app.stop();
  });
}
