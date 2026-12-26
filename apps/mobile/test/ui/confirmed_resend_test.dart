import 'package:aboutme/document/json.dart';
import 'package:aboutme/repositories/session_repository.dart';
import 'package:aboutme/ui/core/sheets.dart';
import 'package:aboutme/ui/start/session_cover.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';

import '../support/fake_server.dart';
import '../support/samples.dart';
import '../support/test_app.dart';

const _public = '/resumes/$publicResumeId';
const _project = '/projects/$firstProjectId';

Future<void> _confirmWhile(TestApp app, void Function() change) async {
  final gate = app.server.hold('reauthNativeSession');
  await app.tapText(app.words.reauthContinue);
  change();
  app.dependencies.realtime.readAgain();
  await app.wait(const Duration(seconds: 2));
  gate.complete();
  await app.settle(24);
}

void _editResume(TestApp app) =>
    app.server.resumes.editElsewhere(publicResumeId, (document) {
      asJson(document['personalDetails'])['headline'] = 'Sửa ở nơi khác';
    });

Future<void> _editProject(TestApp app) async {
  final project = app.server.library.projects[firstProjectId]!;
  project['revision'] = '${int.parse(project['revision']! as String) + 1}';
  asJson(asJson(project['text'])['vi'])['name'] = 'Sửa ở nơi khác';
  await app.dependencies.projects.load();
}

void _refuse(TestApp app, String operation) =>
    app.server.plan(operation, Reply.error(403, 'reauth_required'));

void main() {
  void expectPinned(TestApp app, String operation) {
    final sent = app.server.of(operation).toList();
    expect(sent, hasLength(2), reason: app.shown);
    expect(sent.last.revision, sent.first.revision);
    expect(sent.last.bytes, sent.first.bytes);
    expect(
      sent.last.headers['idempotency-key'],
      sent.first.headers['idempotency-key'],
    );
  }

  testWidgets('a resume changed meanwhile is not published over', (
    tester,
  ) async {
    final app = await TestApp.open(tester);
    final words = app.words;
    await app.go('$_public/publish');
    await app.enter(words.publishSlug, 'dia-chi-moi');
    _refuse(app, 'publishResume');
    await app.tapText(words.publishUpdate);
    await app.tapText(words.publishAddressConfirm);
    await _confirmWhile(app, () => _editResume(app));
    expectPinned(app, 'publishResume');
    expect(
      app.server.resumes.items[publicResumeId]!['slug'],
      isNot('dia-chi-moi'),
    );
    await app.see(words.publishStale);
    await app.stop();
  });

  testWidgets('a resume changed meanwhile is not deleted', (tester) async {
    final app = await TestApp.open(tester);
    final words = app.words;
    await app.go(_public);
    await app.tap(find.byTooltip(words.commonMore).last);
    await app.tapText(words.listDeleteTitle);
    await tester.enterText(find.byType(EditableText).last, 'DELETE');
    await tester.pump();
    _refuse(app, 'deleteResume');
    await app.tap(find.text(words.listDeleteTitle).last);
    await _confirmWhile(app, () => _editResume(app));
    expectPinned(app, 'deleteResume');
    await app.stop();
  });

  testWidgets('a project changed meanwhile is not renamed over', (
    tester,
  ) async {
    final app = await TestApp.open(tester);
    final words = app.words;
    app.server.library.needsReauth = true;
    await app.go(_project);
    await app.tapText(words.projectsChangeAddress);
    await tester.enterText(find.byType(EditableText).last, 'dia-chi-moi');
    await tester.pump();
    await app.tap(find.text(words.projectsChangeAddress).last);
    app.server.library.needsReauth = false;
    await _confirmWhile(app, () => _editProject(app).ignore());
    expectPinned(app, 'replaceProject');
    final project = app.server.library.projects[firstProjectId]!;
    expect(project['slug'], isNot('dia-chi-moi'));
    expect(find.text(words.trackAddProjectChanged), findsOneWidget);
    await app.stop();
  });

  testWidgets('a project changed meanwhile is not deleted', (tester) async {
    final app = await TestApp.open(tester);
    final words = app.words;
    app.server.library.needsReauth = true;
    await app.go(_project);
    await app.tapText(words.projectsDeleteProject);
    await app.tap(find.text(words.projectsDeleteProject).last);
    app.server.library.needsReauth = false;
    await _confirmWhile(app, () => _editProject(app).ignore());
    expectPinned(app, 'deleteProject');
    expect(app.server.library.projects, contains(firstProjectId));
    expect(find.text(words.trackAddProjectChanged), findsOneWidget);
    await app.stop();
  });

  testWidgets('a proposal is not accepted over a changed project', (
    tester,
  ) async {
    final app = await TestApp.open(
      tester,
      prepare: (app) => app.server.library.proposals[firstProjectId] = [
        projectProposal(
          proposed:
              {...withoutKey(projectJson(), 'evidence'), 'slug': 'dia-chi-moi'}
                ..removeWhere(
                  (key, _) => const {
                    'id',
                    'revision',
                    'linkedResumeIds',
                    'createdAt',
                    'updatedAt',
                  }.contains(key),
                ),
        ),
      ],
    );
    await app.go(_project);
    _refuse(app, 'acceptProjectProposal');
    await app.tapText(app.words.proposalsAccept);
    await _confirmWhile(app, () => _editProject(app).ignore());
    expectPinned(app, 'acceptProjectProposal');
    expect(
      app.server.library.projects[firstProjectId]!['slug'],
      isNot('dia-chi-moi'),
    );
    await app.stop();
  });

  testWidgets('a later press is a new request', (tester) async {
    final app = await TestApp.open(tester);
    final words = app.words;
    await app.go('$_public/publish');
    await app.enter(words.publishSlug, 'dia-chi-moi');
    _refuse(app, 'publishResume');
    await app.tapText(words.publishUpdate);
    await app.tapText(words.publishAddressConfirm);
    await app.tapText(words.commonCancel);
    _editResume(app);
    await app.wait(const Duration(seconds: 2));
    await app.tapText(words.publishUpdate);
    await app.tapText(words.publishAddressConfirm);
    expect(app.server.resumes.items[publicResumeId]!['slug'], 'dia-chi-moi');
    await app.stop();
  });

  testWidgets('a dialog can be closed after the session came back', (
    tester,
  ) async {
    final app = await TestApp.open(tester);
    final words = app.words;
    await app.go(_project);
    await app.tapText(words.projectsDeleteProject);
    app.server.account.endSession();
    await app.tap(find.text(words.projectsDeleteProject).last);
    await app.until(() => find.byType(SessionCover).evaluate().isNotEmpty);
    await app.tapText(words.startSignIn);
    await app.until(
      () => app.dependencies.session.status == SessionStatus.signedIn,
    );
    await app.settle();
    expect(find.byType(DialogFrame), findsOneWidget);
    await app.tap(find.text(words.commonCancel).last);
    expect(find.byType(DialogFrame), findsNothing);
    await app.stop();
  });
}
