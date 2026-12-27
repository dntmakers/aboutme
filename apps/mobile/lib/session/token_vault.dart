import 'package:flutter/foundation.dart';
import 'package:flutter/services.dart';
import 'package:flutter_secure_storage/flutter_secure_storage.dart';

import 'tokens.dart';

abstract interface class TokenVault {
  Future<SessionTokens?> read();

  Future<void> write(SessionTokens tokens);

  Future<void> clear();
}

class VaultException implements Exception {
  const VaultException();
}

class KeystoreTokenVault implements TokenVault {
  const KeystoreTokenVault();

  static const String _key = 'session';

  static const MethodChannel _platform = MethodChannel(
    'vn.aboutme.app/platform',
  );

  static const FlutterSecureStorage _storage = FlutterSecureStorage(
    iOptions: IOSOptions(
      accountName: 'vn.aboutme.app.session',
      accessibility: KeychainAccessibility.unlocked_this_device,
    ),
    aOptions: AndroidOptions(storageNamespace: 'session'),
  );

  @override
  Future<SessionTokens?> read() async {
    try {
      final stored = await _storage.read(key: _key);
      return stored == null ? null : SessionTokens.decode(stored);
    } on Object {
      await clear().catchError((_) {});
      return null;
    }
  }

  @override
  Future<void> write(SessionTokens tokens) async {
    await _storage.write(key: _key, value: tokens.encode());
    await _reachDisk();
  }

  @override
  Future<void> clear() async {
    await _storage.deleteAll();
    await _reachDisk();
  }

  Future<void> _reachDisk() async {
    if (defaultTargetPlatform != TargetPlatform.android) return;
    if (await _platform.invokeMethod<bool>('commitSession') != true) {
      throw const VaultException();
    }
  }
}
