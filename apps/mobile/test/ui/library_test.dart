import 'package:aboutme/document/json.dart';
import 'package:aboutme/ui/projects/project_screen.dart';
import 'package:aboutme/ui/projects/projects_screen.dart';
import 'package:aboutme/ui/tracks/track_screen.dart';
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

  testWidgets('saves a track with the button and asks before discarding', (
    tester,
  ) async {
    final app = await TestApp.open(tester);
    final words = app.words;
    await app.go(_track);
    await app.enter(words.trackTitle, 'Tiêu đề mới');
    await tester.binding.handlePopRoute();
    await app.settle();
    expect(find.text(words.trackDiscardTitle), findsOneWidget);
    await app.tapText(words.trackKeepEditing);
    expect(find.byType(TrackScreen), findsOneWidget);
    expect(app.server.count('replaceTrackEntry'), 0);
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
    await app.tapText(words.trackDiscard);
    expect(find.byType(TracksScreen), findsOneWidget);
    expect(app.server.count('replaceTrackEntry'), 0);
    await app.stop();
  });

  testWidgets('keeps a track draft when saving fails', (tester) async {
    final app = await TestApp.open(tester);
    final words = app.words;
    await app.go(_track);
    await app.enter(words.trackTitle, 'Tiêu đề mới');
    app.server.plan('replaceTrackEntry', Fault.offline);
    await app.tapText(words.commonSave);
    expect(find.byType(TrackScreen), findsOneWidget);
    expect(find.text('Tiêu đề mới'), findsWidgets);
    await app.wait(const Duration(seconds: 2));
    await app.tapText(words.commonSave);
    expect(app.server.library.tracks[firstTrackId]!['title'], 'Tiêu đề mới');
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
