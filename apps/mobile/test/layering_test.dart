import 'dart:io';

import 'package:flutter_test/flutter_test.dart';

const Map<String, Set<String>> _mayImport = {
  'document': {'document'},
  'editing': {'editing', 'document'},
  'storage': {'storage'},
  'api': {'api'},
  'session': {'session', 'api'},
  'repositories': {
    'repositories',
    'editing',
    'document',
    'api',
    'storage',
    'session',
  },
  'ui': {'ui', 'repositories', 'document', 'editing', 'l10n'},
};

const Set<String> _refusedPackages = {
  'webview_flutter',
  'flutter_inappwebview',
  'firebase_core',
  'firebase_analytics',
  'firebase_crashlytics',
  'firebase_messaging',
  'sentry',
  'sentry_flutter',
  'mixpanel_flutter',
  'amplitude_flutter',
  'posthog_flutter',
  'appsflyer_sdk',
  'google_mobile_ads',
  'device_info_plus',
  'advertising_id',
};

Iterable<File> _sources(String directory) =>
    Directory(directory)
        .listSync(recursive: true)
        .whereType<File>()
        .where((file) => file.path.endsWith('.dart'));

void main() {
  for (final MapEntry(key: layer, value: allowed) in _mayImport.entries) {
    test('$layer imports only the layers below it', () {
      final here = Directory('lib').absolute.uri;
      for (final file in _sources('lib/$layer')) {
        final lines = file.readAsLinesSync();
        for (final line in lines) {
          final target = RegExp("^(?:import|export) '([^']+)'")
              .firstMatch(line)
              ?.group(1);
          if (target == null || target.contains(':')) continue;
          final path = file.absolute.uri.resolve(target).path;
          final other = path.substring(here.path.length).split('/').first;
          expect(allowed, contains(other), reason: '${file.path}: $line');
        }
      }
    });
  }

  test('the engine needs no Flutter', () {
    for (final layer in ['document', 'editing', 'api', 'storage']) {
      for (final file in _sources('lib/$layer')) {
        expect(
          file.readAsStringSync(),
          isNot(contains('package:flutter')),
          reason: file.path,
        );
      }
    }
  });

  test('nothing is printed or logged', () {
    final output = RegExp(r'\b(print|debugPrint|log)\(');
    for (final file in _sources('lib')) {
      expect(
        output.hasMatch(file.readAsStringSync()),
        isFalse,
        reason: file.path,
      );
    }
  });

  test('no package measures people or shows web pages', () {
    final lock = File('pubspec.lock').readAsStringSync();
    final packages = RegExp(
      r'^  ([a-z0-9_]+):$',
      multiLine: true,
    ).allMatches(lock).map((match) => match[1]!).toSet();
    expect(packages, contains('go_router'));
    expect(packages.intersection(_refusedPackages), isEmpty);
  });
}
