import 'dart:ui';

import 'package:aboutme/repositories/settings_repository.dart';

import '../support/screens.dart';

void main() => checkScreens(
  size: const Size(320, 568),
  scale: 2,
  language: AppLanguage.en,
  theme: AppTheme.dark,
);
