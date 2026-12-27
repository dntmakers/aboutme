import '../storage/app_storage.dart';
import 'observable.dart';

enum AppLanguage { vi, en }

enum AppTheme { system, light, dark }

AppLanguage languageFrom(Iterable<String> preferred) {
  for (final code in preferred) {
    final language = AppLanguage.values.asNameMap()[code.toLowerCase()];
    if (language != null) return language;
  }
  return AppLanguage.vi;
}

class SettingsRepository extends Observable {
  SettingsRepository(this._storage, {required AppLanguage deviceLanguage})
    : _language = deviceLanguage;

  final AppStorage _storage;
  AppLanguage _language;
  AppTheme _theme = AppTheme.system;

  AppLanguage get language => _language;

  AppTheme get theme => _theme;

  Future<void> restore() async {
    final stored = await _storage.readSettings();
    _language = AppLanguage.values.asNameMap()[stored['language']] ?? _language;
    _theme = AppTheme.values.asNameMap()[stored['theme']] ?? _theme;
    notify();
  }

  Future<void> setLanguage(AppLanguage language) {
    _language = language;
    return _save();
  }

  Future<void> setTheme(AppTheme theme) {
    _theme = theme;
    return _save();
  }

  Future<void> _save() async {
    notify();
    await _storage.writeSettings({
      'language': _language.name,
      'theme': _theme.name,
    });
  }
}
