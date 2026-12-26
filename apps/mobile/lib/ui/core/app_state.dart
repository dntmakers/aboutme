import '../../repositories/account_repository.dart';
import '../../repositories/capability_repository.dart';
import '../../repositories/connection_repository.dart';
import '../../repositories/project_repository.dart';
import '../../repositories/resume_repository.dart';
import '../../repositories/session_repository.dart';
import '../../repositories/settings_repository.dart';
import '../../repositories/track_drafts.dart';
import 'held_inputs.dart';
import 'view_model.dart';

class AppInfo {
  const AppInfo({
    required this.version,
    required this.build,
    required this.isApple,
    required this.origin,
  });

  final String version;
  final int build;
  final bool isApple;
  final Uri origin;

  Uri web(String path) => origin.resolve(path);

  String publicLink(String slug) => '${origin.host}/$slug';

  Uri publicAddress(String slug) => origin.resolve('/$slug');
}

class KeptWork {
  const KeptWork({this.resumes = 0, this.projects = 0, this.tracks = 0});

  final int resumes;
  final int projects;
  final int tracks;

  bool get isEmpty => resumes == 0 && projects == 0 && tracks == 0;
}

class AppState extends ViewModel {
  AppState({
    required this.info,
    required this.session,
    required this.settings,
    required this.capabilities,
    required this.connection,
    required this.resumes,
    required this.projects,
    required this.trackDrafts,
    required this.account,
  }) {
    for (final source in [session, settings, capabilities, connection]) {
      watch(source);
    }
    resumes.addListener(_resumesChanged);
  }

  final AppInfo info;
  final SessionRepository session;
  final SettingsRepository settings;
  final CapabilityRepository capabilities;
  final ConnectionRepository connection;
  final ResumeRepository resumes;
  final ProjectRepository projects;
  final TrackDrafts trackDrafts;
  final AccountRepository account;
  HeldInputs _held = HeldInputs();
  bool _wasUnsupported = false;
  bool? _wasSignedOutOffline;

  HeldInputs get held => _held;

  void renewHeld() => _held = HeldInputs();

  bool get isOffline => connection.isOffline;

  Capabilities get offers => capabilities.current;

  AppLanguage get language => settings.language;

  bool get needsUpdate => capabilities.needsUpdate || resumes.isUnsupported;

  bool? get signedOutOffline => _wasSignedOutOffline;

  int get unsentCount =>
      resumes.unsent.length + projects.unsent.length + trackDrafts.all.length;

  String get unsentText => [
    resumes.allUnsentText,
    projects.allUnsentText,
    trackDrafts.allText,
  ].where((text) => text.isNotEmpty).join('\n\n');

  Future<KeptWork> keptWork() async => KeptWork(
    resumes: (await resumes.keptIds()).length,
    projects: (await projects.keptIds()).length,
    tracks: (await trackDrafts.keptIds()).length,
  );

  Future<void> signOut() async {
    final reached = await session.signOut();
    _wasSignedOutOffline = !reached;
    changed();
  }

  void clearSignedOut() {
    _wasSignedOutOffline = null;
    changed();
  }

  void _resumesChanged() {
    if (resumes.isUnsupported == _wasUnsupported) return;
    _wasUnsupported = resumes.isUnsupported;
    changed();
  }

  @override
  void dispose() {
    resumes.removeListener(_resumesChanged);
    super.dispose();
  }
}
