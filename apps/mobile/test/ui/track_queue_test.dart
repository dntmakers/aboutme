import 'package:aboutme/ui/core/chips.dart';
import 'package:aboutme/ui/tracks/tracks_screen.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';

import '../support/fake_server.dart';
import '../support/samples.dart';
import '../support/test_app.dart';

const _track = '/tracks/$firstTrackId';

Object? _title(TestApp app, [String id = firstTrackId]) =>
    app.server.library.tracks[id]!['title'];

Future<void> _back(TestApp app) async {
  await app.tester.binding.handlePopRoute();
  await app.settle();
}

Future<void> _queueOffline(TestApp app, String path, String title) async {
  await app.go(path);
  app.server.isOffline = true;
  await app.enter(app.words.trackTitle, title);
  await app.tapText(app.words.commonSave);
  expect(find.text(app.words.tracksOnDevice), findsOneWidget);
}

Future<void> _reconnect(TestApp app) async {
  app.server.isOffline = false;
  await app.wait(const Duration(minutes: 1));
}

void main() {
  testWidgets('reading a queued entry does not stop its sending', (
    tester,
  ) async {
    final app = await TestApp.open(tester);
    await _queueOffline(app, _track, 'Sửa khi mất mạng');
    await app.tapText('Sửa khi mất mạng');
    expect(find.byType(TracksScreen), findsNothing);
    await _back(app);
    expect(find.textContaining(app.words.tracksQueued), findsOneWidget);
    await _reconnect(app);
    expect(_title(app), 'Sửa khi mất mạng');
    expect(app.storedTracks, isEmpty);
    await app.stop();
  });

  testWidgets('an entry sent while it is open is no longer a draft', (
    tester,
  ) async {
    final app = await TestApp.open(tester);
    final words = app.words;
    await _queueOffline(app, _track, 'Sửa khi mất mạng');
    await app.tapText('Sửa khi mất mạng');
    expect(find.text(words.tracksQueued), findsOneWidget);
    await _reconnect(app);
    expect(_title(app), 'Sửa khi mất mạng');
    await app.until(() => find.text(words.tracksQueued).evaluate().isEmpty);
    await app.enter(words.trackTitle, 'Sửa lần nữa');
    await app.tapText(words.commonSave);
    expect(find.text(words.tracksSaved), findsOneWidget);
    expect(_title(app), 'Sửa lần nữa');
    await app.stop();
  });

  testWidgets('an edit made while the entry is sent follows its revision', (
    tester,
  ) async {
    final app = await TestApp.open(tester);
    final words = app.words;
    await _queueOffline(app, _track, 'Bản một');
    final gate = app.server.hold('replaceTrackEntry');
    app.server.isOffline = false;
    await app.until(() => app.server.count('replaceTrackEntry') == 1);
    for (
      var turn = 0;
      turn < 20 && app.server.count('replaceTrackEntry') == 0;
      turn += 1
    ) {
      await app.wait(const Duration(seconds: 2));
    }
    await app.tapText('Bản một');
    await app.enter(words.trackTitle, 'Bản hai');
    await app.wait(const Duration(seconds: 2));
    gate.complete();
    await app.settle();
    expect(_title(app), 'Bản một');
    await app.tapText(words.commonSave);
    expect(find.text(words.trackChanged), findsNothing);
    expect(_title(app), 'Bản hai');
    await app.stop();
  });

  testWidgets('a new entry that may be stored can be read and changed', (
    tester,
  ) async {
    final app = await TestApp.open(tester);
    final words = app.words;
    await app.go('/tracks/new');
    await app.enter(words.trackTitle, 'Mục mới');
    await app.enter(words.trackDetails, 'Nội dung dài');
    app.server.plan('createTrackEntry', Fault.lostResponse);
    await app.tapText(words.commonSave);
    app.server.isOffline = true;
    await app.wait(const Duration(seconds: 5));
    await app.tapText('Mục mới');
    await app.see('Nội dung dài');
    expect(find.byType(TracksScreen), findsNothing);
    await app.enter(words.trackTitle, 'Mục mới, sửa');
    await app.tapText(words.commonSave);
    await _reconnect(app);
    final titles = app.server.library.tracks.values.map(
      (item) => item['title'],
    );
    expect(titles, contains('Mục mới, sửa'));
    expect(titles, isNot(contains('Mục mới')));
    expect(titles, hasLength(2));
    expect(app.server.applied.values, everyElement(1));
    await app.until(() => app.storedTracks.isEmpty);
    expect(app.storedTracks, isEmpty);
    await app.stop();
  });

  testWidgets('an entry can be written offline from the empty list', (
    tester,
  ) async {
    final app = await TestApp.open(
      tester,
      prepare: (app) => app.server.library.tracks.clear(),
    );
    final words = app.words;
    await app.go('/tracks');
    expect(find.text(words.tracksEmptyTitle), findsOneWidget);
    app.server.isOffline = true;
    await app.wait(const Duration(seconds: 40));
    await app.tap(find.text(words.tracksNew).last);
    expect(find.byType(TracksScreen), findsNothing);
    await app.stop();
  });

  testWidgets('a technology being typed is kept when the app is left', (
    tester,
  ) async {
    final app = await TestApp.open(tester);
    await app.go('/projects/$firstProjectId');
    final input = find.descendant(
      of: find.byType(ChipInput),
      matching: find.byType(EditableText),
    );
    await app.reach(input);
    await tester.ensureVisible(input);
    await tester.enterText(input, 'Terraform');
    tester.binding.handleAppLifecycleStateChanged(AppLifecycleState.inactive);
    await app.settle();
    expect(find.byType(RemovableChip), findsWidgets);
    expect(
      app.dependencies.projects.find(firstProjectId)!.technologies,
      contains('Terraform'),
    );
    tester.binding.handleAppLifecycleStateChanged(AppLifecycleState.resumed);
    await app.stop();
  });
}
