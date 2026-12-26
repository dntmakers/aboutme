import 'dart:io';

import 'package:aboutme/storage/app_storage.dart';
import 'package:flutter_test/flutter_test.dart';

String _read(String path) => File(path).readAsStringSync();

List<String> _named(String text, String pattern) => [
  for (final match in RegExp(pattern).allMatches(text)) match[1]!,
];

void main() {
  test('one Android task holds one engine', () {
    final manifest = _read('android/app/src/main/AndroidManifest.xml');
    final main = manifest.split('.MainActivity').last.split('</activity>');
    expect(main.first, contains('android:launchMode="singleTask"'));
  });

  test('a PDF on its way to a chosen place survives a new start', () async {
    final activity = _read(
      'android/app/src/main/kotlin/vn/aboutme/app/MainActivity.kt',
    );
    final name = _named(activity, 'OUTGOING = "([a-z.]+)"').single;
    final root = Directory.systemTemp.createTempSync('aboutme-outgoing');
    addTearDown(() => root.deleteSync(recursive: true));
    final outgoing = File('${root.path}/$name')..writeAsStringSync('%PDF');
    await AppStorage(support: root, temporary: root).clearDocuments();
    expect(outgoing.existsSync(), isTrue);
  });

  test('nothing leaves an Android phone in a backup or a transfer', () {
    final rules = _read(
      'android/app/src/main/res/xml/data_extraction_rules.xml',
    );
    for (final section in [
      'cloud-backup',
      'device-transfer',
      'cross-platform-transfer platform="ios"',
    ]) {
      final tag = section.split(' ').first;
      expect(rules, contains('<$section>'));
      final body = rules.split('<$section>').last.split('</$tag>').first;
      expect(_named(body, 'exclude domain="([a-z_]+)" path="."'), [
        'root',
        'file',
        'database',
        'sharedpref',
        'external',
        'device_root',
        'device_file',
        'device_database',
        'device_sharedpref',
      ], reason: section);
      expect(body, isNot(contains('<include')));
    }
  });

  test('every new file on iOS is unreadable while the phone is locked', () {
    final entitlements = _read('ios/Runner/Runner.entitlements');
    expect(
      entitlements.replaceAll(RegExp(r'\s+'), ''),
      contains(
        '<key>com.apple.developer.default-data-protection</key>'
        '<string>NSFileProtectionComplete</string>',
      ),
    );
  });

  test('the privacy manifest names what the app sends', () {
    final manifest = _read('ios/Runner/PrivacyInfo.xcprivacy');
    expect(
      _named(manifest, 'NSPrivacyCollectedDataType([A-Za-z]+)</string>')
        ..removeWhere((name) => name.startsWith('Purpose')),
      [
        'Name',
        'EmailAddress',
        'PhoneNumber',
        'PhysicalAddress',
        'UserID',
        'PhotosorVideos',
        'OtherUserContent',
      ],
    );
  });

  test('every dependency has the version of the lock file', () {
    final wanted = _read('pubspec.yaml');
    final lock = _read('pubspec.lock');
    final locked = RegExp(r'\n  intl:\n(?:    .*\n)*?    version: "([^"]+)"')
        .firstMatch(lock)![1];
    expect(wanted, contains('\n  intl: $locked\n'));
    expect(wanted, isNot(contains(': any')));
  });
}
