import 'package:aboutme/document/document_view.dart';
import 'package:aboutme/document/json.dart';
import 'package:aboutme/ui/core/notices.dart';
import 'package:aboutme/ui/core/status.dart';
import 'package:aboutme/ui/entry/text_screen.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';

import '../support/fake_server.dart';
import '../support/samples.dart';
import '../support/test_app.dart';

const _resume = '/resumes/$publicResumeId';

String _entry() =>
    entriesOf(sectionOf(fullDocument(), 'work')!).first['id']! as String;

void main() {
  final screens = {
    'an entry': '$_resume/sections/work/entries/${_entry()}',
    'a section': '$_resume/sections/work',
    'personal details': '$_resume/personal',
    'the resume details': '$_resume/details',
    'the section order': '$_resume/arrange',
  };
  for (final MapEntry(key: name, value: path) in screens.entries) {
    testWidgets('$name shows whether the work is saved', (tester) async {
      final app = await TestApp.open(tester);
      await app.go(path);
      expect(
        find.descendant(
          of: find.byType(AppBar),
          matching: find.text(app.words.stateSaved),
        ),
        findsOneWidget,
      );
      await app.stop();
    });
  }

  testWidgets('the text editor shows whether the text is saved', (
    tester,
  ) async {
    final app = await TestApp.open(tester);
    await app.go('$_resume/sections/work/entries/${_entry()}');
    await app.tap(find.byType(RichTextField));
    expect(
      find.descendant(
        of: find.byType(TextScreen),
        matching: find.byType(StateMark),
      ),
      findsOneWidget,
    );
    await tester.binding.handlePopRoute();
    await app.settle();
    await app.stop();
  });

  testWidgets('a refused field is named at the top of the screen', (
    tester,
  ) async {
    final app = await TestApp.open(tester);
    final words = app.words;
    await app.go('$_resume/personal');
    app.server.plan(
      'updateResumePersonalDetails',
      Reply.error(
        422,
        'document_invalid',
        details: {
          'issues': [
            {'path': 'fullName', 'code': 'too_long', 'message': 'too long'},
          ],
        },
      ),
    );
    await app.enter(words.fieldsPersonalFullName, 'Trần An');
    await app.wait(const Duration(seconds: 2));
    await app.see(words.editorCheckFields);
    expect(
      find.textContaining(
        '${words.editorPersonalDetails} · ${words.fieldsPersonalFullName}',
      ),
      findsOneWidget,
    );
    await app.stop();
  });

  testWidgets('coming back online is told', (tester) async {
    final app = await TestApp.open(tester);
    await app.go('$_resume/personal');
    app.server.isOffline = true;
    await app.enter(app.words.fieldsPersonalFullName, 'Trần An');
    await app.wait(const Duration(seconds: 3));
    expect(find.text(app.words.commonBackOnline), findsNothing);
    app.server.isOffline = false;
    var isTold = false;
    for (var turn = 0; turn < 40 && !isTold; turn += 1) {
      await app.wait(const Duration(seconds: 1));
      isTold = find.text(app.words.commonBackOnline).evaluate().isNotEmpty;
    }
    expect(isTold, isTrue);
    await app.stop();
  });

  testWidgets('a decision on a proposal is told at the button', (tester) async {
    final app = await TestApp.open(
      tester,
      prepare: (app) => app.server.resumes
        ..proposals[publicResumeId] = [
          resumeProposal([
            for (final id in ['a', 'b', 'c', 'd', 'e', 'f'])
              proposalChange(id, item: proposalItem(kind: 'fullName')),
          ]),
        ]
        ..items[publicResumeId]!['pendingChangeCount'] = 6,
    );
    final words = app.words;
    await app.go('$_resume/proposals');
    await tester.drag(find.byType(ListView).last, const Offset(0, -1200));
    await app.settle();
    await tester.tap(find.text(words.proposalsReject).hitTestable().first);
    await app.settle();
    expect(find.text(words.proposalsRejected(1)).hitTestable(), findsOneWidget);
    await app.stop();
  });

  testWidgets('an accept that would link a project twice says so', (
    tester,
  ) async {
    final app = await TestApp.open(
      tester,
      prepare: (app) => app.server.resumes
        ..proposals[publicResumeId] = [
          resumeProposal([proposalChange('a')]),
        ]
        ..items[publicResumeId]!['pendingChangeCount'] = 1,
    );
    final words = app.words;
    await app.go('$_resume/proposals');
    app.server.plan(
      'acceptResumeProposal',
      Reply.error(409, 'project_already_linked'),
    );
    await app.tapText(words.proposalsAccept);
    expect(find.text(words.proposalsProjectLinked), findsOneWidget);
    await app.stop();
  });

  testWidgets('Accept says why it waits, on the card', (tester) async {
    final app = await TestApp.open(
      tester,
      prepare: (app) => app.server.resumes
        ..proposals[publicResumeId] = [
          resumeProposal([proposalChange('a')]),
        ]
        ..items[publicResumeId]!['pendingChangeCount'] = 1,
    );
    final words = app.words;
    await app.go('$_resume/personal');
    app.server.plan(
      'updateResumePersonalDetails',
      Fault.serverError,
      times: 50,
    );
    await app.enter(words.fieldsPersonalFullName, 'Trần An');
    await app.wait(const Duration(seconds: 2));
    await app.go('$_resume/proposals');
    await app.reach(find.text(words.proposalsAccept));
    final reason = tester.getBottomLeft(find.text(words.proposalsBlocked));
    final accept = tester.getTopLeft(find.text(words.proposalsAccept));
    expect(accept.dy - reason.dy, inInclusiveRange(0, 40));
    await app.stop();
  });

  for (final (name, path) in [
    ('a tab', '/tracks/new'),
    ('a resume', '$_resume/publish'),
  ]) {
    testWidgets('a message leaves the bottom button free on $name', (
      tester,
    ) async {
      final app = await TestApp.open(tester);
      await app.go(path);
      final button = path == '/tracks/new'
          ? app.words.commonSave
          : app.words.publishUpdate;
      showNotice(tester.element(find.text(button)), 'Một thông báo');
      await app.wait(const Duration(milliseconds: 500));
      final message = tester.getRect(find.text('Một thông báo'));
      expect(message.bottom, lessThan(tester.getRect(find.text(button)).top));
      await app.stop();
    });
  }

  testWidgets('an entry deleted elsewhere is described as gone', (
    tester,
  ) async {
    final app = await TestApp.open(tester);
    await app.go(
      '$_resume/sections/work/entries/90000000-0000-4000-8000-000000000009',
    );
    expect(find.text(app.words.entryGoneTitle), findsOneWidget);
    expect(find.text(app.words.entryGoneBody), findsOneWidget);
    await app.stop();
  });

  testWidgets('a conflict lets the person copy the older text', (tester) async {
    final app = await TestApp.open(tester);
    final words = app.words;
    final id = _entry();
    await app.go('$_resume/sections/work/entries/$id');
    app.server.isOffline = true;
    await app.enter(words.fieldsEntryWorkJobTitle, 'Chức danh của tôi');
    await app.wait(const Duration(seconds: 2));
    app.server.resumes.editElsewhere(publicResumeId, (document) {
      asList(sectionOf(document, 'work')!['entries']).removeAt(0);
    });
    app.server.isOffline = false;
    await app.wait(const Duration(seconds: 40));
    await app.go(_resume);
    await app.tapText(words.resumeReview);
    expect(find.text(words.conflictCopyYours), findsOneWidget);
    expect(find.text(words.conflictCopyAndOpen), findsOneWidget);
    await app.tapText(words.conflictCopyAndOpen);
    expect(find.text(words.conflictCopied), findsOneWidget);
    await app.stop();
  });
}
