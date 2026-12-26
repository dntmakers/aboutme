import 'package:go_router/go_router.dart';
import 'package:material_ui/material_ui.dart';

import '../repositories/session_repository.dart';
import '../ui/arrange/arrange_screen.dart';
import '../ui/core/app_state.dart';
import '../ui/entry/entry_screen.dart';
import '../ui/entry/section_screen.dart';
import '../ui/history/history_screen.dart';
import '../ui/history/version_screen.dart';
import '../ui/projects/project_screen.dart';
import '../ui/projects/projects_screen.dart';
import '../ui/proposals/proposals_screen.dart';
import '../ui/publish/publish_screen.dart';
import '../ui/resume/details_screen.dart';
import '../ui/resume/personal_screen.dart';
import '../ui/resume/resume_screen.dart';
import '../ui/resume/resume_shell.dart';
import '../ui/resumes/new_resume_screen.dart';
import '../ui/resumes/resumes_screen.dart';
import '../ui/settings/about_screen.dart';
import '../ui/settings/agents_screen.dart';
import '../ui/settings/delete_account_screen.dart';
import '../ui/settings/devices_screen.dart';
import '../ui/settings/settings_screen.dart';
import '../ui/start/start_screen.dart';
import '../ui/tracks/track_screen.dart';
import '../ui/tracks/tracks_screen.dart';
import '../ui/views/views_screen.dart';
import 'app_shell.dart';

const String _launch = '/launch';
const String _start = '/start';
const String _deleted = '/account-deleted';
const String _home = '/resumes';

GoRouter appRouter(AppState state, GlobalKey<NavigatorState> rootKey) =>
    GoRouter(
      navigatorKey: rootKey,
      initialLocation: _launch,
      overridePlatformDefaultLocation: true,
      refreshListenable: state,
      redirect: (context, route) => redirectOf(state, route.uri),
      onException: (context, route, router) => router.go(_home),
      routes: [
        GoRoute(path: _launch, builder: (_, _) => const LaunchScreen()),
        GoRoute(path: _start, builder: (_, _) => const StartScreen()),
        GoRoute(
          path: _deleted,
          builder: (_, _) => const AccountDeletedScreen(),
        ),
        StatefulShellRoute.indexedStack(
          builder: (_, _, shell) => AppShell(shell: shell),
          branches: [
            StatefulShellBranch(routes: [_resumes(rootKey)]),
            StatefulShellBranch(routes: [_projects()]),
            StatefulShellBranch(routes: [_tracks()]),
            StatefulShellBranch(routes: [_settings()]),
          ],
        ),
      ],
    );

String? redirectOf(AppState state, Uri address) {
  final path = address.path;
  final segments = address.pathSegments;
  switch (state.session.status) {
    case SessionStatus.loading:
      return path == _launch ? null : _launch;
    case SessionStatus.signedOut:
      if (path == _start || path == _deleted) return null;
      return state.session.isAccountDeleted ? _deleted : _start;
    case SessionStatus.signedIn:
    case SessionStatus.lost:
      break;
  }
  if (path == _launch || path == _start || path == _deleted || path == '/') {
    return _home;
  }
  final offers = state.offers;
  if (!offers.tracks && segments.first == 'tracks') return _home;
  if (!offers.agentAccess && path == '/settings/agents') return '/settings';
  if (!offers.changeReview &&
      segments.length == 3 &&
      segments.first == 'resumes' &&
      segments.last == 'proposals') {
    return '/resumes/${segments[1]}';
  }
  return null;
}

RouteBase _resumes(GlobalKey<NavigatorState> rootKey) => GoRoute(
  path: _home,
  builder: (_, _) => const ResumesScreen(),
  routes: [
    GoRoute(path: 'new', builder: (_, _) => const NewResumeScreen()),
    ShellRoute(
      parentNavigatorKey: rootKey,
      builder: (_, route, child) =>
          ResumeShell(resumeId: route.pathParameters['id']!, child: child),
      routes: [
        GoRoute(
          path: ':id',
          builder: (_, _) => const ResumeHome(),
          routes: [
            GoRoute(path: 'details', builder: (_, _) => const DetailsScreen()),
            GoRoute(
              path: 'personal',
              builder: (_, _) => const PersonalScreen(),
            ),
            GoRoute(
              path: 'sections/:key',
              builder: (_, route) =>
                  SectionScreen(sectionKey: route.pathParameters['key']!),
              routes: [
                GoRoute(
                  path: 'entries/:entryId',
                  builder: (_, route) => EntryScreen(
                    sectionKey: route.pathParameters['key']!,
                    entryId: route.pathParameters['entryId']!,
                  ),
                ),
              ],
            ),
            GoRoute(path: 'arrange', builder: (_, _) => const ArrangeScreen()),
            GoRoute(path: 'publish', builder: (_, _) => const PublishScreen()),
            GoRoute(
              path: 'history',
              builder: (_, _) => const HistoryScreen(),
              routes: [
                GoRoute(
                  path: ':checkpointId',
                  builder: (_, route) => VersionScreen(
                    checkpointId: route.pathParameters['checkpointId']!,
                  ),
                ),
              ],
            ),
            GoRoute(
              path: 'proposals',
              builder: (_, _) => const ProposalsScreen(),
            ),
            GoRoute(path: 'views', builder: (_, _) => const ViewsScreen()),
          ],
        ),
      ],
    ),
  ],
);

RouteBase _projects() => GoRoute(
  path: '/projects',
  builder: (_, _) => const ProjectsScreen(),
  routes: [
    GoRoute(
      path: ':id',
      builder: (_, route) =>
          ProjectScreen(projectId: route.pathParameters['id']!),
    ),
  ],
);

RouteBase _tracks() => GoRoute(
  path: '/tracks',
  builder: (_, route) =>
      TracksScreen(projectId: route.uri.queryParameters['project']),
  routes: [
    GoRoute(path: 'new', builder: (_, _) => const TrackScreen()),
    GoRoute(
      path: ':id',
      builder: (_, route) => TrackScreen(entryId: route.pathParameters['id']),
    ),
  ],
);

RouteBase _settings() => GoRoute(
  path: '/settings',
  builder: (_, _) => const SettingsScreen(),
  routes: [
    GoRoute(path: 'devices', builder: (_, _) => const DevicesScreen()),
    GoRoute(path: 'agents', builder: (_, _) => const AgentsScreen()),
    GoRoute(
      path: 'delete-account',
      builder: (_, _) => const DeleteAccountScreen(),
    ),
    GoRoute(path: 'about', builder: (_, _) => const AboutScreen()),
  ],
);
