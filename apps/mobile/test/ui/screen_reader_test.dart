import 'package:aboutme/document/document_view.dart';
import 'package:aboutme/document/json.dart';
import 'package:aboutme/document/public_page.dart';
import 'package:aboutme/ui/core/buttons.dart';
import 'package:aboutme/ui/entry/text_screen.dart';
import 'package:aboutme/ui/resume/personal_screen.dart';
import 'package:flutter/semantics.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';

import '../support/samples.dart';
import '../support/test_app.dart';

const _resume = '/resumes/$publicResumeId';

Json get _entry => entriesOf(sectionOf(fullDocument(), 'work')!).first;

Finder _button(String label) => find.byWidgetPredicate(
  (widget) => widget is AppButton && widget.label == label,
);

void main() {
  testWidgets('an entry moves from its own actions', (tester) async {
    final semantics = tester.ensureSemantics();
    final app = await TestApp.open(tester);
    final words = app.words;
    await app.go('$_resume/sections/work');
    final row = find.text(_entry['jobTitle']! as String);
    await app.reach(row);
    final data = tester.getSemantics(row).getSemanticsData();
    final actions = [
      for (final id in data.customSemanticsActionIds ?? const <int>[])
        CustomSemanticsAction.getAction(id)?.label,
    ];
    expect(actions, contains(words.controlsMoveDown));
    expect(data.hasAction(SemanticsAction.tap), isTrue);
    expect(find.bySemanticsLabel(RegExp('^Kéo để')), findsNothing);
    semantics.dispose();
    await app.stop();
  });

  testWidgets('each contact detail names its menu', (tester) async {
    final app = await TestApp.open(tester);
    await app.go('$_resume/personal');
    await app.reach(
      find.descendant(
        of: find.byType(PersonalScreen),
        matching: find.byIcon(Icons.more_vert),
      ),
    );
    final names = [
      for (final widget in tester.widgetList<NamedIconButton>(
        find.descendant(
          of: find.byType(PersonalScreen),
          matching: find.byType(NamedIconButton),
        ),
      ))
        if (widget.icon == Icons.more_vert) widget.name,
    ];
    expect(names, isNotEmpty);
    expect(names.toSet(), hasLength(names.length));
    final first = contactsOf(app.saved().document).first;
    expect(names.join('|'), contains('${first['value']}'));
    await app.stop();
  });

  testWidgets('a create that is refused goes to its first field', (
    tester,
  ) async {
    final app = await TestApp.open(tester);
    final words = app.words;
    await app.go('/resumes/new');
    await app.tap(_button(words.listCreate));
    expect(
      tester
          .widget<EditableText>(app.fieldOf(words.createTitle))
          .focusNode
          .hasFocus,
      isTrue,
    );
    await app.go('/projects');
    await app.tap(_button(words.projectsNewProject));
    await app.tap(_button(words.projectsCreate).last);
    expect(
      tester
          .widget<EditableText>(app.fieldOf(words.projectsNameLabel))
          .focusNode
          .hasFocus,
      isTrue,
    );
    await app.tapText(words.commonCancel);
    await app.go('/projects/$firstProjectId');
    await app.tapText(words.projectsChangeAddress);
    final address = app.fieldOf(words.projectsNewAddress);
    await tester.enterText(address, 'Không hợp lệ');
    FocusManager.instance.primaryFocus?.unfocus();
    await tester.pump();
    await app.tap(_button(words.projectsChangeAddress).last);
    expect(tester.widget<EditableText>(address).focusNode.hasFocus, isTrue);
    await app.tapText(words.commonCancel);
    await app.stop();
  });

  testWidgets('neighboring controls leave a gap', (tester) async {
    final app = await TestApp.open(tester);
    double gap(Finder one, Finder next) =>
        tester.getCenter(next).dx - tester.getCenter(one).dx - 48;

    await app.go('$_resume/publish');
    final icons = [for (final icon in suggestedIcons.take(2)) find.text(icon)];
    await app.reach(icons.first);
    expect(gap(icons.first, icons.last), greaterThanOrEqualTo(8));
    await app.go('$_resume/sections/work/entries/${_entry['id']}');
    await app.tap(find.byType(RichTextField));
    expect(
      gap(find.byIcon(Icons.format_bold), find.byIcon(Icons.format_italic)),
      greaterThanOrEqualTo(8),
    );
    await tester.binding.handlePopRoute();
    await app.settle();
    await app.stop();
  });
}
