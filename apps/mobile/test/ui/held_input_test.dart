import 'package:aboutme/document/document_view.dart';
import 'package:aboutme/document/json.dart';
import 'package:aboutme/ui/core/fields.dart';
import 'package:aboutme/ui/core/formats.dart';
import 'package:aboutme/ui/entry/entry_screen.dart';
import 'package:aboutme/ui/entry/text_screen.dart';
import 'package:aboutme/ui/resume/personal_screen.dart';
import 'package:flutter_quill/flutter_quill.dart' as quill;
import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';

import '../support/samples.dart';
import '../support/test_app.dart';

const _resume = '/resumes/$publicResumeId';

Json _firstWork(Json document) => entriesOf(sectionOf(document, 'work')!).first;

String get _path =>
    '$_resume/sections/work/entries/${_firstWork(fullDocument())['id']}';

Finder _error(String text) =>
    find.descendant(of: find.byType(FieldError), matching: find.text(text));

void main() {
  testWidgets('a start date alone is a hint, then an error, and is kept', (
    tester,
  ) async {
    final app = await TestApp.open(
      tester,
      prepare: (app) => _firstWork(
        asJson(app.server.resumes.items[publicResumeId]!['document']),
      ).remove('dates'),
    );
    final words = app.words;
    await app.go(_path);
    await app.tap(
      find.byWidgetPredicate(
        (widget) =>
            widget is PickerField && widget.label == words.fieldsDatesStartDate,
      ),
    );
    await app.tapText(words.commonDone);
    expect(find.text(words.fieldsDatesMissingEnd), findsOneWidget);
    expect(_error(words.fieldsDatesMissingEnd), findsNothing);
    await tester.tap(find.byType(AppBar));
    await tester.pump();
    expect(_error(words.fieldsDatesMissingEnd), findsOneWidget);
    await tester.binding.handlePopRoute();
    await app.settle();
    await app.go(_path);
    await app.see(words.fieldsDatesMissingEnd);
    expect(app.server.count('updateResumeEntry'), 0);
    await app.stop();
  });

  testWidgets('an entry link gets its scheme and a bad one is kept', (
    tester,
  ) async {
    final app = await TestApp.open(tester);
    final words = app.words;
    await app.go(_path);
    await app.enter(words.fieldsEntryWorkEmployerLink, 'github.com/an');
    await app.save();
    expect(
      _firstWork(app.saved().document)['employerLink'],
      'https://github.com/an',
    );
    await app.enter(words.fieldsEntryWorkEmployerLink, 'không phải liên kết');
    expect(find.text(words.fieldsLinksInvalid), findsOneWidget);
    await tester.binding.handlePopRoute();
    await app.settle();
    await app.go(_path);
    await app.see('không phải liên kết');
    expect(find.text(words.fieldsLinksInvalid), findsOneWidget);
    expect(find.byType(EntryScreen), findsOneWidget);
    await app.stop();
  });

  testWidgets('a name over the limit says the limit', (tester) async {
    final app = await TestApp.open(tester);
    final words = app.words;
    await app.go('$_resume/personal');
    await app.enter(words.fieldsPersonalFullName, 'a' * 161);
    expect(find.text(words.projectsErrorsTooLong(160)), findsOneWidget);
    await app.wait(const Duration(seconds: 2));
    expect(app.server.count('updateResumePersonalDetails'), 0);
    await app.stop();
  });

  testWidgets('names are not corrected and the headline has an example', (
    tester,
  ) async {
    final app = await TestApp.open(tester);
    final words = app.words;
    await app.go('$_resume/personal');
    final name = tester.widget<EditableText>(
      app.fieldOf(words.fieldsPersonalFullName),
    );
    expect(name.autocorrect, isFalse);
    expect(
      tester
          .widget<CommitField>(
            find.byWidgetPredicate(
              (widget) =>
                  widget is CommitField &&
                  widget.label == words.fieldsPersonalHeadline,
            ),
          )
          .placeholder,
      words.personalHeadlineExample,
    );
    expect(find.byType(PersonalScreen), findsOneWidget);
    await app.stop();
  });

  testWidgets('text opens at its end and is not lost when it is too long', (
    tester,
  ) async {
    String? committed;
    late BuildContext page;
    final app = await TestApp.open(tester);
    page = tester.element(find.byType(Scaffold).last);
    showTextEditor(
      page,
      TextTarget(
        label: 'Mô tả',
        source: '<p>Một hai</p>',
        maxBytes: 40,
        onCommit: (value) {
          committed = value;
          return true;
        },
        onEditOnWeb: () {},
      ),
    ).ignore();
    await app.settle();
    final editor = tester
        .widget<quill.QuillEditor>(find.byType(quill.QuillEditor))
        .controller;
    expect(editor.selection.baseOffset, 'Một hai'.length);
    editor.replaceText(7, 0, ' ba bốn năm sáu bảy tám chín', null);
    await app.settle();
    await tester.binding.handlePopRoute();
    await app.settle();
    expect(find.text(app.words.textTooLongTitle), findsOneWidget);
    expect(committed, isNull);
    await app.tapText(app.words.trackKeepEditing);
    expect(find.byType(TextScreen), findsOneWidget);
    await tester.binding.handlePopRoute();
    await app.settle();
    await app.tapText(app.words.textDiscard);
    expect(find.byType(TextScreen), findsNothing);
    await app.stop();
  });

  testWidgets('a date is the day it is for the person', (tester) async {
    final app = await TestApp.open(tester);
    final formats = Formats.of(tester.element(find.byType(Scaffold).last));
    final early = DateTime(2026, 1, 10, 1).toUtc();
    final late = DateTime(2026, 1, 10, 23).toUtc();
    for (final instant in [early, late]) {
      expect(
        formats.relative(instant, now: DateTime(2026, 2, 20).toUtc()),
        contains('10'),
      );
    }
    await app.stop();
  });
}
