import 'package:aboutme/document/document_view.dart';
import 'package:aboutme/document/json.dart';
import 'package:aboutme/ui/core/chips.dart';
import 'package:aboutme/ui/entry/entry_screen.dart';
import 'package:aboutme/ui/projects/project_screen.dart';
import 'package:aboutme/ui/projects/projects_screen.dart';
import 'package:aboutme/ui/tracks/tracks_screen.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';

import '../support/fake_server.dart';
import '../support/samples.dart';
import '../support/test_app.dart';

const _project = '/projects/$firstProjectId';
const _track = '/tracks/$firstTrackId';

Json _saved(TestApp app) => app.server.library.projects[firstProjectId]!;

String? _name(TestApp app) =>
    asJson(asJson(_saved(app)['text'])['vi'])['name'] as String?;

void main() {
  testWidgets('saves a project field by itself', (tester) async {
    final app = await TestApp.open(tester);
    await app.go(_project);
    await app.enter(app.words.projectsFieldsName, 'Tên mới');
    await app.save();
    expect(_name(app), 'Tên mới');
    expect(app.server.count('replaceProject'), 1);
    await app.stop();
  });

  testWidgets('sends an offline project edit later', (tester) async {
    final app = await TestApp.open(tester);
    await app.go(_project);
    app.server.isOffline = true;
    await app.enter(app.words.projectsFieldsName, 'Tên mới');
    await app.wait(const Duration(seconds: 3));
    expect(_name(app), isNot('Tên mới'));
    app.server.isOffline = false;
    await app.wait(const Duration(seconds: 40));
    await app.until(() => _name(app) == 'Tên mới');
    expect(_name(app), 'Tên mới');
    await app.stop();
  });

  testWidgets('refuses a taken project address', (tester) async {
    final app = await TestApp.open(tester);
    final words = app.words;
    await app.go(_project);
    await app.tapText(words.projectsChangeAddress);
    await app.enter(words.projectsNewAddress, 'da-co-du-an');
    await app.tap(find.text(words.projectsChangeAddress).last);
    expect(find.text(words.projectsSlugTaken), findsOneWidget);
    await app.stop();
  });

  testWidgets('deletes a project after a confirmation', (tester) async {
    final app = await TestApp.open(tester);
    final words = app.words;
    await app.go(_project);
    await app.tapText(words.projectsDeleteProject);
    expect(app.server.library.projects, isNotEmpty);
    await app.tap(find.text(words.projectsDeleteProject).last);
    expect(app.server.library.projects, isEmpty);
    expect(find.byType(ProjectScreen), findsNothing);
    expect(find.byType(ProjectsScreen), findsOneWidget);
    await app.stop();
  });

  testWidgets('accepts a proposed project version', (tester) async {
    late Json proposed;
    final app = await TestApp.open(
      tester,
      prepare: (app) {
        proposed = copyOf({
          for (final key in const [
            'slug',
            'dates',
            'repositoryUrl',
            'demoUrl',
            'technologies',
            'defaultLanguage',
            'text',
          ])
            if (_saved(app).containsKey(key)) key: _saved(app)[key],
        });
        asJson(asJson(proposed['text'])['vi'])['name'] = 'Tên đề xuất';
        app.server.library.proposals[firstProjectId] = [
          projectProposal(proposed: proposed),
        ];
      },
    );
    await app.go(_project);
    expect(find.text(app.words.projectProposalsTitle), findsOneWidget);
    await app.tapText(app.words.proposalsAccept);
    expect(_name(app), 'Tên đề xuất');
    await app.stop();
  });

  testWidgets('saves a track with the button and keeps the draft on Back', (
    tester,
  ) async {
    final app = await TestApp.open(tester);
    final words = app.words;
    await app.go(_track);
    await app.enter(words.trackTitle, 'Tiêu đề mới');
    await tester.binding.handlePopRoute();
    await app.settle();
    expect(find.byType(TracksScreen), findsOneWidget);
    expect(find.text(words.trackDraftKept), findsOneWidget);
    expect(app.server.count('replaceTrackEntry'), 0);
    await app.tapText('Tiêu đề mới');
    expect(find.text(words.trackDraftRestored), findsOneWidget);
    await app.tapText(words.commonSave);
    expect(app.server.library.tracks[firstTrackId]!['title'], 'Tiêu đề mới');
    await app.stop();
  });

  testWidgets('discards a track draft when asked to', (tester) async {
    final app = await TestApp.open(tester);
    final words = app.words;
    await app.go(_track);
    await app.enter(words.trackTitle, 'Tiêu đề mới');
    await tester.binding.handlePopRoute();
    await app.settle();
    await app.tapText('Tiêu đề mới');
    await app.tapText(words.trackDraftDiscard);
    await app.tapText(words.trackDiscard);
    expect(find.text('Tiêu đề mới'), findsNothing);
    expect(app.storedTracks, isEmpty);
    expect(app.server.count('replaceTrackEntry'), 0);
    await app.stop();
  });

  testWidgets('a track that could not be sent is sent by itself', (
    tester,
  ) async {
    final app = await TestApp.open(tester);
    final words = app.words;
    await app.go(_track);
    await app.enter(words.trackTitle, 'Tiêu đề mới');
    app.server.plan('replaceTrackEntry', Fault.offline);
    await app.tapText(words.commonSave);
    expect(find.byType(TracksScreen), findsOneWidget);
    expect(find.text(words.tracksQueuedSaved), findsOneWidget);
    expect(find.text(words.tracksOnDevice), findsOneWidget);
    await app.wait(const Duration(seconds: 2));
    expect(find.text(words.tracksOnDevice), findsNothing);
    expect(app.server.library.tracks[firstTrackId]!['title'], 'Tiêu đề mới');
    await app.stop();
  });

  testWidgets('a track written offline waits, survives a restart and is sent', (
    tester,
  ) async {
    final app = await TestApp.open(tester);
    final words = app.words;
    await app.go('/tracks');
    app.server.isOffline = true;
    await app.wait(const Duration(seconds: 40));
    await app.tapText(words.tracksNew);
    await app.enter(words.trackTitle, 'Viết khi mất mạng');
    await app.tapText(words.commonSave);
    expect(find.text(words.tracksQueuedSaved), findsOneWidget);
    expect(find.text('Viết khi mất mạng'), findsOneWidget);
    await app.stop();
    expect(app.storedTracks, hasLength(1));

    app.server.isOffline = false;
    await app.start();
    await app.until(() => app.server.library.tracks.length == 2);
    expect(
      app.server.library.tracks.values.map((entry) => entry['title']),
      contains('Viết khi mất mạng'),
    );
    await app.until(() => app.storedTracks.isEmpty);
    expect(app.server.applied.values, everyElement(1));
    expect(app.storedTracks, isEmpty);
    await app.stop();
  });

  testWidgets('a new track being typed survives the end of the app', (
    tester,
  ) async {
    final app = await TestApp.open(tester);
    final words = app.words;
    await app.go('/tracks/new');
    await app.enter(words.trackDetails, 'Đang viết dở');
    await app.wait(const Duration(seconds: 2));
    await app.stop();
    await app.start();
    await app.go('/tracks/new');
    expect(find.text('Đang viết dở'), findsOneWidget);
    expect(find.text(words.trackDraftRestored), findsOneWidget);
    expect(app.server.count('createTrackEntry'), 0);
    await app.stop();
  });

  testWidgets('a track changed elsewhere can be copied before a reload', (
    tester,
  ) async {
    final app = await TestApp.open(tester);
    final words = app.words;
    await app.go(_track);
    await app.enter(words.trackTitle, 'Tiêu đề mới');
    app.server.library.tracks[firstTrackId]!
      ..['revision'] = '9'
      ..['title'] = 'Tiêu đề từ web';
    await app.tapText(words.commonSave);
    expect(find.text(words.trackChanged).hitTestable(), findsOneWidget);
    expect(find.text(words.conflictCopyYours), findsOneWidget);
    await app.tapText(words.trackReload);
    expect(find.text('Tiêu đề từ web'), findsWidgets);
    await app.stop();
  });

  testWidgets('a track says why it cannot be saved yet', (tester) async {
    final app = await TestApp.open(tester);
    final words = app.words;
    await app.go('/tracks/new');
    expect(find.text(words.trackNeedsTitle).hitTestable(), findsOneWidget);
    await app.enter(words.trackTitle, 'Một mục');
    expect(find.text(words.trackNeedsTitle), findsNothing);
    await app.stop();
  });

  testWidgets('a technology typed but not confirmed is saved', (tester) async {
    final app = await TestApp.open(tester);
    final words = app.words;
    await app.go(_track);
    final input = find.descendant(
      of: find.byType(ChipInput),
      matching: find.byType(EditableText),
    );
    await app.reach(input);
    await tester.ensureVisible(input);
    await tester.enterText(input, 'Terraform');
    await app.settle();
    await app.tapText(words.commonSave);
    expect(
      app.server.library.tracks[firstTrackId]!['technologies'],
      contains('Terraform'),
    );
    await app.stop();
  });

  testWidgets('a link typed without a scheme gets one', (tester) async {
    final app = await TestApp.open(tester);
    await app.go(_project);
    await app.enter(app.words.projectsRepositoryUrl, 'github.com/an/kho');
    await app.save();
    expect(_saved(app)['repositoryUrl'], 'https://github.com/an/kho');
    await app.stop();
  });

  testWidgets('removing a project language asks first', (tester) async {
    final app = await TestApp.open(
      tester,
      prepare: (app) => asJson(_saved(app)['text'])['en'] = {'name': 'Name'},
    );
    final words = app.words;
    await app.go(_project);
    await app.tapText('English');
    await app.tap(find.byTooltip(words.projectsLanguageActions('English')));
    await app.tapText(words.projectsRemoveLanguage);
    expect(
      find.text(words.projectRemoveLanguageBody('English')),
      findsOneWidget,
    );
    await app.tapText(words.commonCancel);
    await app.save();
    expect(asJson(_saved(app)['text']), contains('en'));
    await app.tap(find.byTooltip(words.projectsLanguageActions('English')));
    await app.tapText(words.projectsRemoveLanguage);
    await app.tap(find.text(words.projectsRemoveLanguage).last);
    await app.save();
    expect(asJson(_saved(app)['text']), isNot(contains('en')));
    await app.stop();
  });

  testWidgets('Back returns to the entry a project was opened from', (
    tester,
  ) async {
    late String entry;
    final app = await TestApp.open(
      tester,
      prepare: (app) {
        final document = asJson(
          app.server.resumes.items[publicResumeId]!['document'],
        );
        final linked = entriesOf(sectionOf(document, 'project')!).first;
        linked['projectId'] = firstProjectId;
        entry = linked['id']! as String;
      },
    );
    await app.go('/resumes/$publicResumeId/sections/project/entries/$entry');
    await app.tapText(app.words.fieldsProjectLinksOpenProject);
    expect(find.byType(ProjectScreen), findsOneWidget);
    await tester.binding.handlePopRoute();
    await app.settle();
    expect(find.byType(EntryScreen), findsOneWidget);
    await app.stop();
  });

  testWidgets('a new project sheet stays until its request ends', (
    tester,
  ) async {
    final app = await TestApp.open(tester);
    final words = app.words;
    await app.go('/projects');
    await app.tapText(words.projectsNewProject);
    await app.enter(words.projectsNameLabel, 'Dự án mới');
    final gate = app.server.hold('createProject');
    await app.tap(find.text(words.projectsCreate).last);
    await tester.binding.handlePopRoute();
    await tester.tapAt(const Offset(20, 20));
    await app.settle();
    expect(find.text(words.projectsShowOnResumes), findsOneWidget);
    gate.complete();
    await app.settle(24);
    expect(find.text(words.projectsShowOnResumes), findsNothing);
    expect(find.byType(ProjectScreen), findsOneWidget);
    await app.stop();
  });

  testWidgets('starts a project from a track', (tester) async {
    final app = await TestApp.open(tester);
    final words = app.words;
    await app.go('/tracks');
    final title = app.server.library.tracks[firstTrackId]!['title']! as String;
    await app.tap(find.byTooltip(words.tracksOptions(title)));
    await app.tapText(words.tracksStartProject);
    await app.tapText(words.trackToProjectCreate);
    expect(app.server.library.projects, hasLength(2));
    await app.stop();
  });

  testWidgets('without the capability there is no Tracks tab', (tester) async {
    final app = await TestApp.open(
      tester,
      prepare: (app) => app.server.account.capabilities['tracks'] = false,
    );
    expect(
      find.descendant(
        of: find.byType(NavigationBar),
        matching: find.text(app.words.tracksTitle),
      ),
      findsNothing,
    );
    await app.go('/tracks');
    expect(find.byType(TracksScreen), findsNothing);
    expect(app.server.count('listTrackEntries'), 0);
    await app.stop();
  });
}
