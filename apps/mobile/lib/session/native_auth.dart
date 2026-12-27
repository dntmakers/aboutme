import '../api/client_info.dart';
import '../api/error.dart';
import '../api/operation.dart';
import '../api/request.dart';
import '../api/transport.dart';
import 'pkce.dart';
import 'system_browser.dart';
import 'tokens.dart';

const String nativeClientId = 'vn.aboutme.app';
const String _endedCode = 'native_session_ended';

enum AuthPurpose {
  signIn('sign_in'),
  reauth('reauth');

  const AuthPurpose(this.wire);

  final String wire;
}

class AuthorizationGrant {
  const AuthorizationGrant({required this.code, required this.verifier});

  final String code;
  final String verifier;
}

enum AuthProblem { cancelled, offline, unavailable, busy, refused, failed }

class AuthException implements Exception {
  const AuthException(
    this.problem, {
    this.retryAfter,
    this.isUncertain = false,
  });

  final AuthProblem problem;
  final Duration? retryAfter;
  final bool isUncertain;
}

class SessionEndedException implements Exception {
  const SessionEndedException();
}

class NativeAuth {
  NativeAuth({
    required this._transport,
    required this._browser,
    required this.redirect,
    this._now = DateTime.now,
  });

  final Uri redirect;
  final ApiTransport _transport;
  final SystemBrowser _browser;
  final DateTime Function() _now;

  ServerEndpoint get _endpoint => _transport.endpoint;

  Future<AuthorizationGrant> authorize(
    AuthPurpose purpose, {
    required String language,
  }) async {
    final verifier = randomToken();
    final state = randomToken();
    final address = _endpoint
        .web('/authorize/app')
        .replace(
          queryParameters: {
            'client_id': nativeClientId,
            'redirect_uri': redirect.toString(),
            'response_type': 'code',
            'code_challenge': challengeOf(verifier),
            'code_challenge_method': 'S256',
            'state': state,
            'platform': _transport.info.platform.name,
            'purpose': purpose.wire,
            'lang': language,
          },
        );
    final Uri answer;
    try {
      answer = await _browser.authorize(address, callback: redirect);
    } on BrowserCancelled {
      throw const AuthException(AuthProblem.cancelled);
    } on BrowserFailed {
      throw const AuthException(AuthProblem.failed);
    }
    return AuthorizationGrant(
      code: _codeFrom(answer, state),
      verifier: verifier,
    );
  }

  Future<SessionTokens> exchange(AuthorizationGrant grant) async {
    final response = await _send(
      ApiRequest.json(ApiOperation.exchangeNativeCode, body: _codeBody(grant)),
    );
    if (response.isSuccess) return _tokens(response);
    throw _problemOf(ApiFailure.of(response));
  }

  Future<void> confirm(AuthorizationGrant grant) async {
    final response = await _send(
      ApiRequest.json(ApiOperation.reauthNativeSession, body: _codeBody(grant)),
    );
    if (response.isSuccess) return;
    throw _problemOf(ApiFailure.of(response));
  }

  Future<SessionTokens> refresh(String refreshToken) async {
    final response = await _send(
      ApiRequest.json(
        ApiOperation.refreshNativeSession,
        body: {'clientId': nativeClientId, 'refreshToken': refreshToken},
      ),
    );
    if (response.isSuccess) return _tokens(response);
    final failure = ApiFailure.of(response);
    if (failure.status == 401 && failure.code == _endedCode) {
      throw const SessionEndedException();
    }
    throw _problemOf(failure);
  }

  Map<String, Object?> _codeBody(AuthorizationGrant grant) => {
    'clientId': nativeClientId,
    'code': grant.code,
    'codeVerifier': grant.verifier,
    'redirectUri': redirect.toString(),
  };

  Future<ApiResponse> _send(ApiRequest request) async {
    try {
      return await _transport.send(request);
    } on ApiTransportException catch (error) {
      final wait = error.retryAfter;
      throw wait == null
          ? const AuthException(AuthProblem.offline, isUncertain: true)
          : AuthException(AuthProblem.busy, retryAfter: wait);
    } on NoSessionException {
      throw const SessionEndedException();
    }
  }

  SessionTokens _tokens(ApiResponse response) {
    try {
      return SessionTokens.fromResponse(
        response.json,
        response.headers,
        _now(),
      );
    } on Object {
      throw const AuthException(AuthProblem.failed);
    }
  }

  AuthException _problemOf(ApiFailure failure) {
    if (failure.isBusy) {
      return AuthException(AuthProblem.busy, retryAfter: failure.retryAfter);
    }
    return AuthException(switch (failure) {
      ApiFailure(status: 404) => AuthProblem.unavailable,
      ApiFailure(code: 'native_code_invalid') => AuthProblem.refused,
      _ => AuthProblem.failed,
    }, isUncertain: failure.status >= 500);
  }

  String _codeFrom(Uri answer, String state) {
    if (!_isCallback(answer)) throw const AuthException(AuthProblem.failed);
    final values = answer.queryParametersAll;
    if (_single(values, 'state') != state ||
        _single(values, 'iss') != _endpoint.origin.toString()) {
      throw const AuthException(AuthProblem.failed);
    }
    final error = _single(values, 'error');
    if (error != null) {
      throw AuthException(
        error == 'access_denied' ? AuthProblem.cancelled : AuthProblem.failed,
      );
    }
    final code = _single(values, 'code');
    if (code == null || !code.startsWith('amnc_')) {
      throw const AuthException(AuthProblem.failed);
    }
    return code;
  }

  bool _isCallback(Uri answer) =>
      answer.scheme == redirect.scheme &&
      answer.host == redirect.host &&
      answer.path == redirect.path &&
      answer.port == redirect.port;

  String? _single(Map<String, List<String>> values, String name) {
    final found = values[name];
    return found == null || found.length != 1 ? null : found.single;
  }
}
