import 'dart:convert';
import 'dart:io';

const Duration accessTokenLife = Duration(minutes: 15);
const Duration refreshAhead = Duration(minutes: 1);

final RegExp _access = RegExp(r'^amna_[A-Za-z0-9_-]{43}$');
final RegExp _refresh = RegExp(r'^amnr_[A-Za-z0-9_-]{43}$');

class SessionTokens {
  const SessionTokens({
    required this.accessToken,
    required this.accessExpiresAt,
    required this.refreshToken,
    required this.sessionId,
    required this.userId,
    required this.sessionExpiresAt,
  });

  factory SessionTokens.fromResponse(
    Object? body,
    Map<String, String> headers,
    DateTime now,
  ) {
    if (body is! Map || body['data'] is! Map) {
      throw const FormatException('unexpected token response');
    }
    final data = body['data'] as Map;
    final tokens = SessionTokens._read(data);
    final served = _httpDate(headers['date']);
    var life = accessTokenLife;
    if (served != null) {
      final left = tokens.accessExpiresAt.difference(served);
      if (left < life) life = left.isNegative ? Duration.zero : left;
    }
    return SessionTokens(
      accessToken: tokens.accessToken,
      accessExpiresAt: now.add(life),
      refreshToken: tokens.refreshToken,
      sessionId: tokens.sessionId,
      userId: tokens.userId,
      sessionExpiresAt: tokens.sessionExpiresAt,
    );
  }

  factory SessionTokens.decode(String stored) =>
      SessionTokens._read(jsonDecode(stored) as Map);

  factory SessionTokens._read(Map<Object?, Object?> value) {
    final tokens = SessionTokens(
      accessToken: value['accessToken']! as String,
      accessExpiresAt: DateTime.parse(value['accessExpiresAt']! as String),
      refreshToken: value['refreshToken']! as String,
      sessionId: value['sessionId']! as String,
      userId: value['userId']! as String,
      sessionExpiresAt: DateTime.parse(value['sessionExpiresAt']! as String),
    );
    if (!_access.hasMatch(tokens.accessToken) ||
        !_refresh.hasMatch(tokens.refreshToken)) {
      throw const FormatException('unexpected token shape');
    }
    return tokens;
  }

  final String accessToken;
  final DateTime accessExpiresAt;
  final String refreshToken;
  final String sessionId;
  final String userId;
  final DateTime sessionExpiresAt;

  bool isFresh(DateTime now) =>
      accessExpiresAt.difference(now) > refreshAhead &&
      accessExpiresAt.difference(now) <= accessTokenLife;

  String encode() => jsonEncode({
    'accessToken': accessToken,
    'accessExpiresAt': accessExpiresAt.toUtc().toIso8601String(),
    'refreshToken': refreshToken,
    'sessionId': sessionId,
    'userId': userId,
    'sessionExpiresAt': sessionExpiresAt.toUtc().toIso8601String(),
  });

  @override
  String toString() => 'SessionTokens';
}

DateTime? _httpDate(String? value) {
  if (value == null) return null;
  try {
    return HttpDate.parse(value);
  } on Object {
    return null;
  }
}
