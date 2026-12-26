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
  const SignedOut({this.isAccountDeleted = false});

  final bool isAccountDeleted;
}

class SignedIn extends SessionState {
  const SignedIn(this.accountId);

  final String accountId;
}

class SessionLost extends SessionState {
  const SessionLost(this.accountId);

  final String accountId;
}

enum Departure { none, possible, decided }

abstract interface class AccountMarker {
  Future<String?> read();

  Future<void> write(String accountId);

  Future<void> clear();

  Future<Departure> readDeparture();

  Future<void> writeDeparture(Departure departure);
}

const Duration _signOutLimit = Duration(seconds: 8);
const Duration _clearLimit = Duration(seconds: 3);
const Duration _refreshPause = Duration(seconds: 5);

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
  SessionTokens? _rotating;
  Future<SessionToken?>? _refreshing;
  DateTime? _refreshNotBefore;
  bool _keepsTokens = false;
  bool _mayBeGone = false;
  Future<bool>? _leaving;
  Future<void> _vaultWork = Future.value();

  Future<void> Function() removeData = _nothing;

  static Future<void> _nothing() async {}

  SessionState get state => _state;

  Stream<SessionState> get states => _states.stream;

  String? get accountId => _tokens?.userId;

  String? get sessionId => _tokens?.sessionId;

  bool get keepsTokens => _keepsTokens;

  Future<void> restore() async {
    final departure = await _marker.readDeparture();
    if (departure == Departure.decided) return forget();
    _mayBeGone = departure == Departure.possible;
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
      await _clearVault();
    }
    if (account != null) return _move(SessionLost(account));
    await _succeeds(removeData);
    _move(const SignedOut());
  }

  Future<SignInResult> signIn({required String language}) async {
    await _leaving;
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
    await _mark(Departure.decided);
    if (!await _succeeds(() => _adopt(tokens))) await forget();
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
      throw const AuthException(AuthProblem.failed);
    }
  }

  Future<bool> signOut() => _leaveOnce(
    () async =>
        _tokens != null &&
        await _endRemotely().timeout(_signOutLimit, onTimeout: () => false),
  );

  Future<void> forget({bool isAccountDeleted = false}) =>
      _leaveOnce(() async => true, isAccountDeleted: isAccountDeleted);

  Future<void> expectEnd() => _mark(Departure.decided);

  Future<void> stay({required bool mayBeGone}) async {
    if (_leaving != null || _state is SignedOut) return;
    _mayBeGone = mayBeGone;
    await _mark(mayBeGone ? Departure.possible : Departure.none);
  }

  Future<bool> _endRemotely() async {
    try {
      final response = await _transport.send(
        const ApiRequest(ApiOperation.postAuthLogout, timeout: _signOutLimit),
      );
      return response.isSuccess;
    } on NoSessionException {
      return true;
    } on Object {
      return false;
    }
  }

  Future<bool> _leaveOnce(
    Future<bool> Function() end, {
    bool isAccountDeleted = false,
  }) => _leaving ??= _leave(
    end,
    isAccountDeleted: isAccountDeleted,
  ).whenComplete(() => _leaving = null);

  Future<bool> _leave(
    Future<bool> Function() end, {
    required bool isAccountDeleted,
  }) async {
    await _mark(Departure.decided);
    final reached = await end();
    _tokens = null;
    _offered = null;
    _keepsTokens = !await _clearVault();
    final isRemoved = await _succeeds(removeData);
    final isForgotten = await _succeeds(_marker.clear);
    if (!_keepsTokens && isRemoved && isForgotten) await _mark(Departure.none);
    _mayBeGone = false;
    _move(SignedOut(isAccountDeleted: isAccountDeleted));
    return reached;
  }

  Future<void> _mark(Departure departure) =>
      _succeeds(() => _marker.writeDeparture(departure));

  static Future<bool> _succeeds(Future<void> Function() work) async {
    try {
      await work();
      return true;
    } on Object {
      return false;
    }
  }

  Future<bool> _clearVault() =>
      _succeeds(() => _inVault(_vault.clear).timeout(_clearLimit));

  Future<void> _inVault(Future<void> Function() work) {
    final next = _vaultWork.then((_) => work());
    _vaultWork = next.then((_) {}, onError: (_) {});
    return next;
  }

  Future<void> endSession() async {
    final account = _tokens?.userId ?? await _marker.read();
    _tokens = null;
    if (_mayBeGone) {
      unawaited(forget());
      return;
    }
    await _clearVault();
    if (account == null) {
      _move(const SignedOut());
    } else {
      _move(SessionLost(account));
    }
  }

  @override
  Future<SessionToken?> accessToken() async {
    final tokens = _tokens;
    if (tokens == null) return null;
    return tokens.isFresh(_now()) ? _tokenOf(tokens) : _refresh(tokens);
  }

  @override
  Future<SessionToken?> tokenAfterRefusal(SessionToken refused) async {
    final tokens = _tokens;
    if (tokens == null || tokens.sessionId != refused.sessionId) return null;
    return tokens.accessToken == refused.value
        ? _refresh(tokens)
        : _tokenOf(tokens);
  }

  static SessionToken _tokenOf(SessionTokens tokens) =>
      SessionToken(value: tokens.accessToken, sessionId: tokens.sessionId);

  Future<SessionToken?> _refresh(SessionTokens held) {
    final running = _refreshing;
    if (running != null && identical(_rotating, held)) return running;
    _rotating = held;
    return _refreshing = _rotate(held).whenComplete(() {
      if (identical(_rotating, held)) _rotating = _refreshing = null;
    });
  }

  Future<SessionToken?> _rotate(SessionTokens held) async {
    _checkPause();
    for (var attempt = 0; ; attempt += 1) {
      try {
        final next = await _auth.refresh(held.refreshToken);
        if (!identical(_tokens, held)) return null;
        if (next.userId != held.userId || next.sessionId != held.sessionId) {
          await endSession();
          return null;
        }
        await _inVault(() async {
          if (identical(_tokens, held)) await _vault.write(next);
        });
        if (!identical(_tokens, held)) return null;
        _tokens = next;
        if (_mayBeGone) await stay(mayBeGone: false);
        return _tokenOf(next);
      } on SessionEndedException {
        if (identical(_tokens, held)) await endSession();
        return null;
      } on AuthException catch (error) {
        if (error.problem == AuthProblem.busy) {
          _refreshNotBefore = _now().add(error.retryAfter ?? _refreshPause);
          _checkPause();
        }
        if (!error.isUncertain || attempt >= 1) {
          throw const ApiTransportException();
        }
        if (!identical(_tokens, held)) return null;
      } on Object {
        throw const ApiTransportException();
      }
    }
  }

  void _checkPause() {
    final wait = _refreshNotBefore?.difference(_now());
    if (wait == null || wait <= Duration.zero) return;
    throw ApiTransportException(wait);
  }

  Future<void> _adopt(SessionTokens tokens) async {
    if (await _marker.readDeparture() == Departure.decided) {
      await _succeeds(removeData);
    }
    await _inVault(() => _vault.write(tokens));
    await _marker.write(tokens.userId);
    await _marker.writeDeparture(Departure.none);
    _keepsTokens = false;
    _mayBeGone = false;
    _refreshNotBefore = null;
    _tokens = tokens;
    _move(SignedIn(tokens.userId));
  }

  void _move(SessionState next) {
    _state = next;
    _states.add(next);
  }
}
