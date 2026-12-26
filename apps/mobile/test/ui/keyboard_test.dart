import 'package:aboutme/ui/core/buttons.dart';
import 'package:aboutme/ui/core/sheets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';

import '../support/samples.dart';
import '../support/test_app.dart';

const _resume = '/resumes/$publicResumeId';

const _phones = [
  (Size(320, 568), 260.0),
  (Size(360, 640), 280.0),
  (Size(568, 320), 200.0),
  (Size(640, 360), 200.0),
];

void main() {
  Future<void> expectVisible(TestApp app, Finder field, String reason) async {
    final tester = app.tester;
    final view = tester.view;
    await app.reach(field);
    await tester.ensureVisible(field);
    await tester.pump(const Duration(milliseconds: 300));
    await tester.tap(field, warnIfMissed: false);
    await tester.pump();
    final node = tester.widget<EditableText>(field).focusNode..requestFocus();
    await tester.pump();
    final (_, keyboard) = _phones.firstWhere(
      (phone) => phone.$1 == view.physicalSize,
    );
    view.viewInsets = FakeViewPadding(bottom: keyboard);
    await app.settle(8);
    expect(tester.takeException(), isNull, reason: reason);
    expect(node.hasFocus, isTrue, reason: reason);
    final caret = tester.state<EditableTextState>(field).renderEditable;
    final spot = caret.localToGlobal(
      caret
          .getLocalRectForCaret(
            TextPosition(
              offset: tester
                  .widget<EditableText>(field)
                  .controller
                  .selection
                  .extentOffset
                  .clamp(0, 1 << 20),
            ),
          )
          .center,
    );
    expect(
      spot.dy,
      inInclusiveRange(0, view.physicalSize.height - keyboard),
      reason: reason,
    );
    expect(
      tester.hitTestOnBinding(spot).path.map((entry) => entry.target),
      contains(caret),
      reason: reason,
    );
    FocusManager.instance.primaryFocus?.unfocus();
    view.viewInsets = FakeViewPadding.zero;
    await app.settle(4);
    expect(tester.takeException(), isNull, reason: reason);
  }

  for (final (size, _) in _phones) {
    for (final scale in const [1.0, 1.3, 2.0]) {
      testWidgets(
        'the field stays in view at ${size.width}x${size.height}, $scale',
        (tester) async {
          tester.platformDispatcher.textScaleFactorTestValue = scale;
          addTearDown(tester.platformDispatcher.clearAllTestValues);
          final app = await TestApp.open(tester);
          tester.view.physicalSize = size;
          final words = app.words;
          for (final (path, label) in [
            ('/resumes/$draftResumeId/publish', words.publishSlug),
            ('/resumes/$draftResumeId/publish', words.publishPageTitle),
            ('/tracks/new', words.trackTitle),
            ('/tracks/new', words.trackDetails),
            ('/resumes/new', words.createTitle),
            ('$_resume/personal', words.fieldsPersonalHeadline),
            ('/projects/$firstProjectId', words.projectsRepositoryUrl),
            ('/settings/delete-account', words.privacyDeleteConfirmInput),
          ]) {
            await app.go(path);
            await expectVisible(app, app.fieldOf(label), '$path $label');
          }
          await app.go('/projects');
          await app.tapText(words.projectsNewProject);
          await expectVisible(
            app,
            app.fieldOf(words.projectsNameLabel),
            'a sheet',
          );
          await app.tapText(words.commonCancel);
          await app.go('/resumes/$draftResumeId');
          await app.tap(find.byTooltip(words.commonMore).last);
          await app.tapText(words.listDeleteTitle);
          await expectVisible(
            app,
            find.descendant(
              of: find.byType(DialogFrame),
              matching: find.byType(EditableText),
            ),
            'a dialog',
          );
          await app.tapText(words.commonCancel);
          await app.stop();
        },
      );
    }
  }

  testWidgets('a refusal closes the keyboard and stays in view', (
    tester,
  ) async {
    tester.platformDispatcher.textScaleFactorTestValue = 2;
    addTearDown(tester.platformDispatcher.clearAllTestValues);
    final app = await TestApp.open(tester);
    tester.view.physicalSize = const Size(360, 640);
    final words = app.words;
    await app.go('/resumes/new');
    await app.enter(words.createTitle, 'CV mới');
    app.server.isOffline = true;
    await tester.tap(
      find.byWidgetPredicate(
        (item) => item is AppButton && item.label == words.listCreate,
      ),
    );
    await app.settle();
    expect(find.text(words.createUncertain).hitTestable(), findsOneWidget);
    expect(tester.takeException(), isNull);
    await app.stop();
  });
}
