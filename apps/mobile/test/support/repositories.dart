import 'dart:io';

import 'package:aboutme/api/client_info.dart';
import 'package:aboutme/api/transport.dart';
import 'package:aboutme/document/resume.dart';
import 'package:aboutme/repositories/account_lease.dart';
import 'package:aboutme/repositories/project_repository.dart';
import 'package:aboutme/repositories/proposal_repository.dart';
import 'package:aboutme/repositories/realtime.dart';
import 'package:aboutme/repositories/resume_repository.dart';
import 'package:aboutme/storage/app_storage.dart';
import 'package:flutter_test/flutter_test.dart';

import 'disk.dart';
import 'fake_runtime.dart';
import 'fake_server.dart';
import 'operations.dart';
import 'samples.dart';

class _Tokens implements TokenSource {
  const _Tokens(this._token);

  final String _token;

  @override
  Future<SessionToken?> accessToken() async =>
      SessionToken(value: _token, sessionId: 'one');

  @override
  Future<SessionToken?> tokenAfterRefusal(SessionToken refused) async => null;
}

class TestRepositories {
  TestRepositories() {
    addTearDown(() {
      if (root.existsSync()) root.deleteSync(recursive: true);
    });
    server.resumes.add(resumeJson());
    server.library.projects[firstProjectId] = projectJson();
    server.account.issue();
    final token = 'amna_${'1'.padLeft(43, '0')}';
    transport.tokens = _Tokens(token);
    resumes = newResumes();
    projects = ProjectRepository(
      transport: transport,
      storage: storage,
      scope: scope,
      resumes: resumes,
      runtime: clock,
    );
    proposals = ProposalRepository(transport, resumes, projects, scope);
    realtime = Realtime(
      transport: transport,
      resumes: resumes,
      proposals: proposals,
      runtime: clock,
    );
  }

  final Directory root = Directory.systemTemp.createTempSync('aboutme-repo');
  final AccountScope scope = AccountScope()..open(accountId);
  final FakeServer server = FakeServer();
  final FakeRuntime clock = FakeRuntime();
  late final AppStorage storage = AppStorage(
    support: Directory('${root.path}/support'),
    temporary: Directory('${root.path}/temporary'),
  );
  late final ApiTransport transport = ApiTransport(
    endpoint: ServerEndpoint('https://aboutme.vn'),
    info: const ClientInfo(
      version: '0.1.0',
      build: 1,
      platform: AppPlatform.ios,
      systemVersion: 'iOS 18.0',
    ),
    operations: testOperations,
    schemaVersion: resumeSchemaVersion,
    client: server,
  );
  late final ResumeRepository resumes;
  late final ProjectRepository projects;
  late final ProposalRepository proposals;
  late final Realtime realtime;

  ResumeRepository newResumes() => ResumeRepository(
    transport: transport,
    storage: storage,
    scope: scope,
    runtime: clock,
  );

  Future<void> pass([Duration time = Duration.zero]) async {
    for (var turn = 0; turn < 5; turn += 1) {
      await diskTurn(root);
      await idle();
    }
    if (time > Duration.zero) {
      await clock.pass(time);
      await pass();
    }
  }
}
