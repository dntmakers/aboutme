import 'package:flutter/foundation.dart';

class AppConfig {
  const AppConfig({required this.origin, required this.redirect});

  factory AppConfig.fromEnvironment() => AppConfig(
    origin: const String.fromEnvironment(
      'ABOUTME_ORIGIN',
      defaultValue: 'https://aboutme.vn',
    ),
    redirect: Uri.parse(
      kDebugMode
          ? 'vn.aboutme.app.dev:/oauth/native/callback'
          : 'https://aboutme.vn/oauth/native/callback',
    ),
  );

  final String origin;
  final Uri redirect;
}
