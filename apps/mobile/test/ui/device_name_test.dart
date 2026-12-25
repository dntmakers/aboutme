import 'package:aboutme/l10n/generated/messages.dart';
import 'package:aboutme/repositories/account_repository.dart';
import 'package:aboutme/ui/settings/device_name.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';

import '../support/samples.dart';

void main() {
  final words = lookupMessages(const Locale('en'));

  String name(String userAgent, {String client = 'web'}) => deviceName(
    words,
    SignedInDevice.fromJson(
      signedInDevice(client: client, userAgent: userAgent),
    ),
  );

  test('names a browser and its system', () {
    expect(
      name(
        'Mozilla/5.0 (Windows NT 10.0) AppleWebKit/537.36 Chrome/140.0.0.0 '
        'Safari/537.36 Edg/140.0.0.0',
      ),
      words.devicesUserAgentOn('Edge 140', 'Windows'),
    );
    expect(
      name(
        'Mozilla/5.0 (iPhone; CPU iPhone OS 18_0 like Mac OS X) '
        'AppleWebKit/605.1.15 Version/18.0 Mobile/15E148 Safari/604.1',
      ),
      words.devicesUserAgentOn('Safari 18', 'iOS'),
    );
  });

  test('names the app and its system', () {
    expect(
      name('aboutme-app/0.1.0 (1; ios; iOS 18.0)', client: 'native'),
      words.devicesApp('iOS'),
    );
    expect(name('', client: 'native'), words.devicesUnknownDevice);
  });

  test('a browser cannot name itself the app', () {
    expect(
      name('aboutme-app/0.1.0 (1; ios; iOS 18.0)'),
      words.devicesUserAgentUnknown,
    );
  });

  test('does not repeat text it does not know', () {
    expect(name('<b>x</b>'), words.devicesUserAgentUnknown);
    expect(name('Chrome/140 Windows \u202e'), words.devicesUserAgentUnknown);
    expect(name('Chrome/1 ${'a' * 5000}'), words.devicesUserAgentUnknown);
  });
}
