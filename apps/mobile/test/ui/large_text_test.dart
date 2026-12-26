import 'dart:typed_data';

import 'package:aboutme/document/photo_crop.dart';
import 'package:aboutme/ui/core/buttons.dart';
import 'package:aboutme/ui/core/choices.dart';
import 'package:aboutme/ui/resume/photo_crop_screen.dart';
import 'package:flutter/rendering.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';

import '../support/fake_resumes.dart';
import '../support/samples.dart';
import '../support/test_app.dart';

const _resume = '/resumes/$publicResumeId';

Future<TestApp> _large(
  WidgetTester tester, {
  void Function(TestApp app)? prepare,
}) async {
  tester.platformDispatcher.textScaleFactorTestValue = 2;
  addTearDown(tester.platformDispatcher.clearAllTestValues);
  final app = await TestApp.open(tester, prepare: prepare);
  tester.view.physicalSize = const Size(320, 568);
  await app.settle();
  return app;
}

bool _isWhole(WidgetTester tester, Finder text) =>
    !tester.renderObject<RenderParagraph>(text).didExceedMaxLines;

int _lines(WidgetTester tester, Finder text) {
  final paragraph = tester.renderObject<RenderParagraph>(text);
  return (paragraph.size.height /
          paragraph.getFullHeightForCaret(const TextPosition(offset: 0)))
      .round();
}

Finder _button(String label) => find.byWidgetPredicate(
  (widget) => widget is AppButton && widget.label == label,
);

void main() {
  testWidgets('the address keeps the width of the screen', (tester) async {
    final app = await _large(tester);
    await app.go('$_resume/publish');
    final field = app.fieldOf(app.words.publishSlug);
    await app.reach(field);
    expect(tester.getSize(field).width, greaterThan(240));
    expect(find.text('aboutme.vn/'), findsOneWidget);
    await app.stop();
  });

  testWidgets('Accept and Reject stack', (tester) async {
    final app = await _large(
      tester,
      prepare: (app) {
        app.server.resumes.proposals[publicResumeId] = [
          resumeProposal([proposalChange('a')]),
        ];
        app.server.library.proposals[firstProjectId] = [
          projectProposal(kind: 'delete'),
        ];
      },
    );
    final words = app.words;
    for (final path in ['$_resume/proposals', '/projects/$firstProjectId']) {
      await app.go(path);
      await app.reach(_button(words.proposalsAccept));
      await app.reach(_button(words.proposalsReject));
      expect(
        tester.getTopLeft(_button(words.proposalsReject)).dy,
        greaterThanOrEqualTo(
          tester.getBottomLeft(_button(words.proposalsAccept)).dy,
        ),
        reason: path,
      );
    }
    await app.stop();
  });

  testWidgets('three choices do not break inside a word', (tester) async {
    final app = await _large(tester);
    await app.go('/settings');
    final label = find.text(app.words.settingsThemeSystem);
    await app.reach(label);
    expect(_lines(tester, label), 1);
    expect(find.byType(SegmentedPill<Object?>), findsNothing);
    await app.stop();
  });

  testWidgets('the photo crop names its page', (tester) async {
    final app = await _large(tester);
    final words = app.words;
    final result =
        Navigator.of(
          tester.element(find.byType(Scaffold).last),
          rootNavigator: true,
        ).push(
          MaterialPageRoute<({PhotoCrop? crop})>(
            builder: (_) =>
                PhotoCropScreen(bytes: Uint8List.fromList(tinyPng), crop: null),
          ),
        );
    await app.until(() => tester.any(_button(words.controlsSaveCrop)));
    await app.settle();
    expect(tester.takeException(), isNull);
    expect(
      _isWhole(
        tester,
        find
            .descendant(
              of: find.byType(AppBar),
              matching: find.byType(RichText),
            )
            .first,
      ),
      isTrue,
    );
    await app.tap(_button(words.controlsSaveCrop));
    expect((await result)?.crop, isNotNull);
    await app.stop();
  });
}
