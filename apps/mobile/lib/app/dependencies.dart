import 'dart:async';
import 'dart:io';

import 'package:flutter/services.dart';
import 'package:http/http.dart' as http;
import 'package:package_info_plus/package_info_plus.dart';
import 'package:path_provider/path_provider.dart';

import '../api/client_info.dart';
import '../api/connection.dart';
import '../api/transport.dart';
import '../document/resume.dart';
import '../editing/runtime.dart';
import '../repositories/account_lease.dart';
import '../repositories/account_repository.dart';
import '../repositories/capability_repository.dart';
import '../repositories/connection_repository.dart';
import '../repositories/history_repository.dart';
import '../repositories/pdf_repository.dart';
import '../repositories/photo_repository.dart';
import '../repositories/project_repository.dart';
import '../repositories/proposal_repository.dart';
import '../repositories/publish_repository.dart';
import '../repositories/realtime.dart';
import '../repositories/resume_repository.dart';
import '../repositories/session_repository.dart';
import '../repositories/settings_repository.dart';
import '../repositories/track_drafts.dart';
import '../repositories/track_repository.dart';
import '../repositories/views_repository.dart';
import '../session/native_auth.dart';
import '../session/session_manager.dart';
import '../session/system_browser.dart';
import '../session/token_vault.dart';
import '../storage/app_storage.dart';
import '../storage/pdf_files.dart';
import '../storage/transient_copies.dart';
import '../ui/core/app_state.dart';
import '../ui/core/device_services.dart';
import 'config.dart';
import 'operations.dart';

const Duration backgroundAllowance = Duration(seconds: 5);

Future<ClientInfo> readClientInfo() async {
  final package = await PackageInfo.fromPlatform();
  return ClientInfo(
    version: package.version,
    build: int.tryParse(package.buildNumber) ?? 0,
    platform: Platform.isIOS ? AppPlatform.ios : AppPlatform.android,
    systemVersion: await _systemVersion(),
  );
}

Future<String> _systemVersion() async {
  const channel = MethodChannel('vn.aboutme.app/platform');
  try {
    final version = await channel.invokeMethod<String>('systemVersion');
    return version ?? 'unknown';
  } on Object {
    return 'unknown';
  }
}

Future<List<Directory>> _copyPlaces() async => [
  await getTemporaryDirectory(),
  if (Platform.isIOS) Directory.systemTemp,
];

Future<void> _forgetPicked() async => removePickedCopies(await _copyPlaces());

class AppDependencies {
  AppDependencies({
    required AppConfig config,
    required ClientInfo info,
    required this.storage,
    required TokenVault vault,
    required SystemBrowser browser,
    required http.Client client,
    required AppLanguage deviceLanguage,
    this.device = const PlatformDeviceServices(),
    EditorRuntime runtime = const SystemRuntime(),
  }) : transport = ApiTransport(
         endpoint: ServerEndpoint(config.origin),
         info: info,
         operations: shippingOperations,
         schemaVersion: resumeSchemaVersion,
         client: client,
       ),
       settings = SettingsRepository(storage, deviceLanguage: deviceLanguage) {
    final manager = SessionManager(
      vault: vault,
      marker: StoredAccountMarker(storage),
      auth: NativeAuth(
        transport: transport,
        browser: browser,
        redirect: config.redirect,
      ),
      transport: transport,
    );
    session = SessionRepository(manager: manager, storage: storage)
      ..closeData = _leave
      ..addListener(_sessionChanged);
    resumes = ResumeRepository(
      transport: transport,
      storage: storage,
      scope: _scope,
      runtime: runtime,
    );
    projects = ProjectRepository(
      transport: transport,
      storage: storage,
      scope: _scope,
      resumes: resumes,
      runtime: runtime,
    );
    proposals = ProposalRepository(transport, resumes, projects, _scope);
    realtime = Realtime(
      transport: transport,
      resumes: resumes,
      proposals: proposals,
      runtime: runtime,
    );
    connection = ConnectionRepository(transport);
    capabilities = CapabilityRepository(transport);
    accounts = AccountRepository(transport, _scope);
    publish = PublishRepository(resumes);
    history = HistoryRepository(transport, resumes, _scope);
    views = ViewsRepository(transport, _scope);
    tracks = TrackRepository(transport, _scope);
    trackDrafts = TrackDrafts(
      tracks,
      storage.trackDrafts,
      _scope,
      runtime: runtime,
    );
    photos = PhotoRepository(resumes, _scope);
    pdfs = PdfRepository(transport, PdfFiles(storage.documents), _scope);
    resumes.forgetCopies = _forgetCopies;
    state = AppState(
      info: AppInfo(
        version: info.version,
        build: info.build,
        isApple: info.platform == AppPlatform.ios,
        origin: transport.endpoint.origin,
      ),
      session: session,
      settings: settings,
      capabilities: capabilities,
      connection: connection,
      resumes: resumes,
      projects: projects,
      trackDrafts: trackDrafts,
      account: accounts,
    );
    connection.addListener(_connectionChanged);
  }

