import 'dart:async';

import '../session/native_auth.dart';
import '../session/session_manager.dart';
import '../storage/app_storage.dart';
import 'observable.dart';

enum SessionStatus { loading, signedOut, signedIn, lost }

enum SignInOutcome {
  done,
  otherAccount,
  cancelled,
  offline,
  unavailable,
  busy,
  failed,
}

enum ReauthOutcome { done, cancelled, offline, refused, failed }

class StoredAccountMarker implements AccountMarker {
  const StoredAccountMarker(this._storage);

  final AppStorage _storage;

  @override
  Future<String?> read() => _storage.readAccount();

  @override
  Future<void> write(String accountId) => _storage.writeAccount(accountId);

  @override
  Future<void> clear() => _storage.clearAccount();

  @override
  Future<bool> isSignedOut() => _storage.isSignedOut();

  @override
  Future<void> writeSignedOut() => _storage.markSignedOut();

  @override
  Future<void> clearSignedOut() => _storage.clearSignedOut();
}

class SessionRepository extends Observable {
  SessionRepository({required SessionManager manager, required this._storage})
    : _manager = manager {
    _subscription = manager.states.listen((_) => notify());
  }

  final SessionManager _manager;
  final AppStorage _storage;
  late final StreamSubscription<SessionState> _subscription;

  Future<void> Function() closeData = _nothing;
  Future<bool>? _leaving;

  static Future<void> _nothing() async {}

  SessionStatus get status => switch (_manager.state) {
    SessionLoading() => SessionStatus.loading,
    SignedOut() => SessionStatus.signedOut,
    SignedIn() => SessionStatus.signedIn,
    SessionLost() => SessionStatus.lost,
  };

  String? get accountId => _manager.accountId;

  bool get keepsTokens => _manager.keepsTokens;

  Future<void> restore() async {
    if (await _storage.isFirstStart()) {
      await _storage.markSignedOut();
      await _storage.markInstalled();
    }
    await _storage.clearDocuments();
    await _manager.restore();
    if (status == SessionStatus.signedOut) await _storage.removeAccountData();
  }

  Future<SignInOutcome> signIn({required String language}) async {
    try {
      await _leaving;
      final result = await _manager.signIn(language: language);
      return result.isOtherAccount
          ? SignInOutcome.otherAccount
          : SignInOutcome.done;
    } on AuthException catch (error) {
      return switch (error.problem) {
        AuthProblem.cancelled => SignInOutcome.cancelled,
        AuthProblem.offline => SignInOutcome.offline,
        AuthProblem.unavailable => SignInOutcome.unavailable,
        AuthProblem.busy => SignInOutcome.busy,
        AuthProblem.refused || AuthProblem.failed => SignInOutcome.failed,
      };
    } on Object {
      return SignInOutcome.failed;
    }
  }

  Future<void> declineOtherAccount() => _manager.declineOffered();

  Future<void> acceptOtherAccount() async {
    await _leave(() async => true);
    await _manager.acceptOffered();
  }

  Future<ReauthOutcome> confirmIdentity({required String language}) async {
    try {
      await _manager.confirmIdentity(language: language);
      return ReauthOutcome.done;
    } on AuthException catch (error) {
      return switch (error.problem) {
        AuthProblem.cancelled => ReauthOutcome.cancelled,
        AuthProblem.offline => ReauthOutcome.offline,
        AuthProblem.refused => ReauthOutcome.refused,
        _ => ReauthOutcome.failed,
      };
    } on Object {
      return ReauthOutcome.failed;
    }
  }

  Future<bool> signOut() => _leave(_manager.signOut);

  Future<void> forgetAccount() => _leave(() async {
    await _manager.forget();
    return true;
  });

  Future<bool> _leave(Future<bool> Function() end) =>
      _leaving ??= _leaveOnce(end).whenComplete(() => _leaving = null);

  Future<bool> _leaveOnce(Future<bool> Function() end) async {
    final reached = await end();
    await closeData();
    await _storage.removeAccountData();
    return reached;
  }

  Future<void> close() => _subscription.cancel();
}
