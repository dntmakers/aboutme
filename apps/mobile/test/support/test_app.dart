import 'dart:async';
import 'dart:io';

import 'package:aboutme/api/client_info.dart';
import 'package:aboutme/app/app.dart';
import 'package:aboutme/app/app_shell.dart';
import 'package:aboutme/app/config.dart';
import 'package:aboutme/app/dependencies.dart';
import 'package:aboutme/document/ids.dart';
import 'package:aboutme/document/resume.dart';
import 'package:aboutme/editing/runtime.dart';
import 'package:aboutme/l10n/generated/messages.dart';
import 'package:aboutme/repositories/settings_repository.dart';
import 'package:aboutme/session/tokens.dart';
import 'package:aboutme/storage/app_storage.dart';
import 'package:aboutme/ui/core/fields.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:go_router/go_router.dart';
import 'package:material_ui/material_ui.dart';

import 'disk.dart';
import 'fake_server.dart';
import 'memory.dart';
import 'samples.dart';

class _TestRuntime implements EditorRuntime {
  const _TestRuntime(this._binding);

  final WidgetsBinding _binding;

  @override
  DateTime now() {
    final binding = _binding;
    return binding is TestWidgetsFlutterBinding
        ? binding.clock.now().toUtc()
        : DateTime.now().toUtc();
  }

  @override
  String uuid() => newUuid();

  @override
  Cancel after(Duration wait, void Function() action) =>
      Timer(wait, action).cancel;
}

class TestApp {
  TestApp._(this.tester, this.root);

  factory TestApp.create(WidgetTester tester) {
    final root = Directory.systemTemp.createTempSync('aboutme-app');
    addTearDown(() {
      if (root.existsSync()) root.deleteSync(recursive: true);
    });
    return TestApp._(tester, root);
  }

  static Future<TestApp> open(
    WidgetTester tester, {
    void Function(TestApp app)? prepare,
  }) async {
    tester.view
      ..physicalSize = const Size(390, 844)
      ..devicePixelRatio = 1;
    addTearDown(tester.view.reset);
    final app = TestApp.create(tester)
      ..seed()
      ..signIn();
    prepare?.call(app);
    await app.start();
    return app;
  }

  final WidgetTester tester;
  final Directory root;
  final FakeServer server = FakeServer();
  final MemoryVault vault = MemoryVault();
  final FakeDevice device = FakeDevice();
  late final FakeBrowser browser = FakeBrowser(server);
  late AppDependencies dependencies;
  AppLanguage language = AppLanguage.vi;

  Messages get words => lookupMessages(Locale(language.name));

  AppStorage get storage => AppStorage(
    support: Directory('${root.path}/support'),
    temporary: Directory('${root.path}/temporary'),
  );

  void seed() {
    server.resumes
      ..add(resumeJson())
      ..add(
        resumeJson(
          id: draftResumeId,
          title: 'CV tiếng Anh',
          lng: 'en',
          live: false,
          slug: null,
          document: minimalDocument(),
        ),
      );
    server.library.projects[firstProjectId] = projectJson();
    server.library.tracks[firstTrackId] = trackJson(projectId: firstProjectId);
    server.account
      ..agents = [agentGrant()]
      ..sessions = [
        signedInDevice(),
        signedInDevice(
          id: '50000000-0000-4000-8000-000000000002',
          isCurrent: false,
          client: 'web',
          userAgent:
              'Mozilla/5.0 (Windows NT 10.0) AppleWebKit/537.36 '
              'Chrome/140.0.0.0 Safari/537.36',
        ),
      ];
    server.resumes.checkpoints[publicResumeId] = [checkpoint()];
  }

  void signIn() {
    final data = server.account.issue().json! as Map<String, Object?>;
    vault.tokens = SessionTokens.fromResponse(data, const {}, DateTime.now());
    File('${root.path}/support/aboutme/installed')
      ..createSync(recursive: true)
      ..writeAsStringSync('1');
    File('${root.path}/support/aboutme/account').writeAsStringSync(accountId);
  }

  Future<void> start({AppTheme theme = AppTheme.system}) async {
    dependencies = AppDependencies(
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
      deviceLanguage: language,
      device: device,
      runtime: _TestRuntime(tester.binding),
    );
    if (theme != AppTheme.system) {
      await _real(() => dependencies.settings.setTheme(theme));
    }
    await tester.pumpWidget(
      AboutmeApp(key: UniqueKey(), dependencies: dependencies),
    );
    await settle();
    await until(() => find.byType(LaunchScreen).evaluate().isEmpty);
  }

