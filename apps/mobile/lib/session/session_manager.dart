import 'dart:async';

import '../api/operation.dart';
import '../api/request.dart';
import '../api/transport.dart';
import 'native_auth.dart';
import 'token_vault.dart';
import 'tokens.dart';

sealed class SessionState {
  const SessionState();
}

class SessionLoading extends SessionState {
  const SessionLoading();
}

class SignedOut extends SessionState {
  const SignedOut();
}

class SignedIn extends SessionState {
  const SignedIn(this.accountId);

  final String accountId;
}

class SessionLost extends SessionState {
  const SessionLost(this.accountId);

  final String accountId;
}

abstract interface class AccountMarker {
  Future<String?> read();

  Future<void> write(String accountId);

  Future<void> clear();
}

class SignInResult {
  const SignInResult({required this.accountId, required this.earlierAccountId});

  final String accountId;
  final String? earlierAccountId;

  bool get isOtherAccount =>
      earlierAccountId != null && earlierAccountId != accountId;
}

class SessionManager implements TokenSource {
  SessionManager({
    required this._vault,
    required this._marker,
    required this._auth,
    required this._transport,
    this._now = DateTime.now,
  }) {
    _transport.tokens = this;
  }

  final TokenVault _vault;
  final AccountMarker _marker;
  final NativeAuth _auth;
  final ApiTransport _transport;
  final DateTime Function() _now;
  final StreamController<SessionState> _states = StreamController.broadcast(
    sync: true,
  );

  SessionState _state = const SessionLoading();
  SessionTokens? _tokens;
  SessionTokens? _offered;
  Future<String?>? _refreshing;

  SessionState get state => _state;

  Stream<SessionState> get states => _states.stream;

  String? get accountId => _tokens?.userId;

  String? get sessionId => _tokens?.sessionId;

  Future<void> restore() async {
    _tokens = await _vault.read();
    final account = await _marker.read();
    final tokens = _tokens;
    if (tokens != null && (account == null || account == tokens.userId)) {
      if (account == null) await _marker.write(tokens.userId);
      _move(SignedIn(tokens.userId));
      return;
    }
    if (tokens != null) {
      _tokens = null;
      await _vault.clear();
    }
    _move(account == null ? const SignedOut() : SessionLost(account));
  }

  Future<SignInResult> signIn({required String language}) async {
    final grant = await _auth.authorize(AuthPurpose.signIn, language: language);
    final tokens = await _auth.exchange(grant);
    final earlier = await _marker.read();
    final result = SignInResult(
      accountId: tokens.userId,
      earlierAccountId: earlier,
    );
    if (result.isOtherAccount) {
      _offered = tokens;
    } else {
      await _adopt(tokens);
    }
    return result;
  }

  Future<void> acceptOffered() async {
    final tokens = _offered;
    if (tokens == null) return;
    _offered = null;
    await _adopt(tokens);
  }

  Future<void> declineOffered() async {
    final tokens = _offered;
    if (tokens == null) return;
    _offered = null;
    try {
      final current = tokens.isFresh(_now())
          ? tokens
          : await _auth.refresh(tokens.refreshToken);
      await _transport.sendAs(
        const ApiRequest(ApiOperation.postAuthLogout),
        current.accessToken,
      );
    } on Object {
      return;
    }
  }

  Future<void> confirmIdentity({required String language}) async {
    final grant = await _auth.authorize(AuthPurpose.reauth, language: language);
    try {
      await _auth.confirm(grant);
    } on SessionEndedException {
      await endSession();
      throw const AuthException(AuthProblem.failed);
    }
  }

  Future<bool> signOut() async {
    var reached = false;
    if (_tokens != null) {
      try {
        final response = await _transport.send(
          const ApiRequest(
            ApiOperation.postAuthLogout,
            timeout: Duration(seconds: 8),
          ),
        );
        reached = response.isSuccess || response.status == 401;
      } on Object {
        reached = false;
      }
    }
    await forget();
    return reached;
  }

  Future<void> forget() async {
    _tokens = null;
    _offered = null;
    await _vault.clear();
    await _marker.clear();
    _move(const SignedOut());
  }

  Future<void> endSession() async {
    final account = _tokens?.userId ?? await _marker.read();
    _tokens = null;
    await _vault.clear();
    if (account == null) {
      _move(const SignedOut());
    } else {
      _move(SessionLost(account));
    }
  }

  @override
  Future<String?> accessToken() async {
    final tokens = _tokens;
    if (tokens == null) return null;
    if (tokens.isFresh(_now())) return tokens.accessToken;
    return _refresh();
  }

  @override
  Future<String?> tokenAfterRefusal(String refused) async {
    final tokens = _tokens;
    if (tokens == null) return null;
    if (tokens.accessToken != refused) return tokens.accessToken;
    return _refresh();
  }

  @override
  Future<void> tokenRefused(String token) async {
    if (_tokens?.accessToken == token) await endSession();
  }

  Future<String?> _refresh() =>
      _refreshing ??= _rotate().whenComplete(() => _refreshing = null);

  Future<String?> _rotate() async {
    final held = _tokens;
    if (held == null) return null;
    for (var attempt = 0; ; attempt += 1) {
      try {
        final next = await _auth.refresh(held.refreshToken);
        if (!identical(_tokens, held)) return _tokens?.accessToken;
        if (next.userId != held.userId || next.sessionId != held.sessionId) {
          await endSession();
          return null;
        }
        await _vault.write(next);
        if (!identical(_tokens, held)) {
          final current = _tokens;
          await (current == null ? _vault.clear() : _vault.write(current));
          return current?.accessToken;
        }
        _tokens = next;
        return next.accessToken;
      } on SessionEndedException {
        if (identical(_tokens, held)) await endSession();
        return null;
      } on AuthException {
        if (attempt >= 1) throw const ApiTransportException();
      } on Object {
        throw const ApiTransportException();
      }
    }
  }

  Future<void> _adopt(SessionTokens tokens) async {
    await _vault.write(tokens);
    await _marker.write(tokens.userId);
    _tokens = tokens;
    _move(SignedIn(tokens.userId));
  }

  void _move(SessionState next) {
    _state = next;
    _states.add(next);
  }
}
