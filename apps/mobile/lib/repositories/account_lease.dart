import 'outcome.dart';

class AccountLease {
  AccountLease._(this.accountId);

  final String accountId;
  bool _isOpen = true;

  bool get isOpen => _isOpen;
}

class AccountScope {
  AccountLease? _current;

  AccountLease? get current => _current;

  AccountLease open(String accountId) {
    close();
    return _current = AccountLease._(accountId);
  }

  void close() {
    _current?._isOpen = false;
    _current = null;
  }
}

extension HeldLease on AccountLease? {
  bool get holds => this?.isOpen ?? false;
}

extension LeasedOutcome<T> on Outcome<T> {
  Outcome<T> within(AccountLease? lease) =>
      lease.holds ? this : const Failed(Failure(FailureKind.sessionLost));
}