  static Future<AppDependencies> forDevice({
    required AppLanguage deviceLanguage,
  }) async => AppDependencies(
    config: AppConfig.fromEnvironment(),
    info: await readClientInfo(),
    storage: AppStorage(
      support: await getApplicationSupportDirectory(),
      temporary: await getTemporaryDirectory(),
      copies: await _copyPlaces(),
    ),
    vault: const KeystoreTokenVault(),
    device: const PlatformDeviceServices(forgetPicked: _forgetPicked),
    browser: const WebAuthBrowser(),
    client: openClient(),
    deviceLanguage: deviceLanguage,
  );

  final ApiTransport transport;
  final AppStorage storage;
  final DeviceServices device;
  final SettingsRepository settings;
  late final SessionRepository session;
  late final ResumeRepository resumes;
  late final ProjectRepository projects;
  late final ProposalRepository proposals;
  late final Realtime realtime;
  late final ConnectionRepository connection;
  late final CapabilityRepository capabilities;
  late final AccountRepository accounts;
  late final PublishRepository publish;
  late final HistoryRepository history;
  late final ViewsRepository views;
  late final TrackRepository tracks;
  late final TrackDrafts trackDrafts;
  late final PhotoRepository photos;
  late final PdfRepository pdfs;
  late final AppState state;

  final AccountScope _scope = AccountScope();
  Future<void>? _leaving;

  AccountLease? get lease => _scope.current;

  SessionStatus _known = SessionStatus.loading;
  bool _isForeground = true;
  bool _wasOffline = false;

  Future<void> start() async {
    await settings.restore();
    await session.restore();
    unawaited(capabilities.load());
  }

  Future<void> enterBackground() async {
    if (!_isForeground) return;
    _isForeground = false;
    if (session.status == SessionStatus.signedIn) {
      await Future.any([
        Future.wait([
          resumes.flushAll(),
          projects.flushAll(),
          trackDrafts.flush(),
        ]),
        Future<void>.delayed(backgroundAllowance),
      ]);
    }
    if (!_isForeground) realtime.stop();
  }

  Future<void> enterForeground() async {
    if (_isForeground) return;
    _isForeground = true;
    unawaited(capabilities.load());
    if (session.status != SessionStatus.signedIn) return;
    resumes.wake();
    projects.wake();
    trackDrafts.wake();
    if (realtime.isRunning) {
      realtime.readAgain();
    } else {
      realtime.start();
    }
  }

  void _connectionChanged() {
    final isOffline = connection.isOffline;
    if (_wasOffline && !isOffline) {
      resumes.wake();
      projects.wake();
      trackDrafts.wake();
      if (!capabilities.isKnown) unawaited(capabilities.load());
    } else if (isOffline && !_wasOffline) {
      realtime.connectAgain();
    }
    _wasOffline = isOffline;
  }

  void _sessionChanged() {
    final status = session.status;
    if (status == _known && session.accountId == _scope.current?.accountId) {
      return;
    }
    _known = status;
    switch (status) {
      case SessionStatus.loading:
        break;
      case SessionStatus.signedIn:
        unawaited(_enter(session.accountId!));
      case SessionStatus.lost:
        realtime.stop();
        resumes.loseSession();
        projects.loseSession();
      case SessionStatus.signedOut:
        break;
    }
  }

  Future<void> _enter(String account) async {
    if (_scope.current?.accountId == account) {
      await resumes.resumeSession();
      await projects.resumeSession();
      trackDrafts.wake();
    } else {
      if (_scope.current != null || _leaving != null) await _leave();
      final lease = _scope.open(account);
      state.renewHeld();
      await Future.wait([
        resumes.restore(),
        projects.restore(),
        trackDrafts.restore(),
      ]);
      if (!lease.isOpen) return;
    }
    if (_isForeground) realtime.start();
    unawaited(capabilities.load());
    unawaited(accounts.loadProfile());
  }

  Future<void> _leave() =>
      _leaving ??= _closeData().whenComplete(() => _leaving = null);

  Future<void> _forgetCopies(String resumeId) async {
    photos.forget(resumeId);
    await pdfs.forget(resumeId);
  }

  Future<void> _closeData() async {
    _scope.close();
    realtime.stop();
    accounts.clear();
    tracks.clear();
    proposals.clear();
    history.forgetRequests();
    photos.clear();
    pdfs.clear();
    state.renewHeld();
    await Future.wait([resumes.close(), projects.close(), trackDrafts.close()]);
  }

  Future<void> close() async {
    session.removeListener(_sessionChanged);
    connection.removeListener(_connectionChanged);
    await _leave();
    await connection.close();
    await session.close();
    await storage.cache.settled();
    state.dispose();
  }
}
