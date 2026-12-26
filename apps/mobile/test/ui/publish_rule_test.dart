import 'package:aboutme/ui/core/buttons.dart';
import 'package:aboutme/ui/core/fields.dart';
import 'package:aboutme/ui/core/notices.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';

import '../support/fake_server.dart';
import '../support/samples.dart';
import '../support/test_app.dart';

const _public = '/resumes/$publicResumeId/publish';
const _draft = '/resumes/$draftResumeId/publish';

Finder _button(String label) =>
    find.byWidgetPredicate((item) => item is AppButton && item.label == label);

AppButton _submit(WidgetTester tester, String label) =>
    tester.widget(_button(label).last);

bool _isOn(WidgetTester tester, String label) => tester
    .widget<SwitchRow>(
      find.byWidgetPredicate(
        (item) => item is SwitchRow && item.label == label,
      ),
    )
    .value;

void main() {
  testWidgets('a resume that was public before opens ready to publish', (
    tester,
  ) async {
    final app = await TestApp.open(
      tester,
      prepare: (app) =>
          app.server.resumes.items[draftResumeId]!['slug'] = 'cv-tieng-anh',
    );
    final words = app.words;
    await app.go(_draft);
    expect(_isOn(tester, words.publishLive), isTrue);
    expect(_submit(tester, words.publishPublish).kind, ButtonKind.seal);
    await app.tapText(words.publishPublish);
    expect(app.server.resumes.items[draftResumeId]!['live'], isTrue);
    await app.stop();
  });

  testWidgets('keeping a resume private is a plain save', (tester) async {
    final app = await TestApp.open(
      tester,
      prepare: (app) =>
          app.server.resumes.items[draftResumeId]!['slug'] = 'cv-tieng-anh',
    );
    final words = app.words;
    await app.go(_draft);
    await app.tapText(words.publishLive);
    expect(_submit(tester, words.commonSave).kind, ButtonKind.primary);
    expect(_submit(tester, words.commonSave).onPressed, isNull);
    await app.enter(words.publishPageTitle, 'Trang của tôi');
    expect(_submit(tester, words.commonSave).onPressed, isNotNull);
    await app.tapText(words.commonSave);
    final sent = app.server.of('publishResume').single.body;
    expect(sent['live'], isFalse);
    expect(sent['publicTitle'], 'Trang của tôi');
    final result = find.widgetWithText(StatusBanner, words.publishPrivate);
    expect(result.hitTestable(), findsOneWidget);
    expect(
      tester.getBottomLeft(result).dy,
      lessThanOrEqualTo(tester.getTopLeft(_button(words.commonSave).last).dy),
    );
    await tester.tap(find.byTooltip(words.commonClose));
    await tester.pump();
    expect(result, findsNothing);
    await app.stop();
  });

  testWidgets('the summary names the community page', (tester) async {
    final app = await TestApp.open(tester);
    final words = app.words;
    await app.go(_public);
    await app.reach(find.textContaining(words.publishShowsName));
    final listed = find.textContaining(words.publishSummaryShowcase);
    expect(listed, findsNothing);
    await app.tapText(words.publishShowcaseLabel);
    await app.reach(find.textContaining(words.publishShowsName));
    expect(listed, findsOneWidget);
    await app.tapText(words.publishSignInToView);
    expect(_isOn(tester, words.publishShowcaseLabel), isFalse);
    expect(find.text(words.publishShowcaseRoleLabel), findsNothing);
    await app.reach(find.textContaining(words.publishShowsName));
    expect(listed, findsNothing);
    await app.stop();
  });

  testWidgets('turning Public off and on again changes nothing', (
    tester,
  ) async {
    final app = await TestApp.open(tester);
    final words = app.words;
    await app.go(_public);
    final before = [
      for (final label in [words.publishDownload, words.publishDiscovery])
        _isOn(tester, label),
    ];
    await app.tapText(words.publishLive);
    expect(_isOn(tester, words.publishDownload), isFalse);
    await app.tapText(words.publishLive);
    expect([
      for (final label in [words.publishDownload, words.publishDiscovery])
        _isOn(tester, label),
    ], before);
    expect(_submit(tester, words.publishUpdate).onPressed, isNull);
    expect(find.text(words.commonNothingChanged), findsOneWidget);
    await app.stop();
  });

  testWidgets('taking a page down says so at the button', (tester) async {
    final app = await TestApp.open(tester);
    final words = app.words;
    await app.go(_public);
    await app.tapText(words.publishLive);
    await app.tapText(words.publishUnpublish);
    await app.tap(find.text(words.publishUnpublish).last);
    expect(app.server.resumes.items[publicResumeId]!['live'], isFalse);
    expect(
      find.widgetWithText(StatusBanner, words.publishPrivate).hitTestable(),
      findsOneWidget,
    );
    expect(_submit(tester, words.commonSave).onPressed, isNull);
    await app.stop();
  });

  for (final (code, field) in const [
    ('slug', 0),
    ('publicTitle', 1),
    ('faviconEmoji', 2),
  ]) {
    testWidgets('a refused $code has the focus', (tester) async {
      final app = await TestApp.open(tester);
      final words = app.words;
      await app.go(_draft);
      await app.enter(words.publishSlug, 'cv-tieng-anh');
      app.server.plan(
        'publishResume',
        Reply.error(
          422,
          'publish_invalid',
          details: {
            'issues': [
              {'path': code, 'code': 'invalid_format', 'message': 'no'},
            ],
          },
        ),
      );
      await app.tapText(words.publishPublish);
      final label = [
        words.publishSlug,
        words.publishPageTitle,
        words.publishPageEmoji,
      ][field];
      final input = tester.widget<EditableText>(app.fieldOf(label));
      expect(input.focusNode.hasFocus, isTrue);
      expect(app.fieldOf(label).hitTestable(), findsOneWidget);
      await app.stop();
    });
  }
}
