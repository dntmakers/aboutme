import 'package:aboutme/document/document_view.dart';
import 'package:aboutme/ui/resumes/resumes_screen.dart';
import 'package:aboutme/ui/start/start_screen.dart';
import 'package:flutter_test/flutter_test.dart';

import 'samples.dart';
import 'test_app.dart';

Future<void> runMainFlow(WidgetTester tester) async {
  final app = TestApp.create(tester)..seed();
  await app.start();
  final words = app.words;
  expect(find.byType(StartScreen), findsOneWidget);
  await app.tapText(words.startSignIn);
  expect(find.byType(ResumesScreen), findsOneWidget);
  expect(app.vault.tokens, isNotNull);

  const resume = '/resumes/$publicResumeId';
  String? fullName() => personalOf(app.saved().document)['fullName'] as String?;
  await app.go('$resume/personal');
  await app.enter(words.fieldsPersonalFullName, 'Trần An');
  await app.save();
  expect(fullName(), 'Trần An');

  app.server.isOffline = true;
  await app.enter(words.fieldsPersonalFullName, 'Trần Bình');
  await app.save();
  app.server.resumes.editElsewhere(publicResumeId, (document) {
    personalOf(document)['fullName'] = 'Trần Chi';
  });
  app.server.isOffline = false;
  await app.wait(const Duration(seconds: 40));
  await app.tapText(words.resumeReview);
  await app.tapText(words.editorConflictControlApplyField);
  await app.save();
  expect(fullName(), 'Trần Bình');

  await app.go('/resumes/$draftResumeId/publish');
  await app.enter(words.publishSlug, 'cv-tieng-anh');
  await app.tapText(words.publishLive);
  await app.tapText(words.publishPublish);
  expect(app.server.resumes.items[draftResumeId]!['live'], isTrue);

  await app.go('/settings/delete-account');
  await app.enter(words.privacyDeleteConfirmInput, 'DELETE');
  await app.tap(find.text(words.privacyDeleteAction).last);
  expect(app.server.account.isDeleted, isTrue);
  expect(app.vault.tokens, isNull);
  await app.stop();
}
