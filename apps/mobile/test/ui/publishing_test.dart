import 'package:aboutme/document/document_view.dart';
import 'package:aboutme/ui/publish/publish_screen.dart';
import 'package:flutter/widgets.dart';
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
    await app.tapText(words.publishPublish);
    await app.see(words.publishSlugTaken);
    expect(find.byType(PublishScreen), findsOneWidget);
    expect(app.server.resumes.items[draftResumeId]!['live'], isFalse);
    await app.stop();
  });

  testWidgets('a draft opens ready to publish and says what becomes public', (
    tester,
  ) async {
    final app = await TestApp.open(tester);
    final words = app.words;
    await app.go('$_draft/publish');
    expect(find.text(words.publishNeedsAddress).hitTestable(), findsOneWidget);
    await app.enter(words.publishSlug, 'cv-tieng-anh');
    expect(find.text(words.publishNeedsAddress), findsNothing);
    await app.reach(find.textContaining('aboutme.vn/cv-tieng-anh'));
    final summary = find.textContaining(
      words.publishSummaryLive('aboutme.vn/cv-tieng-anh'),
    );
    expect(summary, findsOneWidget, reason: app.shown);
    expect(find.textContaining(words.publishShowsName), findsOneWidget);
    expect(
      find.textContaining(words.publishSummaryOff('aboutme.vn/cv-tieng-anh')),
      findsNothing,
    );
    await app.stop();
  });

  testWidgets('a draft kept private is not told that its link stops', (
    tester,
  ) async {
    final app = await TestApp.open(tester);
    final words = app.words;
    await app.go('$_draft/publish');
    await app.enter(words.publishSlug, 'cv-tieng-anh');
    await app.tapText(words.publishLive);
    await app.reach(find.text(words.publishSummaryPrivate));
    expect(find.text(words.publishSummaryPrivate), findsWidgets);
    expect(find.text(words.publishPublish), findsNothing);
    await app.stop();
  });

  testWidgets('an address is judged when the person leaves it', (tester) async {
    final app = await TestApp.open(tester);
    final words = app.words;
    await app.go('$_draft/publish');
    final field = app.fieldOf(words.publishSlug);
    await app.reach(field);
    await tester.enterText(field, 'c');
    await tester.pump();
    expect(find.text(words.publishIssueInvalidFormat), findsNothing);
    FocusManager.instance.primaryFocus?.unfocus();
    await tester.pump();
    expect(find.text(words.publishIssueInvalidFormat), findsOneWidget);
    expect(find.text(words.commonFixFields).hitTestable(), findsOneWidget);
    await app.stop();
  });

  testWidgets('a confirmed person does not press Publish twice', (
    tester,
  ) async {
    final app = await TestApp.open(tester);
    final words = app.words;
    await app.go('$_draft/publish');
    await app.enter(words.publishSlug, 'cv-tieng-anh');
    app.server.plan('publishResume', Reply.error(403, 'reauth_required'));
    await app.tapText(words.publishPublish);
    await app.tapText(words.reauthContinue);
    expect(app.server.count('publishResume'), 2);
    expect(app.server.resumes.items[draftResumeId]!['live'], isTrue);
    await app.stop();
  });

  testWidgets('a second refusal to confirm is told, not repeated', (
    tester,
  ) async {
    final app = await TestApp.open(tester);
    final words = app.words;
    await app.go('$_draft/publish');
    await app.enter(words.publishSlug, 'cv-tieng-anh');
    app.server.plan(
      'publishResume',
      Reply.error(403, 'reauth_required'),
      times: 2,
    );
    await app.tapText(words.publishPublish);
    await app.tapText(words.reauthContinue);
    expect(app.server.count('publishResume'), 2);
    expect(find.text(words.reauthFailed).hitTestable(), findsOneWidget);
    await app.stop();
  });

  testWidgets('the result of publishing appears where the person looks', (
    tester,
  ) async {
    final app = await TestApp.open(tester);
    final words = app.words;
    tester.view.physicalSize = const Size(360, 560);
    await app.go('$_draft/publish');
    await app.enter(words.publishSlug, 'cv-tieng-anh');
    await tester.drag(find.byType(ListView).last, const Offset(0, -3000));
    await app.settle();
    app.server.plan('publishResume', Fault.serverError);
    await tester.tap(find.text(words.publishPublish));
    await app.settle();
    expect(find.text(words.publishUnknown).hitTestable(), findsOneWidget);
    await tester.tap(find.text(words.publishRetry));
    await app.settle(24);
    expect(find.text(words.publishPublished).hitTestable(), findsOneWidget);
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

  testWidgets('saves the PDF to the phone', (tester) async {
    final app = await TestApp.open(tester);
    final words = app.words;
    await app.go(_public);
    await app.tap(find.byTooltip(words.listShare));
    app.device.savesFiles = false;
    await app.tapText(words.sharePdfSave);
    expect(find.text(words.sharePdfSaveDone), findsNothing);
    app.device.savesFiles = true;
    await app.tapText(words.sharePdfSave);
    expect(app.device.savedFiles.single.path, endsWith('CV Minh Châu.pdf'));
    expect(app.device.sharedFiles, isEmpty);
    expect(find.text(words.sharePdfSaveDone), findsOneWidget);
    await app.stop();
  });

  testWidgets('a version that cannot be restored yet says why', (tester) async {
    final app = await TestApp.open(tester);
    final words = app.words;
    await app.go('$_public/personal');
    app.server.isOffline = true;
    await app.enter(words.fieldsPersonalFullName, 'Trần An');
    await app.wait(const Duration(seconds: 2));
    app.server
      ..isOffline = false
      ..plan('updateResumePersonalDetails', Fault.serverError, times: 50);
    await app.go('$_public/history/$firstCheckpointId');
    expect(
      find.text(words.versionRestoreBlocked).hitTestable(),
      findsOneWidget,
    );
    await app.stop();
  });
}
