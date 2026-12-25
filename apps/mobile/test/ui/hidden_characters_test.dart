import 'package:aboutme/ui/core/rich_text_view.dart';
import 'package:aboutme/ui/core/theme.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';

import '../support/samples.dart';
import '../support/test_app.dart';

final RegExp _hidden = RegExp(
  '[\u00AD\u200B\u200C\u200E\u200F\u202A-\u202E\u2066-\u2069\uFEFF]',
);

String _drawn(WidgetTester tester) => [
  for (final widget in tester.widgetList<RichText>(find.byType(RichText)))
    widget.text.toPlainText(),
].join('\n');

void main() {
  testWidgets('a proposed link shows the address that opens', (tester) async {
    await tester.pumpWidget(
      MaterialApp(
        theme: aboutmeTheme(Brightness.light),
        home: const Scaffold(
          body: RichTextView(
            '<p><a href="https://example.com/\u202Emoc.knab\u200B">Ngân hàng'
            '</a></p>',
            showsAddresses: true,
          ),
        ),
      ),
    );
    expect(_drawn(tester), contains('(https://example.com/moc.knab)'));
    expect(_drawn(tester), isNot(contains(_hidden)));
  });

  testWidgets('an assistant cannot turn its name or host around', (
    tester,
  ) async {
    final app = await TestApp.open(
      tester,
      prepare: (app) {
        app.server.account.agents.first
          ..['clientName'] = 'Trợ lý\u202E tốt\u2066'
          ..['clientHost'] = 'moc.\u202Eelpmaxe\u200B.test';
        app.server.resumes.checkpoints[publicResumeId] = [
          {
            ...checkpoint(),
            'cause': 'assistant',
            'actor': {'kind': 'assistant', 'name': 'Trợ\u202E lý'},
          },
        ];
      },
    );
    await app.go('/settings/agents');
    expect(_drawn(tester), contains('Trợ lý tốt'));
    expect(_drawn(tester), contains('moc.elpmaxe.test'));
    expect(_drawn(tester), isNot(contains(_hidden)));
    await app.go('/resumes/$publicResumeId/history');
    expect(_drawn(tester), contains('Trợ lý'));
    expect(_drawn(tester), isNot(contains(_hidden)));
    await app.stop();
  });
}
