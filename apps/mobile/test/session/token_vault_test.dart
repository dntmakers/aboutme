import 'package:aboutme/session/token_vault.dart';
import 'package:aboutme/session/tokens.dart';
import 'package:flutter/foundation.dart';
import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';

final _tokens = SessionTokens(
  accessToken: 'amna_${'0' * 43}',
  accessExpiresAt: DateTime.utc(2026, 3),
  refreshToken: 'amnr_${'0' * 43}',
  sessionId: 's',
  userId: 'u',
  sessionExpiresAt: DateTime.utc(2026, 6),
);

void main() {
  final messenger =
      TestWidgetsFlutterBinding.ensureInitialized().defaultBinaryMessenger;
  const storage = MethodChannel('plugins.it_nomads.com/flutter_secure_storage');
  const platform = MethodChannel('vn.aboutme.app/platform');
  final calls = <String>[];
  var isWritten = true;

  setUp(() {
    calls.clear();
    isWritten = true;
    messenger
      ..setMockMethodCallHandler(storage, (call) async {
        calls.add(call.method);
        return null;
      })
      ..setMockMethodCallHandler(platform, (call) async {
        calls.add(call.method);
        return isWritten;
      });
  });

  tearDown(() {
    debugDefaultTargetPlatformOverride = null;
    messenger
      ..setMockMethodCallHandler(storage, null)
      ..setMockMethodCallHandler(platform, null);
  });

  test('a pair on Android is on disk before it counts as stored', () async {
    debugDefaultTargetPlatformOverride = TargetPlatform.android;
    await const KeystoreTokenVault().write(_tokens);
    expect(calls, ['write', 'commitSession']);
    isWritten = false;
    await expectLater(
      const KeystoreTokenVault().write(_tokens),
      throwsA(isA<VaultException>()),
    );
  });

  test('a deletion on Android is on disk before it counts', () async {
    debugDefaultTargetPlatformOverride = TargetPlatform.android;
    await const KeystoreTokenVault().clear();
    expect(calls, ['deleteAll', 'commitSession']);
    isWritten = false;
    await expectLater(
      const KeystoreTokenVault().clear(),
      throwsA(isA<VaultException>()),
    );
  });

  test('iOS stores a pair at once', () async {
    debugDefaultTargetPlatformOverride = TargetPlatform.iOS;
    await const KeystoreTokenVault().write(_tokens);
    await const KeystoreTokenVault().clear();
    expect(calls, ['write', 'deleteAll']);
  });
}
