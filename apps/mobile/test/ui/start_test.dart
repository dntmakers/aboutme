import 'package:aboutme/session/system_browser.dart';
import 'package:aboutme/ui/resumes/resumes_screen.dart';
import 'package:aboutme/ui/start/session_cover.dart';
import 'package:aboutme/ui/start/start_screen.dart';
import 'package:aboutme/ui/start/update_screen.dart';
import 'package:flutter_test/flutter_test.dart';

import '../support/fake_server.dart';
import '../support/samples.dart';
import '../support/test_app.dart';

void main() {
  testWidgets('a person signs in and sees their resumes', (tester) async {
    final app = TestApp.create(tester)..seed();
    await app.start();
    expect(find.byType(StartScreen), findsOneWidget, reason: app.shown);
    await app.tapText(app.words.startSignIn);
    await app.see('Kỹ sư phần mềm');
    expect(find.byType(ResumesScreen), findsOneWidget);
    expect(app.browser.opened.single.queryParameters['lang'], 'vi');
    await app.stop();
  });

  testWidgets('cancelling and losing the connection say so', (tester) async {
    final app = TestApp.create(tester);
    await app.start();
    app.browser.problem = const BrowserCancelled();
    await app.tapText(app.words.startSignIn);
    expect(find.text(app.words.startCancelled), findsOneWidget);
    app.browser.problem = null;
    app.server.plan('exchangeNativeCode', Fault.offline);
    await app.tapText(app.words.startSignIn);
    expect(find.text(app.words.startOffline), findsOneWidget);
    await app.stop();
  });

  testWidgets('a lost session covers the screen and keeps the work', (
    tester,
  ) async {
    final app = TestApp.create(tester)
      ..seed()
      ..signIn();
    await app.start();
    await app.go('/resumes/$publicResumeId/personal');
    app.server.account.endSession();
    await app.enter(app.words.fieldsPersonalFullName, 'An');
    await app.save();
    expect(find.byType(SessionCover), findsOneWidget);
    await app.tapText(app.words.startSignIn);
    await app.wait(const Duration(seconds: 3));
    expect(
      find.byType(SessionCover),
      findsNothing,
      reason: '${app.dependencies.session.status} ${app.shown}',
    );
    expect((app.saved().document['personalDetails']! as Map)['fullName'], 'An');
    await app.stop();
  });

  testWidgets('a server that needs a newer app covers everything', (
    tester,
  ) async {
    final app = TestApp.create(tester)
      ..seed()
      ..signIn();
    app.server.account.capabilities['nativeApp'] = {
      'minimumBuild': {'ios': 9, 'android': 9},
    };
    await app.start();
    expect(find.byType(UpdateScreen), findsOneWidget);
    await app.stop();
  });

  testWidgets('a server without app sign-in says so before anyone tries', (
    tester,
  ) async {
    final app = TestApp.create(tester)..seed();
    app.server.account.capabilities['nativeApp'] = null;
    await app.start();
    await app.see(app.words.startUnavailable);
    await app.stop();
  });
}
