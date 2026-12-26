import 'dart:io';

import 'package:aboutme/api/client_info.dart';
import 'package:aboutme/app/config.dart';
import 'package:aboutme/app/dependencies.dart';
import 'package:aboutme/document/json.dart';
import 'package:aboutme/repositories/settings_repository.dart';
import 'package:aboutme/storage/app_storage.dart';
import 'package:flutter_test/flutter_test.dart';

import 'disk.dart';
import 'fake_runtime.dart';
import 'fake_server.dart';
import 'memory.dart';
import 'samples.dart';

const String otherResumeId = '20000000-0000-4000-8000-000000000009';

class TestAccounts {
  factory TestAccounts() => TestAccounts._(FakeServer())..seed();

  TestAccounts._(this.server) {
    addTearDown(() async {
      await app.close();
      if (root.existsSync()) root.deleteSync(recursive: true);
    });
  }

  factory TestAccounts.killed(TestAccounts last) {
    final next = TestAccounts._(last.server)..vault.tokens = last.vault.tokens;
    _copy(last.root, next.root);
    return next;
  }

  static void _copy(Directory from, Directory to) {
    try {
      to.createSync(recursive: true);
      for (final entry in from.listSync()) {
        final path =
            '${to.path}/${entry.uri.pathSegments.lastWhere((part) => part.isNotEmpty)}';
        switch (entry) {
          case Directory():
            _copy(entry, Directory(path));
          case File():
            File(path).writeAsBytesSync(entry.readAsBytesSync());
        }
      }
    } on PathNotFoundException {
      return;
    }
  }

  void seed() {
    server.resumes.add(resumeJson());
    server.library.projects[firstProjectId] = projectJson();
    server.library.tracks[firstTrackId] = trackJson(projectId: firstProjectId);
  }

  final Directory root = Directory.systemTemp.createTempSync('aboutme-two');
  final FakeServer server;
  final MemoryVault vault = MemoryVault();
  late final FakeBrowser browser = FakeBrowser(server);
  FakeRuntime clock = FakeRuntime();
  late AppDependencies app = _build();

  AppStorage get storage => AppStorage(
    support: Directory('${root.path}/support'),
    temporary: Directory('${root.path}/temporary'),
  );

  AppDependencies _build() => AppDependencies(
    config: AppConfig(
      origin: 'https://aboutme.vn',
      redirect: Uri.parse('https://aboutme.vn/oauth/native/callback'),
    ),
    info: const ClientInfo(
      version: '0.1.0',
      build: 1,
      platform: AppPlatform.android,
      systemVersion: 'Android 15',
    ),
    storage: storage,
    vault: vault,
    browser: browser,
    client: server,
    deviceLanguage: AppLanguage.vi,
    device: FakeDevice(),
    runtime: clock,
  );

  Future<void> signIn() async {
    await app.start();
    await app.session.signIn(language: 'vi');
    await pass();
  }

  Future<void> restart() async {
    await app.close();
    clock = FakeRuntime.after(clock);
    app = _build();
  }

  void becomeOther() {
    server.account.userId = otherAccountId;
    server.resumes.items
      ..clear()
      ..[otherResumeId] = resumeJson(id: otherResumeId, title: 'CV khác');
    server.library
      ..projects.clear()
      ..tracks.clear();
  }

  Future<void> pass([Duration time = Duration.zero]) async {
    for (var turn = 0; turn < 6; turn += 1) {
      await diskTurn(root);
      await idle();
    }
    if (time > Duration.zero) {
      await clock.pass(time);
      await pass();
    }
  }

  bool get isMarkedToLeave =>
      File('${root.path}/support/aboutme/signed-out').existsSync();

  Json get resume => server.resumes.items[publicResumeId]!;

  List<String> get files => [
    for (final entry in root.listSync(recursive: true))
      if (entry is File &&
          !entry.path.endsWith('/settings.json') &&
          !entry.path.endsWith('/installed') &&
          !entry.path.endsWith('/account'))
        entry.path.substring(root.path.length),
  ];
}