  Future<void> stop() async {
    await tester.pumpWidget(const SizedBox.shrink());
    var isClosed = false;
    unawaited(dependencies.close().then((_) => isClosed = true));
    for (var turn = 0; turn < 60 && !isClosed; turn += 1) {
      await wait(const Duration(seconds: 1));
    }
    expect(isClosed, isTrue, reason: 'the app did not close');
    await tester.pump(const Duration(minutes: 5));
  }

  Future<void> _real(Future<void> Function() action) async {
    if (tester.binding is LiveTestWidgetsFlutterBinding) return action();
    await tester.runAsync(action);
  }

  Future<void> settle([int turns = 12]) async {
    for (var turn = 0; turn < turns; turn += 1) {
      for (var step = 0; step < 5; step += 1) {
        await _real(() => diskTurn(root));
        await tester.idle();
      }
      await tester.pump(const Duration(milliseconds: 60));
    }
  }

  Future<void> until(bool Function() isTrue, {int turns = 60}) async {
    for (var turn = 0; turn < turns && !isTrue(); turn += 1) {
      await settle(3);
    }
  }

  String get shown => [
    for (final widget in tester.allWidgets)
      if (widget case Text(:final String data)) data,
  ].join(' | ');

  Future<void> wait(Duration time) async {
    await tester.pump(time);
    await settle();
  }

  Future<void> save() async {
    await wait(const Duration(milliseconds: 1100));
    await until(
      () =>
          dependencies.resumes.unsent.isEmpty &&
          dependencies.projects.unsent.isEmpty,
    );
  }

  Future<void> reach(Finder finder) async {
    await until(() => finder.evaluate().isNotEmpty, turns: 10);
    final views = find.byElementPredicate((element) {
      final widget = element.widget;
      return widget is Scrollable &&
          widget.axis == Axis.vertical &&
          element.findAncestorWidgetOfExactType<EditableText>() == null;
    });
    for (final step in const [Offset(0, -200), Offset(0, 200)]) {
      for (var turn = 0; turn < 30; turn += 1) {
        final shown = views.evaluate();
        if (finder.evaluate().isNotEmpty || shown.isEmpty) return;
        final tallest = shown.reduce(
          (best, next) => next.size!.height >= best.size!.height ? next : best,
        );
        await tester.drag(
          find.byElementPredicate((element) => element == tallest),
          step,
          warnIfMissed: false,
        );
        await tester.pump(const Duration(milliseconds: 300));
      }
    }
  }

  Future<void> tap(Finder finder) async {
    await reach(finder);
    expect(finder, findsWidgets, reason: shown);
    final target = finder.first;
    await tester.ensureVisible(target);
    await tester.pump(const Duration(milliseconds: 300));
    await tester.tap(target);
    await settle();
  }

  Future<void> see(String text) async {
    await reach(find.text(text));
    expect(find.text(text), findsWidgets, reason: shown);
  }

  Future<void> tapText(String text) => tap(find.text(text));

  Future<void> enter(String label, String value) async {
    final field = fieldOf(label);
    await reach(field);
    expect(field, findsOneWidget, reason: shown);
    await tester.ensureVisible(field);
    await tester.pump(const Duration(milliseconds: 300));
    await tester.enterText(field, value);
    await tester.pump();
    FocusManager.instance.primaryFocus?.unfocus();
    await tester.pump();
  }

  Finder fieldOf(String label) => find.descendant(
    of: find.byWidgetPredicate(
      (widget) => widget is CommitField && widget.label == label,
    ),
    matching: find.byType(EditableText),
  );

  Future<void> go(String path) async {
    final element = tester.element(find.byType(Scaffold).last);
    GoRouter.of(element).go(path);
    await settle();
  }

  List<String> get storedJournals {
    final folder = Directory('${root.path}/support/aboutme/journals');
    return folder.existsSync()
        ? [for (final file in folder.listSync()) file.path]
        : const [];
  }

  List<String> get storedTracks {
    final folder = Directory('${root.path}/support/aboutme/track-drafts');
    return folder.existsSync()
        ? [for (final file in folder.listSync()) file.path]
        : const [];
  }

  List<String> get storedPersonalFiles => [
    for (final entry in root.listSync(recursive: true))
      if (entry is File &&
          !entry.path.endsWith('/settings.json') &&
          !entry.path.endsWith('/installed'))
        entry.path,
  ];

  AcceptedResume saved([String id = publicResumeId]) =>
      AcceptedResume.fromJson(copyOf(server.resumes.items[id]!));
}
