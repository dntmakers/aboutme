import 'dart:async';
import 'dart:io';

import 'package:aboutme/ui/core/buttons.dart';
import 'package:flutter_test/flutter_test.dart';

import '../support/samples.dart';
import '../support/test_app.dart';

const _public = '/resumes/$publicResumeId';

AppRow _row(WidgetTester tester, String title) => tester.widget(
  find.byWidgetPredicate((item) => item is AppRow && item.title == title),
);

void main() {
  testWidgets('the pressed row says that the PDF is prepared', (tester) async {
    final app = await TestApp.open(tester);
    final words = app.words;
    await app.go(_public);
    await app.tap(find.byTooltip(words.listShare));
    final loading = app.server.hold('downloadResumePDF');
    await app.tapText(words.sharePdfSave);
    expect(find.text(words.sharePdfSave), findsNothing);
    expect(find.text(words.sharePreparingPdf), findsOneWidget);
    expect(_row(tester, words.sharePdf).onPressed, isNull);
    final saving = app.device.saving = Completer<void>();
    loading.complete();
    await app.settle();
    expect(find.text(words.sharePreparingPdf), findsOneWidget);
    expect(_row(tester, words.sharePdf).onPressed, isNull);
    saving.complete();
    await app.settle();
    expect(find.text(words.sharePdfSaveDone), findsOneWidget);
    await app.stop();
  });

  testWidgets('a deleted resume leaves no PDF', (tester) async {
    final app = await TestApp.open(tester);
    final words = app.words;
    await app.go(_public);
    await app.tapText(words.editorPreview);
    final folder = Directory(
      '${app.root.path}/temporary/aboutme/$publicResumeId',
    );
    await app.until(folder.existsSync);
    expect(folder.existsSync(), isTrue);
    await app.go('/resumes');
    final summary = app.dependencies.resumes.summaries!.firstWhere(
      (item) => item.id == publicResumeId,
    );
    unawaited(app.dependencies.resumes.delete(summary));
    await app.settle(24);
    expect(folder.existsSync(), isFalse);
    await app.stop();
  });
}
