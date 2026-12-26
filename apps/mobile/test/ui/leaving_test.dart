import 'dart:async';

import 'package:aboutme/ui/core/app_state.dart';
import 'package:aboutme/ui/settings/delete_account_screen.dart';
import 'package:aboutme/ui/start/start_screen.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';

import '../support/samples.dart';
import '../support/test_app.dart';

Object? _held(AppState state, String name) =>
    state.held.read<String>('$publicResumeId.personal.$name');

void main() {
  testWidgets('deleting the account never shows the start screen', (
    tester,
  ) async {
    final app = await TestApp.open(tester);
    final words = app.words;
    await app.go('/settings/delete-account');
    await app.enter(words.privacyDeleteConfirmInput, 'DELETE');
    await app.reach(find.text(words.privacyDeleteAction));
    await tester.tap(find.text(words.privacyDeleteAction).last);
    final shown = <Type>{};
    for (var turn = 0; turn < 60; turn += 1) {
      await app.settle(1);
      for (final type in [StartScreen, AccountDeletedScreen]) {
        if (find.byType(type).evaluate().isNotEmpty) shown.add(type);
      }
    }
    expect(shown, {AccountDeletedScreen});
    expect(app.storedPersonalFiles, isEmpty);
    await app.tapText(words.deleteAccountDoneAction);
    expect(find.byType(StartScreen), findsOneWidget);
    await app.stop();
  });

  testWidgets('text left in a field is gone with the account', (tester) async {
    final app = await TestApp.open(tester);
    final words = app.words;
    await app.go('/resumes/$publicResumeId/personal');
    final field = app.fieldOf(words.fieldsPersonalFullName);
    await app.reach(field);
    await tester.enterText(field, 'Tên bí mật');
    await tester.pump();
    final state = app.dependencies.state;
    unawaited(state.signOut());
    await app.until(() => find.byType(StartScreen).evaluate().isNotEmpty);
    await app.settle();
    expect(_held(state, 'fullName'), isNull);
    expect(app.storedPersonalFiles, isEmpty);
    await app.stop();
  });

  for (final typed in const ['delete', 'Delete', 'DELETE ']) {
    testWidgets('“$typed” confirms a deletion', (tester) async {
      final app = await TestApp.open(tester);
      final words = app.words;
      await app.go('/resumes/$draftResumeId');
      await app.tap(find.byTooltip(words.commonMore).last);
      await app.tapText(words.listDeleteTitle);
      await tester.enterText(find.byType(EditableText).last, typed);
      await tester.pump();
      await app.tap(find.text(words.listDeleteTitle).last);
      expect(app.server.resumes.items, isNot(contains(draftResumeId)));
      await app.go('/settings/delete-account');
      await app.enter(words.privacyDeleteConfirmInput, typed);
      await app.tap(find.text(words.privacyDeleteAction).last);
      expect(app.server.account.isDeleted, isTrue);
      await app.stop();
    });
  }
}
