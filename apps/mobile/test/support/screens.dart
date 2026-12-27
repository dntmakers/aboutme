import 'package:aboutme/repositories/settings_repository.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';

import 'contrast.dart';
import 'samples.dart';
import 'test_app.dart';

const _resume = '/resumes/$publicResumeId';

const Map<String, String> _screens = {
  'the resume list': '/resumes',
  'a new resume': '/resumes/new',
  'a resume': _resume,
  'its details': '$_resume/details',
  'personal details': '$_resume/personal',
  'a section': '$_resume/sections/work',
  'an entry': '$_resume/sections/work/entries/',
  'the section order': '$_resume/arrange',
  'publishing': '$_resume/publish',
  'the versions': '$_resume/history',
  'a version': '$_resume/history/$firstCheckpointId',
  'proposed changes': '$_resume/proposals',
  'views': '$_resume/views',
  'the projects': '/projects',
  'a project': '/projects/$firstProjectId',
  'the tracks': '/tracks',
  'a new track': '/tracks/new',
  'a track': '/tracks/$firstTrackId',
  'settings': '/settings',
  'devices': '/settings/devices',
  'assistants': '/settings/agents',
  'account deletion': '/settings/delete-account',
  'about': '/settings/about',
};

void checkScreens({
  required Size size,
  double scale = 1,
  AppLanguage language = AppLanguage.vi,
  AppTheme theme = AppTheme.light,
}) {
  for (final MapEntry(key: name, value: path) in _screens.entries) {
    testWidgets(name, (tester) async {
      tester.view
        ..physicalSize = size
        ..devicePixelRatio = 1;
      tester.platformDispatcher.textScaleFactorTestValue = scale;
      addTearDown(tester.view.reset);
      addTearDown(tester.platformDispatcher.clearAllTestValues);
      final semantics = tester.ensureSemantics();
      final app = TestApp.create(tester)
        ..seed()
        ..signIn()
        ..language = language;
      app.server.resumes.proposals[publicResumeId] = [
        resumeProposal([
          proposalChange(
            'a',
            claims: [
              proposalClaim('Giảm 40% thời gian xử lý', numbers: ['40%']),
              proposalClaim(
                'Terraform',
                source: {'kind': 'owner_document', 'note': 'Báo cáo 2025'},
              ),
            ],
          ),
          proposalChange('b', status: 'stale'),
        ]),
      ];
      app.server.library.proposals[firstProjectId] = [
        projectProposal(kind: 'delete'),
      ];
      await app.start(theme: theme);
      await app.go(path.endsWith('/') ? '$path${_firstEntry()}' : path);
      await app.wait(const Duration(seconds: 1));
      expect(tester.takeException(), isNull);
      expect(find.byType(Scaffold), findsWidgets);
      await expectLater(tester, meetsGuideline(androidTapTargetGuideline));
      await expectLater(tester, meetsGuideline(labeledTapTargetGuideline));
      expect(await lowContrast(tester), isEmpty);
      semantics.dispose();
      await app.stop();
    });
  }
}

String _firstEntry() {
  final content = fullDocument()['content']! as Map;
  final entries = (content['work'] as Map)['entries'] as List;
  return (entries.first as Map)['id'] as String;
}
