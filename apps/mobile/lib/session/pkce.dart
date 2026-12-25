import 'dart:convert';
import 'dart:math';

import 'package:crypto/crypto.dart';

String randomToken() {
  final random = Random.secure();
  return _encode([
    for (var index = 0; index < 32; index += 1) random.nextInt(256),
  ]);
}

String challengeOf(String verifier) =>
    _encode(sha256.convert(ascii.encode(verifier)).bytes);

String _encode(List<int> bytes) => base64Url.encode(bytes).replaceAll('=', '');
