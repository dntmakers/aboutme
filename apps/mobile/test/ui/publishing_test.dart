import 'package:aboutme/document/document_view.dart';
import 'package:aboutme/ui/publish/publish_screen.dart';
import 'package:flutter_test/flutter_test.dart';

import '../support/fake_server.dart';
import '../support/samples.dart';
import '../support/test_app.dart';

const _public = '/resumes/$publicResumeId';
const _draft = '/resumes/$draftResumeId';

void main() {
  testWidgets('publishes a draft under a chosen address', (tester) async {
    final app = await TestApp.open(tester);
    final words = app.words;
    await app.go('$_draft/publish');
    await app.enter(words.publishSlug, 'cv-tieng-anh');
    await app.tapText(words.publishLive);
    await app.tapText(words.publishPublish);
    final resume = app.server.resumes.items[draftResumeId]!;
    expect(resume['live'], isTrue);
    expect(resume['slug'], 'cv-tieng-anh');
    expect(resume['feedbackEnabled'], isTrue);
    expect(
      app.server.of('publishResume').single.body.keys,
      isNot(contains('feedbackEnabled')),
    );
    await app.see(words.publishPublished);
    await app.stop();
  });

  testWidgets('says that an address is taken and keeps the form', (
    tester,
  ) async {
    final app = await TestApp.open(tester);
    final words = app.words;
    await app.go('$_draft/publish');
    await app.enter(words.publishSlug, 'da-co-nguoi');
    await app.tapText(words.publishLive);
    await app.tapText(words.publishPublish);
    await app.see(words.publishSlugTaken);
    expect(find.byType(PublishScreen), findsOneWidget);
    expect(app.server.resumes.items[draftResumeId]!['live'], isFalse);
    await app.stop();
  });

  testWidgets('asks before it takes a page down', (tester) async {
    final app = await TestApp.open(tester);
    final words = app.words;
    await app.go('$_public/publish');
    await app.tapText(words.publishLive);
    await app.tapText(words.publishUnpublish);
    expect(app.server.count('publishResume'), 0);
    expect(find.text(words.publishUnpublishTitle), findsOneWidget);
    await app.tap(find.text(words.publishUnpublish).last);
    expect(app.server.resumes.items[publicResumeId]!['live'], isFalse);
    await app.stop();
  });

  testWidgets('repeats an uncertain publish without changing it', (
    tester,
  ) async {
    final app = await TestApp.open(tester);
    final words = app.words;
    await app.go('$_draft/publish');
    await app.enter(words.publishSlug, 'cv-tieng-anh');
    await app.tapText(words.publishLive);
    app.server.plan('publishResume', Fault.lostResponse);
    await app.tapText(words.publishPublish);
    await app.see(words.publishUnknown);
    await app.tapText(words.publishRetry);
    final sent = app.server.of('publishResume');
    expect(sent, hasLength(2));
    expect(
      sent.map((call) => call.headers['idempotency-key']).toSet(),
      hasLength(1),
    );
    expect(app.server.applied.values, everyElement(1));
    expect(app.server.resumes.items[draftResumeId]!['live'], isTrue);
    await app.stop();
  });

  testWidgets('restores a version and undoes it', (tester) async {
    final app = await TestApp.open(tester);
    final words = app.words;
    final before = personalOf(app.saved().document)['fullName'];
    await app.go('$_public/history');
    await app.go('$_public/history/$firstCheckpointId');
    await app.tapText(words.historyRestore);
    await app.tap(find.text(words.historyRestore).last);
    expect(app.server.count('restoreResumeCheckpoint'), 1);
    expect(app.saved().metadata.title, 'Bản cũ');
    expect(personalOf(app.saved().document)['fullName'], isNot(before));

    await app.tapText(words.historyUndo);
    await app.tap(find.text(words.historyRestore).last);
    expect(app.server.count('restoreResumeCheckpoint'), 2);
    expect(app.saved().metadata.title, 'Kỹ sư phần mềm');
    expect(personalOf(app.saved().document)['fullName'], before);
    await app.stop();
  });

  testWidgets('shows the server PDF and shares it with its name', (
    tester,
  ) async {
    final app = await TestApp.open(tester);
    final words = app.words;
    await app.go(_public);
    await app.tapText(words.editorPreview);
    expect(find.text(words.editorPageCount(2)), findsOneWidget);
    await app.tap(find.byTooltip(words.listShare));
    await app.tapText(words.sharePdf);
    expect(app.device.sharedFiles.single.path, endsWith('CV Minh Châu.pdf'));
    await app.stop();
  });
}
