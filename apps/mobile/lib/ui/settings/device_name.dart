import '../../l10n/generated/messages.dart';
import '../../repositories/account_repository.dart';

const int _longestUserAgent = 4096;

final RegExp _outsideAscii = RegExp(r'[^\x00-\x7f]');
final RegExp _app = RegExp(r'^aboutme-app/[^ ]+ \([^;]*; (ios|android);');

const List<(String, String)> _browsers = [
  (r'Edg/(\d+)', 'Edge'),
  (r'HeadlessChrome/(\d+)', 'Chrome'),
  (r'Chrome/(\d+)', 'Chrome'),
  (r'Firefox/(\d+)', 'Firefox'),
];

const List<(String, String)> _systems = [
  ('Windows', 'Windows'),
  ('Android', 'Android'),
  ('iPhone', 'iOS'),
  ('iPad', 'iOS'),
  ('Mac OS X', 'Mac OS X'),
  ('Linux', 'Linux'),
];

String deviceName(Messages messages, SignedInDevice device) {
  final userAgent = device.userAgent;
  if (device.isApp) {
    final platform = _app.firstMatch(userAgent)?.group(1);
    return platform == null
        ? messages.devicesUnknownDevice
        : messages.devicesApp(platform == 'ios' ? 'iOS' : 'Android');
  }
  if (userAgent.isEmpty ||
      userAgent.length > _longestUserAgent ||
      _outsideAscii.hasMatch(userAgent)) {
    return messages.devicesUserAgentUnknown;
  }
  final browser = _browserOf(userAgent);
  if (browser == null) return messages.devicesUserAgentUnknown;
  for (final (mark, name) in _systems) {
    if (userAgent.contains(mark)) {
      return messages.devicesUserAgentOn(browser, name);
    }
  }
  return browser;
}

String? _browserOf(String userAgent) {
  for (final (pattern, name) in _browsers) {
    final major = RegExp(pattern).firstMatch(userAgent)?.group(1);
    if (major != null) return '$name $major';
  }
  if (!userAgent.contains('Safari/')) return null;
  final major = RegExp(r'Version/(\d+)').firstMatch(userAgent)?.group(1);
  return major == null ? null : 'Safari $major';
}
