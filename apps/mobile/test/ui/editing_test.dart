import 'package:aboutme/document/document_view.dart';
import 'package:aboutme/document/json.dart';
import 'package:aboutme/ui/entry/entry_screen.dart';
import 'package:aboutme/ui/resume/personal_screen.dart';
import 'package:aboutme/ui/resume/resume_screen.dart';
import 'package:aboutme/ui/resumes/resumes_screen.dart';
import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';

import '../support/fake_server.dart';
import '../support/samples.dart';
import '../support/test_app.dart';

const _resume = '/resumes/$publicResumeId';

Json _personal(TestApp app) => personalOf(app.saved().document);

void main() {
  testWidgets('opens a resume, edits a field and goes back', (tester) async {
    final app = await TestApp.open(tester);
    final words = app.words;
    await app.tapText('Kỹ sư phần mềm');
    expect(find.byType(ResumeScreen), findsOneWidget);
    await app.tapText(words.editorPersonalDetails);
    expect(find.byType(PersonalScreen), findsOneWidget);
    await app.enter(words.fieldsPersonalFullName, 'Trần An');
    await app.save();
    expect(_personal(app)['fullName'], 'Trần An');
    expect(app.server.count('updateResumePersonalDetails'), 1);

    await tester.binding.handlePopRoute();
    await app.settle();
    expect(find.byType(ResumeScreen), findsOneWidget);
    expect(find.textContaining('Trần An'), findsOneWidget);
    await tester.binding.handlePopRoute();
    await app.settle();
    expect(find.byType(ResumesScreen), findsOneWidget);
    await app.stop();
  });

  testWidgets('sends an offline edit after the connection returns', (
    tester,
  ) async {
    final app = await TestApp.open(tester);
    await app.go('$_resume/personal');
    app.server.isOffline = true;
    await app.enter(app.words.fieldsPersonalFullName, 'Trần An');
    await app.wait(const Duration(seconds: 3));
    expect(find.text(app.words.commonOffline), findsWidgets);
    app.server.isOffline = false;
    await app.wait(const Duration(seconds: 40));
    await app.until(() => _personal(app)['fullName'] == 'Trần An');
    expect(_personal(app)['fullName'], 'Trần An');
    expect(
      find.descendant(
        of: find.byType(PersonalScreen),
        matching: find.text(app.words.commonOffline),
      ),
      findsNothing,
    );
    await app.stop();
  });

  testWidgets('an unsent edit survives a restart of the app', (tester) async {
    final app = await TestApp.open(tester);
    await app.go('$_resume/personal');
    app.server.isOffline = true;
    await app.enter(app.words.fieldsPersonalFullName, 'Trần An');
    await app.wait(const Duration(seconds: 2));
    await app.stop();
    expect(_personal(app)['fullName'], isNot('Trần An'));

    app.server.isOffline = false;
    await app.start();
    await app.until(() => _personal(app)['fullName'] == 'Trần An');
    await app.until(() => app.storedJournals.isEmpty);
    expect(_personal(app)['fullName'], 'Trần An');
    expect(app.server.applied.values, everyElement(1));
    expect(app.storedJournals, isEmpty);
    await app.stop();
  });

  testWidgets('text being typed is kept when the app leaves the screen', (
    tester,
  ) async {
    final app = await TestApp.open(tester);
    await app.go('$_resume/personal');
    await tester.enterText(
      app.fieldOf(app.words.fieldsPersonalFullName),
      'Trần An',
    );
    for (final state in [
      AppLifecycleState.inactive,
      AppLifecycleState.hidden,
      AppLifecycleState.paused,
    ]) {
      tester.binding.handleAppLifecycleStateChanged(state);
    }
    await app.until(() => _personal(app)['fullName'] == 'Trần An', turns: 20);
    expect(_personal(app)['fullName'], 'Trần An');
    for (final state in [
      AppLifecycleState.hidden,
      AppLifecycleState.inactive,
      AppLifecycleState.resumed,
    ]) {
      tester.binding.handleAppLifecycleStateChanged(state);
    }
    await app.settle();
    await app.stop();
  });

  testWidgets('a change from the web appears while the screen is open', (
    tester,
  ) async {
    final app = await TestApp.open(tester);
    await app.go('$_resume/personal');
    app.server.resumes.editElsewhere(publicResumeId, (document) {
      personalOf(document)['headline'] = 'Từ web';
    });
    await app.settle();
    expect(find.text('Từ web'), findsOneWidget);
    await app.stop();
  });

  testWidgets('a conflict shows both versions and keeps the chosen one', (
    tester,
  ) async {
    final app = await TestApp.open(tester);
    final words = app.words;
    await app.go('$_resume/personal');
    app.server.isOffline = true;
    await app.enter(words.fieldsPersonalFullName, 'Tên trên điện thoại');
    await app.wait(const Duration(seconds: 2));
    app.server.resumes.editElsewhere(publicResumeId, (document) {
      personalOf(document)['fullName'] = 'Tên trên web';
    });
    app.server.isOffline = false;
    await app.wait(const Duration(seconds: 40));
    await app.reach(find.text(words.resumeReview));
    expect(
      find.text(words.resumeConflictBanner(1)),
      findsWidgets,
      reason: app.shown,
    );
    await app.tapText(words.resumeReview);
    expect(find.textContaining('Tên trên web'), findsWidgets);
    expect(find.textContaining('Tên trên điện thoại'), findsWidgets);
    await app.tapText(words.editorConflictControlApplyField);
    await app.save();
    expect(_personal(app)['fullName'], 'Tên trên điện thoại');
    await app.stop();
  });

  testWidgets('adds, fills and deletes an entry', (tester) async {
    final app = await TestApp.open(tester);
    final words = app.words;
    await app.go('$_resume/sections/work');
    await app.tapText(words.fieldsSectionAddEntry);
    expect(find.byType(EntryScreen), findsOneWidget);
    await app.enter(words.fieldsEntryWorkJobTitle, 'Kỹ sư trưởng');
    await app.save();
    List<Json> entries() => entriesOf(sectionOf(app.saved().document, 'work')!);
    expect(entries(), hasLength(3));
    expect(entries().last['jobTitle'], 'Kỹ sư trưởng');

    await app.tapText(words.fieldsSectionDeleteEntry);
    await app.tap(find.text(words.fieldsSectionDelete).last);
    await app.save();
    expect(entries(), hasLength(2));
    await app.stop();
  });

  testWidgets('creates a resume and opens it', (tester) async {
    final app = await TestApp.open(tester);
    final words = app.words;
    app.server.resumes.items.remove(draftResumeId);
    await app.go('/resumes/new');
    await app.enter(words.createTitle, 'CV mới');
    expect(
      tester
          .widget<EditableText>(app.fieldOf(words.createTitle))
          .controller
          .text,
      'CV mới',
    );
    app.server.plan('createResume', Fault.lostResponse);
    await app.tapText(words.listCreate);
    expect(find.text(words.createUncertain), findsOneWidget);
    expect(app.server.resumes.items, hasLength(2));
    await app.tapText(words.createAbandon);
    await app.stop();
  });

  testWidgets('deleting a resume needs the word', (tester) async {
    final app = await TestApp.open(tester);
    final words = app.words;
    await app.tap(find.byTooltip(words.listMoreActions('Kỹ sư phần mềm')));
    await app.tapText(words.commonDelete);
    await tester.enterText(find.byType(EditableText).last, 'DELETE');
    await app.settle();
    await app.tap(find.text(words.listDeleteTitle).last);
    expect(app.server.resumes.items.keys, [draftResumeId]);
    expect(find.text('Kỹ sư phần mềm'), findsNothing);
    await app.stop();
  });

  testWidgets('copies the public link', (tester) async {
    final app = await TestApp.open(tester);
    final words = app.words;
    final copied = <Object?>[];
    tester.binding.defaultBinaryMessenger.setMockMethodCallHandler(
      SystemChannels.platform,
      (call) async {
        if (call.method == 'Clipboard.setData') copied.add(call.arguments);
        return null;
      },
    );
    await app.go(_resume);
    await app.tap(find.byTooltip(words.listShare));
    await app.tapText(words.publishCopyLink);
    expect('$copied', contains('https://aboutme.vn/minh-chau'));
    await app.stop();
  });
}
