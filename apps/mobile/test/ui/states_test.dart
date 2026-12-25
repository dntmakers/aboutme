import 'package:aboutme/l10n/generated/messages.dart';
import 'package:flutter_test/flutter_test.dart';

import '../support/fake_server.dart';
import '../support/samples.dart';
import '../support/test_app.dart';

const _resume = '/resumes/$publicResumeId';

typedef _Screen = ({String path, String operation});

const Map<String, _Screen> _remote = {
  'the resume list': (path: '/resumes', operation: 'listResumes'),
  'a resume': (path: _resume, operation: 'getResume'),
  'the versions': (
    path: '$_resume/history',
    operation: 'listResumeCheckpoints',
  ),
  'a version': (
    path: '$_resume/history/$firstCheckpointId',
    operation: 'getResumeCheckpoint',
  ),
  'proposed changes': (
    path: '$_resume/proposals',
    operation: 'listResumeProposals',
  ),
  'views': (path: '$_resume/views', operation: 'getResumeViewCounts'),
  'the projects': (path: '/projects', operation: 'listProjects'),
  'a project': (path: '/projects/$firstProjectId', operation: 'getProject'),
  'the tracks': (path: '/tracks', operation: 'listTrackEntries'),
  'a track': (path: '/tracks/$firstTrackId', operation: 'getTrackEntry'),
  'devices': (path: '/settings/devices', operation: 'getSessions'),
  'assistants': (path: '/settings/agents', operation: 'listAgentGrants'),
};

typedef _Empty = ({
  String path,
  void Function(TestApp app) prepare,
  String Function(Messages words) says,
});

final Map<String, _Empty> _nothing = {
  'the resume list': (
    path: '/resumes',
    prepare: (app) => app.server.resumes.items.clear(),
    says: (words) => words.listEmpty,
  ),
  'the versions': (
    path: '$_resume/history',
    prepare: (app) => app.server.resumes.checkpoints.clear(),
    says: (words) => words.historyEmptyTitle,
  ),
  'proposed changes': (
    path: '$_resume/proposals',
    prepare: (_) {},
    says: (words) => words.proposalsEmptyTitle,
  ),
  'the projects': (
    path: '/projects',
    prepare: (app) => app.server.library.projects.clear(),
    says: (words) => words.projectsEmpty,
  ),
  'the tracks': (
    path: '/tracks',
    prepare: (app) => app.server.library.tracks.clear(),
    says: (words) => words.tracksEmptyTitle,
  ),
  'assistants': (
    path: '/settings/agents',
    prepare: (app) => app.server.account.agents.clear(),
    says: (words) => words.agentsEmptyTitle,
  ),
};

void main() {
  group('a failed read offers Try again on', () {
    for (final MapEntry(key: name, value: screen) in _remote.entries) {
      testWidgets(name, (tester) async {
        final app = await TestApp.open(
          tester,
          prepare: (app) =>
              app.server.plan(screen.operation, Fault.serverError, times: 200),
        );
        await app.go(screen.path);
        await app.see(app.words.commonTryAgain);
        app.server.recover(screen.operation);
        await app.tapText(app.words.commonTryAgain);
        await app.until(
          () => find.text(app.words.commonTryAgain).evaluate().isEmpty,
        );
        expect(
          find.text(app.words.commonTryAgain),
          findsNothing,
          reason: app.shown,
        );
        await app.stop();
      });
    }
  });

  group('without a connection nothing breaks on', () {
    for (final MapEntry(key: name, value: screen) in _remote.entries.skip(1)) {
      testWidgets(name, (tester) async {
        final app = await TestApp.open(tester);
        app.server.isOffline = true;
        await app.go(screen.path);
        await app.wait(const Duration(seconds: 2));
        expect(tester.takeException(), isNull);
        expect(
          find.textContaining(app.words.commonOffline).evaluate().isNotEmpty ||
              find.textContaining('mạng').evaluate().isNotEmpty ||
              find.textContaining('kết nối').evaluate().isNotEmpty,
          isTrue,
          reason: app.shown,
        );
        await app.stop();
      });
    }
  });

  group('says when there is nothing on', () {
    for (final MapEntry(key: name, value: screen) in _nothing.entries) {
      testWidgets(name, (tester) async {
        final app = await TestApp.open(tester, prepare: screen.prepare);
        await app.go(screen.path);
        await app.see(screen.says(app.words));
        await app.stop();
      });
    }
  });
}
