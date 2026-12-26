import 'dart:async';

import '../session/native_auth.dart';
import '../session/session_manager.dart';
import '../storage/app_storage.dart';
import 'observable.dart';
import 'outcome.dart';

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

const String _possible = 'possible';
const String _decided = 'decided';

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
  Future<Departure> readDeparture() async =>
      switch (await _storage.readDeparture()) {
        null => Departure.none,
        _possible => Departure.possible,
        _ => Departure.decided,
      };

  @override
  Future<void> writeDeparture(Departure departure) => switch (departure) {
    Departure.none => _storage.clearDeparture(),
    Departure.possible => _storage.writeDeparture(_possible),
    Departure.decided => _storage.writeDeparture(_decided),
  };
}

class SessionRepository extends Observable {
  SessionRepository({required SessionManager manager, required this._storage})
    : _manager = manager {
    manager.removeData = _removeData;
    _subscription = manager.states.listen((_) => notify());
  }

  final SessionManager _manager;
  final AppStorage _storage;
  late final StreamSubscription<SessionState> _subscription;

  Future<void> Function() closeData = _nothing;

  static Future<void> _nothing() async {}

  SessionStatus get status => switch (_manager.state) {
    SessionLoading() => SessionStatus.loading,
    SignedOut() => SessionStatus.signedOut,
    SignedIn() => SessionStatus.signedIn,
    SessionLost() => SessionStatus.lost,
  };

  bool get isAccountDeleted => switch (_manager.state) {
    SignedOut(:final isAccountDeleted) => isAccountDeleted,
    _ => false,
  };

  String? get accountId => _manager.accountId;

  bool get keepsTokens => _manager.keepsTokens;

  Future<void> restore() async {
    if (await _storage.isFirstStart()) {
      await _storage.writeDeparture(_decided);
      await _storage.markInstalled();
    }
    await _storage.clearDocuments();
    await _manager.restore();
  }

  Future<SignInOutcome> signIn({required String language}) async {
    try {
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

  Future<void> acceptOtherAccount() => _manager.acceptOffered();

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

  Future<bool> signOut() => _manager.signOut();

  Future<Outcome<void>> end(
    Future<Outcome<void>> Function() send, {
    bool isDeletion = false,
  }) async {
    await _manager.expectEnd();
    final outcome = await send();
    switch (outcome) {
      case Failed(:final failure)
          when isDeletion || failure.kind != FailureKind.sessionLost:
        await _manager.stay(mayBeGone: failure.isUncertain);
        return outcome;
      case Done() || Failed():
        await _manager.forget(isAccountDeleted: isDeletion);
        return const Done(null);
    }
  }

  Future<void> _removeData() async {
    try {
      await closeData();
    } finally {
      await _storage.removeAccountData();
    }
  }

  Future<void> close() => _subscription.cancel();
}
