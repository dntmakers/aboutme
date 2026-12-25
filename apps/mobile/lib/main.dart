import 'package:flutter/foundation.dart';
import 'package:flutter/services.dart';
import 'package:flutter/widgets.dart';

import 'app/app.dart';
import 'app/dependencies.dart';
import 'repositories/settings_repository.dart';

Stream<LicenseEntry> fontLicences() async* {
  for (final (font, path) in const [
    ('Plus Jakarta Sans', 'assets/fonts/plus-jakarta-sans/OFL.txt'),
    ('Be Vietnam Pro', 'assets/fonts/be-vietnam-pro/OFL.txt'),
  ]) {
    yield LicenseEntryWithLineBreaks([font], await rootBundle.loadString(path));
  }
}

Future<void> main() async {
  WidgetsFlutterBinding.ensureInitialized();
  LicenseRegistry.addLicense(fontLicences);
  final dependencies = await AppDependencies.forDevice(
    deviceLanguage: languageFrom([
      for (final locale in PlatformDispatcher.instance.locales)
        locale.languageCode,
    ]),
  );
  runApp(AboutmeApp(dependencies: dependencies));
}
