import 'dart:convert';

import 'package:aboutme/document/json.dart';
import 'package:crypto/crypto.dart';

import 'fake_server.dart';
import 'samples.dart';

String _token(String prefix, int number) =>
    '$prefix${number.toString().padLeft(43, '0')}';

class FakeAccount {
  final Map<String, ({String challenge, String redirect, String purpose})>
  codes = {};
  final Set<String> _access = {};
  final Set<String> _retired = {};
  String? _superseded;
  String? _unproven;
  Json capabilities = {
    'changeReview': true,
    'agentAccess': true,
    'signInToView': true,
    'githubEvidence': true,
    'tracks': true,
    'providerLogin': true,
    'providers': ['google'],
    'passwordRegistration': true,
    'passkeyEnrollment': true,
    'totpEnrollment': true,
    'nativeApp': {
      'minimumBuild': {'ios': 1, 'android': 1},
    },
  };
  String userId = accountId;
  String? _refresh;
  int _issued = 0;
  int _sessions = 1;
  bool isDeleted = false;
  bool needsReauth = false;
  int reauths = 0;
  List<Json> sessions = [];
  List<Json> agents = [];

  late final Map<String, Handler> handlers = {
    'getCapabilities': (_) => Reply.data(capabilities),
    'exchangeNativeCode': _exchange,
    'refreshNativeSession': _rotate,
    'reauthNativeSession': _reauth,
    'postAuthLogout': (_) {
      endSession();
      return const Reply(204);
    },
    'getMe': (_) => Reply.data({
      'user': {
        'id': userId,
        'name': 'Nguyễn Thị Minh Châu',
        'email': 'minh.chau@example.com',
        'avatarKey': null,
        'hasPassword': true,
      },
      'csrfToken': 'unused',
      'identities': <Object?>[],
    }),
    'deleteAccount': (_) {
      if (needsReauth) return Reply.error(403, 'reauth_required');
      isDeleted = true;
      endSession();
      return const Reply(204);
    },
    'getSessions': (_) => Reply.data(sessions),
    'deleteSessions': (_) {
      endSession();
      return const Reply(204);
    },
    'deleteSession': (call) {
      sessions = [
        for (final item in sessions)
          if (item['id'] != call.id) item,
      ];
      return const Reply(204);
    },
    'listAgentGrants': (_) => Reply.data({'grants': agents}),
    'revokeAgentGrant': (call) {
      agents = [
        for (final item in agents)
          if (item['id'] != call.path.values.single) item,
      ];
      return const Reply(204);
    },
  };

  bool admits(String? header) {
    final token = header?.replaceFirst('Bearer ', '');
    if (token != null && token == _unproven) _superseded = _unproven = null;
    return _access.contains(token);
  }

  void endSession() {
    _access.clear();
    _refresh = _superseded = _unproven = null;
  }

  void expireAccess() => _access.clear();

  String grantCode(Uri authorization) {
    final query = authorization.queryParameters;
    final code = _token('amnc_', codes.length + 1);
    codes[code] = (
      challenge: query['code_challenge']!,
      redirect: query['redirect_uri']!,
      purpose: query['purpose']!,
    );
    return code;
  }

  bool _redeems(Json body, String purpose) {
    final grant = codes.remove(body['code']);
    final verifier = body['codeVerifier']! as String;
    final challenge = base64Url
        .encode(sha256.convert(ascii.encode(verifier)).bytes)
        .replaceAll('=', '');
    return grant != null &&
        grant.purpose == purpose &&
        grant.redirect == body['redirectUri'] &&
        grant.challenge == challenge;
  }

  Reply _exchange(Call call) {
    if (!_redeems(call.body, 'sign_in')) {
      return Reply.error(400, 'native_code_invalid');
    }
    _sessions += 1;
    return issue();
  }

  Reply _reauth(Call call) {
    if (!_redeems(call.body, 'reauth')) {
      return Reply.error(400, 'native_code_invalid');
    }
    needsReauth = false;
    reauths += 1;
    return const Reply(204);
  }

  Reply _rotate(Call call) {
    final sent = call.body['refreshToken']! as String;
    if (sent != _refresh && sent != _superseded) {
      if (_retired.contains(sent)) endSession();
      return Reply.error(401, 'native_session_ended');
    }
    _access.clear();
    _retired.addAll({sent, ?_refresh});
    final reply = issue();
    _superseded = sent;
    _unproven = _accessOf(reply);
    return reply;
  }

  static String _accessOf(Reply reply) =>
      asJson(asJson(reply.json)['data'])['accessToken']! as String;

  Reply issue() {
    _issued += 1;
    final access = _token('amna_', _issued);
    final refresh = _token('amnr_', _issued);
    _access.add(access);
    _refresh = refresh;
    final now = DateTime.now().toUtc();
    return Reply.data({
      'accessToken': access,
      'accessExpiresAt': now.add(const Duration(minutes: 15)).toIso8601String(),
      'refreshToken': refresh,
      'sessionId': '50000000-0000-4000-8000-${'$_sessions'.padLeft(12, '0')}',
      'userId': userId,
      'sessionExpiresAt': now.add(const Duration(days: 90)).toIso8601String(),
    });
  }
}
