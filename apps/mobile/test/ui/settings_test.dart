import 'package:aboutme/ui/start/start_screen.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';

import '../support/samples.dart';
import '../support/test_app.dart';

void main() {
  testWidgets('changes the language and the theme and keeps them', (
    tester,
  ) async {
    final app = await TestApp.open(tester);
    await app.go('/settings');
    await app.tapText('English');
    expect(find.text('Settings'), findsWidgets);
    await app.tapText('Dark');
    expect(
      Theme.of(tester.element(find.byType(Scaffold).last)).brightness,
      Brightness.dark,
    );
    await app.stop();
    await app.start();
    await app.go('/settings');
    expect(find.text('Settings'), findsWidgets);
    expect(
      Theme.of(tester.element(find.byType(Scaffold).last)).brightness,
      Brightness.dark,
    );
    await app.stop();
  });

  testWidgets('ends another device', (tester) async {
    final app = await TestApp.open(tester);
    await app.go('/settings/devices');
    await app.tap(find.text(app.words.devicesLogOut).last);
    expect(app.server.count('deleteSession'), 1);
    expect(app.server.account.sessions, hasLength(1));
    await app.stop();
  });

  testWidgets('says that an assistant left changes behind', (tester) async {
    final app = await TestApp.open(
      tester,
      prepare: (app) => app.server.account.agents.first['connected'] = false,
    );
    final words = app.words;
    await app.go('/settings/agents');
    await app.see(words.agentsDisconnected);
    expect(find.text(words.agentsRevoke), findsNothing);
    await app.tapText(words.agentsWithdraw);
    expect(find.text(words.agentsWithdrawTitle), findsOneWidget);
    expect(find.text(words.agentsWithdrawDescription), findsOneWidget);
    await app.tap(find.text(words.agentsWithdraw).last);
    expect(app.server.count('revokeAgentGrant'), 1);
    expect(find.text(words.agentsEmptyTitle), findsOneWidget);
    await app.stop();
  });

  testWidgets('lists ten connected and ten disconnected assistants', (
    tester,
  ) async {
    final app = await TestApp.open(
      tester,
      prepare: (app) => app.server.account.agents = [
        for (var index = 0; index < 20; index += 1)
          {
            ...agentGrant(),
            'id': '90000000-0000-4000-8000-${'$index'.padLeft(12, '0')}',
            'connected': index < 10,
          },
      ],
    );
    final words = app.words;
    await app.go('/settings/agents');
    final last = '${words.agentsWithdraw}: ${agentGrant()['clientName']}';
    expect(find.bySemanticsLabel(last), findsNothing);
    await tester.scrollUntilVisible(find.text(words.agentsGuideLink), 400);
    expect(find.text(words.agentsWithdraw), findsWidgets);
    expect(app.server.count('listAgentGrants'), 1);
    await app.stop();
  });

  testWidgets('disconnects an assistant after a confirmation', (tester) async {
    final app = await TestApp.open(tester);
    final words = app.words;
    await app.go('/settings/agents');
    await app.tapText(words.agentsRevoke);
    expect(app.server.account.agents, hasLength(1));
    await app.tap(find.text(words.agentsRevokeConfirm).last);
    expect(app.server.account.agents, isEmpty);
    expect(find.text(words.agentsEmptyTitle), findsOneWidget);
    await app.stop();
  });

  testWidgets('signs out without a connection and leaves nothing', (
    tester,
  ) async {
    final app = await TestApp.open(tester);
    final words = app.words;
    await app.go('/resumes/$publicResumeId');
    await app.go('/settings');
    app.server.isOffline = true;
    await app.tapText(words.shellLogout);
    await app.tap(find.text(words.shellLogout).last);
    expect(find.byType(StartScreen), findsOneWidget);
    expect(app.vault.tokens, isNull);
    expect(app.storedPersonalFiles, isEmpty);
    await app.stop();
  });

  testWidgets('deletes the account after the typed word', (tester) async {
    final app = await TestApp.open(tester);
    final words = app.words;
    await app.go('/settings/delete-account');
    await app.tap(find.text(words.privacyDeleteAction).last);
    expect(app.server.account.isDeleted, isFalse);
    await app.enter(words.privacyDeleteConfirmInput, 'DELETE');
    await app.tap(find.text(words.privacyDeleteAction).last);
    expect(app.server.account.isDeleted, isTrue);
    expect(find.text(words.deleteAccountDoneTitle), findsOneWidget);
    expect(app.vault.tokens, isNull);
    expect(app.storedPersonalFiles, isEmpty);
    await app.stop();
  });

  testWidgets('confirms the person before deleting when asked', (tester) async {
    final app = await TestApp.open(
      tester,
      prepare: (app) => app.server.account.needsReauth = true,
    );
    final words = app.words;
    await app.go('/settings/delete-account');
    await app.enter(words.privacyDeleteConfirmInput, 'DELETE');
    await app.tap(find.text(words.privacyDeleteAction).last);
    expect(app.server.account.isDeleted, isFalse);
    await app.tapText(words.reauthContinue);
    expect(app.server.account.reauths, 1);
    expect(app.server.account.isDeleted, isFalse);
    expect(find.text(words.reauthDone), findsOneWidget);
    await app.tap(find.text(words.privacyDeleteAction).last);
    expect(app.server.account.isDeleted, isTrue);
    await app.stop();
  });
}
