import 'dart:io';

import 'package:aboutme/document/json.dart';
import 'package:aboutme/ui/projects/project_screen.dart';
import 'package:aboutme/ui/resume/personal_screen.dart';
import 'package:aboutme/ui/resume/resume_shell.dart';
import 'package:aboutme/ui/resumes/resumes_screen.dart';
import 'package:aboutme/ui/start/session_cover.dart';
import 'package:aboutme/ui/start/start_screen.dart';
import 'package:flutter_test/flutter_test.dart';

import '../support/samples.dart';
import '../support/test_accounts.dart';
import '../support/test_app.dart';

const _project = '/projects/$firstProjectId';

Finder _anywhere(Type type) => find.byType(type, skipOffstage: false);

void _becomeOther(TestApp app) {
  app.server.account.userId = otherAccountId;
  app.server.resumes.items
    ..clear()
    ..[otherResumeId] = resumeJson(id: otherResumeId, title: 'CV khác');
  app.server.library
    ..projects.clear()
    ..tracks.clear();
}

Future<void> _editProjectOffline(TestApp app) async {
  await app.go(_project);
  app.server.isOffline = true;
  await app.enter(app.words.projectsFieldsName, 'Tên mới');
  await app.wait(const Duration(seconds: 3));
}

void main() {
  testWidgets('another account sees no screen of the last one', (tester) async {
    tester.platformDispatcher.defaultRouteNameTestValue = '/settings/about';
    addTearDown(tester.platformDispatcher.clearDefaultRouteNameTestValue);
    final app = await TestApp.open(tester);
    await app.go(_project);
    await app.go('/resumes/$publicResumeId/personal');
    app.server.account.endSession();
    await app.enter(app.words.fieldsPersonalFullName, 'Bí mật');
    await app.until(() => find.byType(SessionCover).evaluate().isNotEmpty);
    _becomeOther(app);
    await app.tapText(app.words.startSignIn);
    await app.tapText(app.words.sessionOtherDiscard);
    await app.until(() => find.byType(SessionCover).evaluate().isEmpty);
    expect(find.byType(ResumesScreen), findsOneWidget, reason: app.shown);
    for (final screen in [PersonalScreen, ResumeShell, ProjectScreen]) {
      expect(_anywhere(screen), findsNothing);
    }
    await app.see('CV khác');
    await app.go('/resumes/$otherResumeId/personal');
    await app.enter(app.words.fieldsPersonalFullName, 'Trần An');
    await app.save();
    expect(personalOfSaved(app, otherResumeId)['fullName'], 'Trần An');
    await app.stop();
  });

  testWidgets('another account is asked about unsent project edits', (
    tester,
  ) async {
    final app = await TestApp.open(tester);
    await _editProjectOffline(app);
    app.server
      ..account.endSession()
      ..isOffline = false;
    await app.wait(const Duration(minutes: 1));
    await app.until(() => find.byType(SessionCover).evaluate().isNotEmpty);
    _becomeOther(app);
    await app.tapText(app.words.startSignIn);
    expect(find.text(app.words.sessionOtherProjects(1)), findsOneWidget);
    expect(find.text(app.words.sessionOtherBody(0)), findsNothing);
    expect(app.vault.tokens, isNull);
    await app.tapText(app.words.sessionOtherBack);
    await app.stop();
  });

  testWidgets('every way to leave names the unsent work', (tester) async {
    final app = await TestApp.open(tester);
    final words = app.words;
    await _editProjectOffline(app);
    await app.go('/settings');
    await app.tapText(words.shellLogout);
    await app.see(words.signOutUnsentProjects(1));
    await app.tapText(words.signOutStay);
    await app.stop();
  });

  testWidgets('ending this device names the unsent work', (tester) async {
    final app = await TestApp.open(tester);
    final words = app.words;
    await _editProjectOffline(app);
    app.server
      ..hold('replaceProject')
      ..isOffline = false;
    await app.go('/settings/devices');
    await app.tapText(words.devicesLogOutEverywhere);
    await app.see(words.signOutUnsentProjects(1));
    await app.tapText(words.commonCancel);
    await app.tap(find.text(words.devicesLogOut).first);
    await app.see(words.signOutUnsentProjects(1));
    await app.tapText(words.commonCancel);
    await app.stop();
  });

  testWidgets('deleting the account names unsent project edits', (
    tester,
  ) async {
    final app = await TestApp.open(tester);
    await _editProjectOffline(app);
    await app.go('/settings/delete-account');
    await app.see(app.words.deleteAccountUnsent);
    await app.stop();
  });

  testWidgets('a sign-in that stays on the device is reported', (tester) async {
    final app = await TestApp.open(tester);
    final words = app.words;
    app.vault.isStuck = true;
    await app.go('/settings');
    await app.tapText(words.shellLogout);
    await app.tap(find.text(words.shellLogout).last);
    expect(find.byType(StartScreen), findsOneWidget);
    await app.see(words.signOutKeptOnDevice);
    await app.stop();
    await app.start();
    expect(find.byType(StartScreen), findsOneWidget);
    await app.see(words.signOutKeptOnDevice);
    await app.stop();
  });

  testWidgets('unreadable edits can be copied once and are then deleted', (
    tester,
  ) async {
    final app = await TestApp.open(tester);
    final words = app.words;
    await app.stop();
    final files = [
      File('${app.root.path}/support/aboutme/journals/$publicResumeId.json'),
      File(
        '${app.root.path}/support/aboutme/project-journals/'
        '$firstProjectId.json',
      ),
    ];
    for (final file in files) {
      file
        ..createSync(recursive: true)
        ..writeAsStringSync('{"left":"Phần còn lại"');
    }
    await app.start();
    await app.see(words.resumeJournalUnreadable);
    await app.see(words.unreadableKept);
    await app.see(words.resumeGoneCopy);
    await app.tapText(words.commonClose);
    expect(find.text(words.resumeJournalUnreadable), findsNothing);
    expect(files.first.parent.listSync(), isEmpty);
    await app.go('/projects');
    await app.see(words.projectJournalUnreadable);
    await app.tapText(words.commonClose);
    expect(files.last.parent.listSync(), isEmpty);
    await app.stop();
  });
}

Json personalOfSaved(TestApp app, String id) =>
    asJson(app.saved(id).document['personalDetails']);
