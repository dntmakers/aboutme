import 'package:flutter_secure_storage/flutter_secure_storage.dart';

import 'tokens.dart';

abstract interface class TokenVault {
  Future<SessionTokens?> read();

  Future<void> write(SessionTokens tokens);

  Future<void> clear();
}

class KeystoreTokenVault implements TokenVault {
  const KeystoreTokenVault();

  static const String _key = 'session';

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
      await clear();
      return null;
    }
  }

  @override
  Future<void> write(SessionTokens tokens) =>
      _storage.write(key: _key, value: tokens.encode());

  @override
  Future<void> clear() async {
    try {
      await _storage.deleteAll();
    } on Object {
      return;
    }
  }
}
