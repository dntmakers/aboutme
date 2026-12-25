import 'dart:async';

import 'package:flutter/services.dart';
import 'package:flutter_quill/flutter_quill.dart' as quill;
import 'package:go_router/go_router.dart';
import 'package:material_ui/material_ui.dart';
import 'package:provider/provider.dart';

import '../l10n/generated/messages.dart';
import '../repositories/account_lease.dart';
import '../repositories/session_repository.dart';
import '../repositories/settings_repository.dart';
import '../ui/core/app_state.dart';
import '../ui/core/device_services.dart';
import '../ui/core/theme.dart';
import '../ui/start/session_cover.dart';
import '../ui/start/update_screen.dart';
import 'dependencies.dart';
import 'router.dart';

const double _maxTextScale = 2;

enum _Cover { session, update }

class AboutmeApp extends StatefulWidget {
  const AboutmeApp({required this.dependencies, super.key});

  final AppDependencies dependencies;

  @override
  State<AboutmeApp> createState() => _AboutmeAppState();
}

class _AboutmeAppState extends State<AboutmeApp> {
  GlobalKey<NavigatorState> _rootKey = GlobalKey<NavigatorState>();
  late GoRouter _router = appRouter(_state, _rootKey);
  AccountLease? _shown;
  late final AppLifecycleListener _lifecycle;
  _Cover? _cover;
  Route<void>? _coverRoute;

  AppDependencies get _dependencies => widget.dependencies;

  AppState get _state => _dependencies.state;

  @override
  void initState() {
    super.initState();
    _lifecycle = AppLifecycleListener(
      onHide: () => unawaited(_dependencies.enterBackground()),
      onPause: () => unawaited(_dependencies.enterBackground()),
      onShow: () => unawaited(_dependencies.enterForeground()),
      onResume: () => unawaited(_dependencies.enterForeground()),
    );
    _state.addListener(_stateChanged);
    unawaited(_dependencies.start());
  }

  @override
  void dispose() {
    _state.removeListener(_stateChanged);
    _lifecycle.dispose();
    _router.dispose();
    super.dispose();
  }

  void _stateChanged() {
    final lease = _dependencies.lease;
    if (lease != null &&
        lease != _shown &&
        _state.session.status == SessionStatus.signedIn) {
      if (_shown != null) _startOver();
      _shown = lease;
    }
    _placeCover();
  }

  void _startOver() {
    final last = _router;
    setState(() {
      _rootKey = GlobalKey<NavigatorState>();
      _router = appRouter(_state, _rootKey);
      _cover = null;
      _coverRoute = null;
    });
    WidgetsBinding.instance.addPostFrameCallback((_) => last.dispose());
  }

  void _placeCover() {
    final wanted = _state.needsUpdate
        ? _Cover.update
        : _state.session.status == SessionStatus.lost
        ? _Cover.session
        : null;
    if (wanted == _cover) return;
    _cover = wanted;
    WidgetsBinding.instance
      ..addPostFrameCallback((_) => _showCover())
      ..ensureVisualUpdate();
  }

  void _showCover() {
    final navigator = _rootKey.currentState;
    if (navigator == null) return;
    final shown = _coverRoute;
    _coverRoute = null;
    if (shown != null && shown.isActive) navigator.removeRoute(shown);
    final cover = _cover;
    if (cover == null) return;
    final route = PageRouteBuilder<void>(
      pageBuilder: (_, _, _) => PopScope(
        canPop: false,
        onPopInvokedWithResult: (_, _) => unawaited(SystemNavigator.pop()),
        child: switch (cover) {
          _Cover.session => const SessionCover(),
          _Cover.update => const UpdateScreen(),
        },
      ),
      transitionDuration: Duration.zero,
      reverseTransitionDuration: Duration.zero,
    );
    _coverRoute = route;
    unawaited(navigator.push(route));
  }

  @override
  Widget build(BuildContext context) {
    final deps = _dependencies;
    return MultiProvider(
      providers: [
        ChangeNotifierProvider<AppState>.value(value: _state),
        Provider<DeviceServices>.value(value: deps.device),
        Provider.value(value: deps.resumes),
        Provider.value(value: deps.projects),
        Provider.value(value: deps.proposals),
        Provider.value(value: deps.accounts),
        Provider.value(value: deps.publish),
        Provider.value(value: deps.history),
        Provider.value(value: deps.views),
        Provider.value(value: deps.tracks),
        Provider.value(value: deps.trackDrafts),
        Provider.value(value: deps.photos),
        Provider.value(value: deps.pdfs),
      ],
      child: Builder(builder: _app),
    );
  }

  Widget _app(BuildContext context) {
    final (language, theme) = context.select<AppState, (AppLanguage, AppTheme)>(
      (state) => (state.language, state.settings.theme),
    );
    final bold = MediaQuery.boldTextOf(context);
    return MaterialApp.router(
      debugShowCheckedModeBanner: false,
      routerConfig: _router,
      onGenerateTitle: (context) => 'aboutme',
      theme: aboutmeTheme(Brightness.light, bold: bold),
      darkTheme: aboutmeTheme(Brightness.dark, bold: bold),
      themeMode: switch (theme) {
        AppTheme.system => ThemeMode.system,
        AppTheme.light => ThemeMode.light,
        AppTheme.dark => ThemeMode.dark,
      },
      locale: Locale(language.name),
      supportedLocales: Messages.supportedLocales,
      localizationsDelegates: const [
        ...Messages.localizationsDelegates,
        quill.FlutterQuillLocalizations.delegate,
      ],
      builder: (context, child) {
        final isDark = Theme.of(context).brightness == Brightness.dark;
        return AnnotatedRegion<SystemUiOverlayStyle>(
          value: isDark
              ? SystemUiOverlayStyle.light
              : SystemUiOverlayStyle.dark,
          child: MediaQuery.withClampedTextScaling(
            maxScaleFactor: _maxTextScale,
            // ignore: deprecated_member_use
            child: MaterialUiCompatibilityBridge(child: child!),
          ),
        );
      },
    );
  }
}
