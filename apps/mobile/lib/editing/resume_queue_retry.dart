part of 'resume_queue.dart';

class _WriteRetry {
  _WriteRetry(this.id);

  final String id;
  int failures = 0;
  DateTime? at;
  DateTime? notBefore;
  Duration wait = Duration.zero;
  bool rebase = false;
  bool requested = false;
  Cancel? alert;
}

extension on ResumeQueue {
  _WriteRetry _retryFor(String id) {
    final known = _retry;
    if (known != null && known.id == id) return known;
    _clearRetry();
    return _retry = _WriteRetry(id);
  }

  void _clearRetry() {
    _retry?.alert?.call();
    _retry = null;
  }

  bool _rebases(HeldAttempt held) =>
      _retry?.id == held.id && (_retry?.rebase ?? false);

  bool _waitsForPerson(HeldAttempt held) {
    if (held.phase == AttemptPhase.dispatching ||
        held.phase == AttemptPhase.unknown) {
      return false;
    }
    return _retry?.id != held.id || !(_retry?.requested ?? false);
  }

  void _startAlert(String id) {
    final retry = _retryFor(id);
    retry.alert ??= _runtime.after(heldWriteAlert, () {
      final held = _record.attempt;
      if (held == null || held.id != id) return;
      _record.attempt = held.withAlert();
      _notify();
    });
  }

  void _backOff(String id, [Duration retryAfter = Duration.zero]) {
    _startAlert(id);
    final retry = _retryFor(id);
    retry
      ..at = _runtime.now().add(retryDelay(retry.failures))
      ..failures += 1;
    _waitForServer(id, retryAfter);
  }

  void _waitForServer(String id, Duration retryAfter) {
    final retry = _retryFor(id);
    final until = _runtime.now().add(retryAfter);
    final known = retry.notBefore;
    if (known == null || until.isAfter(known)) retry.notBefore = until;
  }

  void _waitBriefly(String id, Duration wait, {bool rebase = false}) {
    final retry = _retryFor(id)
      ..wait = wait
      ..rebase = rebase;
    if (rebase) {
      retry
        ..failures = 0
        ..at = null;
    }
  }

  Duration _takeWait(HeldAttempt held) {
    final retry = _retry;
    if (retry == null || retry.id != held.id) return Duration.zero;
    final wait = retry.wait;
    retry.wait = Duration.zero;
    return wait;
  }

  Duration _dueIn(HeldAttempt held) {
    final retry = _retry;
    if (retry == null || retry.id != held.id) return Duration.zero;
    var due = Duration.zero;
    for (final moment in [retry.at, retry.notBefore]) {
      if (moment == null) continue;
      final left = moment.difference(_runtime.now());
      if (left > due) due = left;
    }
    return due;
  }

  void _startResend(HeldAttempt held) {
    final retry = _retry;
    if (retry == null || retry.id != held.id) return;
    retry
      ..requested = false
      ..rebase = false;
  }

  Future<bool> _readBarrier() async {
    final notBefore = _readNotBefore;
    if (notBefore != null) {
      final left = notBefore.difference(_runtime.now());
      if (left > Duration.zero) {
        _schedule(left);
        return false;
      }
    }
    final result = await _gateway.read(resumeId);
    if (_stopped) return false;
    _applyRead(result, reconcile: false);
    if (!_record.readRequired) return true;
    if (result is ReadFailed || result is ReadComplete) {
      var wait = retryDelay(_readFailures);
      if (result is ReadFailed && result.retryAfter > wait) {
        wait = result.retryAfter;
      }
      _readFailures += 1;
      _readNotBefore = _runtime.now().add(wait);
      _schedule(wait);
    }
    return false;
  }
}
