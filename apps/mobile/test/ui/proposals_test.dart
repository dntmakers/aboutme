import 'package:aboutme/document/document_view.dart';
import 'package:flutter_test/flutter_test.dart';

import '../support/fake_server.dart';
import '../support/samples.dart';
import '../support/test_app.dart';

const _path = '/resumes/$publicResumeId/proposals';

Future<TestApp> _open(
  WidgetTester tester,
  List<Map<String, Object?>> changes,
) => TestApp.open(
  tester,
  prepare: (app) => app.server.resumes
    ..proposals[publicResumeId] = [resumeProposal(changes)]
    ..items[publicResumeId]!['pendingChangeCount'] = changes.length,
);

final _style = proposalItem(
  kind: 'customization',
  current: {'colors': 'old'},
  proposed: {'colors': 'new'},
);

void main() {
  testWidgets('accepts a change with the revision that was reviewed', (
    tester,
  ) async {
    final app = await _open(tester, [proposalChange('a')]);
    final words = app.words;
    final revision = app.server.resumes.items[publicResumeId]!['revision'];
    await app.go(_path);
    expect(find.textContaining('Trợ lý viết'), findsWidgets);
    expect(app.server.count('acceptResumeProposal'), 0);
    await app.tapText(words.proposalsAccept);
    final sent = app.server.of('acceptResumeProposal').single;
    expect('${sent.revision}', revision);
    expect(sent.body['changes'], [
      {'id': 'a', 'sequence': 1},
    ]);
    expect(
      personalOf(app.saved().document)['headline'],
      'Kiến trúc sư hệ thống',
    );
    await app.stop();
  });

  testWidgets('rejects a change and leaves the resume as it is', (
    tester,
  ) async {
    final app = await _open(tester, [proposalChange('a')]);
    final before = app.server.resumes.items[publicResumeId]!['revision'];
    await app.go(_path);
    await app.tapText(app.words.proposalsReject);
    expect(app.server.count('rejectResumeProposal'), 1);
    expect(app.server.resumes.items[publicResumeId]!['revision'], before);
    await app.stop();
  });

  testWidgets('never accepts a change it cannot show', (tester) async {
    final app = await _open(tester, [proposalChange('a', item: _style)]);
    final words = app.words;
    await app.go(_path);
    expect(find.text(words.proposalsAccept), findsNothing);
    expect(find.text(words.proposalsReject), findsOneWidget);
    await app.tapText(words.proposalsReviewOnWeb);
    expect('${app.device.opened.single}', startsWith('https://aboutme.vn/'));
    await app.stop();
  });

  testWidgets('accept all skips what it cannot show and says so', (
    tester,
  ) async {
    final app = await _open(tester, [
      proposalChange('a'),
      proposalChange('b', item: proposalItem(proposed: 'Chuyên gia')),
      proposalChange('c', item: _style),
    ]);
    final words = app.words;
    await app.go(_path);
    await app.tapText(words.proposalsAcceptAll);
    expect(find.text(words.proposalsAcceptAllOnWeb(1)), findsOneWidget);
    await app.tap(find.text(words.proposalsAcceptAll).last);
    final sent = [
      for (final call in app.server.of('acceptResumeProposal'))
        ...(call.body['changes']! as List).map((item) => (item as Map)['id']),
    ];
    expect(sent, ['a', 'b']);
    await app.stop();
  });

  testWidgets('names the source of new content, or says there is none', (
    tester,
  ) async {
    final app = await _open(tester, [
      proposalChange(
        'a',
        claims: [
          proposalClaim(
            'Terraform',
            source: {'kind': 'owner_document', 'note': 'Báo cáo\u202e 2025'},
          ),
          proposalClaim('Dẫn dắt nhóm', source: {'kind': 'owner_statement'}),
          proposalClaim('Giảm 40% thời gian', numbers: ['40%']),
          for (var index = 0; index < 4; index += 1)
            proposalClaim('Dòng $index'),
        ],
      ),
      proposalChange('b'),
    ]);
    final words = app.words;
    await app.go(_path);
    await app.see(words.proposalsNewContent);
    await app.see('Giảm 40% thời gian');
    expect(find.text(words.proposalsNoSource), findsNWidgets(5));
    expect(find.text('Terraform'), findsNothing);
    await app.tapText(words.proposalsMoreClaims(2));
    for (final source in [
      words.proposalsSourceDocument('\u2068Báo cáo 2025\u2069'),
      words.proposalsSourceOwner,
    ]) {
      await app.see('${words.proposalsSourceLabel}: $source');
    }
    await app.tapText(words.proposalsAcceptAll);
    expect(find.text(words.proposalsAcceptAllUnsourced(1)), findsOneWidget);
    await app.stop();
  });

  testWidgets('a change edited meanwhile is not accepted unseen', (
    tester,
  ) async {
    final app = await _open(tester, [proposalChange('a')]);
    final words = app.words;
    await app.go(_path);
    app.server.resumes.proposals[publicResumeId] = [
      resumeProposal([proposalChange('a', sequence: 2)]),
    ];
    await app.tapText(words.proposalsAccept);
    expect(find.text(words.proposalsChanged), findsOneWidget);
    expect(
      personalOf(app.saved().document)['headline'],
      isNot('Kiến trúc sư hệ thống'),
    );
    await app.stop();
  });

  testWidgets('a change joined to another since is shown again, not decided', (
    tester,
  ) async {
    final app = await _open(tester, [proposalChange('a')]);
    final words = app.words;
    await app.go(_path);
    app.server.resumes.proposals[publicResumeId] = [
      resumeProposal([
        proposalChange('joined', item: proposalItem(proposed: 'Giám đốc')),
      ]),
    ];
    await app.tapText(words.proposalsAccept);
    expect(find.text(words.proposalsChanged), findsOneWidget);
    expect(find.text(words.proposalsUpdatedTag), findsOneWidget);
    expect(find.text(words.proposalsGone), findsNothing);
    await app.tapText(words.proposalsAccept);
    expect(app.server.of('acceptResumeProposal').last.body['changes'], [
      {'id': 'joined', 'sequence': 1},
    ]);
    await app.stop();
  });

  testWidgets('a change that is gone says so', (tester) async {
    final app = await _open(tester, [
      proposalChange('a'),
      proposalChange('b', item: proposalItem(kind: 'fullName')),
    ]);
    final words = app.words;
    await app.go(_path);
    app.server.resumes.proposals[publicResumeId] = [
      resumeProposal([
        proposalChange('b', item: proposalItem(kind: 'fullName')),
      ]),
    ];
    await app.tap(find.text(words.proposalsAccept).first);
    await app.see(words.proposalsGone);
    expect(find.text(words.proposalsChanged), findsNothing);
    await app.stop();
  });

  testWidgets('a joined change that fell apart is stale under its members', (
    tester,
  ) async {
    final app = await _open(tester, [proposalChange('joined')]);
    final words = app.words;
    await app.go(_path);
    app.server
      ..plan('acceptResumeProposal', Reply.error(409, 'proposal_stale'))
      ..resumes.proposals[publicResumeId] = [
        resumeProposal([proposalChange('a', status: 'stale')]),
      ];
    await app.tapText(words.proposalsAccept);
    expect(find.text(words.proposalsStaleNow), findsOneWidget);
    expect(find.text(words.proposalsDismiss), findsOneWidget);
    await app.stop();
  });

  testWidgets('a change the server cannot read can only be dismissed', (
    tester,
  ) async {
    const target = {
      'section': {'key': 'work', 'sectionType': 'work', 'displayName': ''},
      'entry': {'id': '60000000-0000-4000-8000-000000000001', 'label': ''},
    };
    final unread = proposalChange('a', status: 'stale')
      ..['items'] = [
        for (final kind in ['section', 'entryOrder', 'details', 'photoCrop'])
          proposalItem(
            kind: kind,
            target: target,
            current: null,
            proposed: null,
          ),
        proposalItem(
          kind: 'structure',
          current: {'main': <Object?>[], 'sidebar': <Object?>[]},
          proposed: {'main': <Object?>[], 'sidebar': <Object?>[]},
        ),
        for (final (field, value) in [
          ('description', 7),
          ('dates', 'soon'),
          ('salary', true),
        ])
          proposalItem(
            kind: 'entryField',
            key: 'entry:$field',
            target: {...target, 'field': field},
            current: null,
            proposed: value,
          ),
      ];
    final app = await _open(tester, [unread]);
    final words = app.words;
    await app.go(_path);
    expect(find.text(words.proposalsAccept), findsNothing);
    expect(find.text(words.proposalsReject), findsNothing);
    await app.tapText(words.proposalsStaleShow);
    await app.see(words.proposalsOnWebPart);
    expect(tester.takeException(), isNull);
    await app.tapText(words.proposalsDismiss);
    expect(app.server.count('rejectResumeProposal'), 1);
    await app.stop();
  });

  testWidgets('without the capability the screen is not reachable', (
    tester,
  ) async {
    final app = await TestApp.open(
      tester,
      prepare: (app) => app.server.account.capabilities['changeReview'] = false,
    );
    await app.go(_path);
    expect(app.server.count('listResumeProposals'), 0);
    expect(find.text(app.words.editorProposals), findsNothing);
    await app.stop();
  });
}
