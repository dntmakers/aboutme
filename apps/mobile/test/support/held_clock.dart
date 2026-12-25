import 'dart:async';

import 'fake_runtime.dart';

class HeldClock {
  Duration _now = Duration.zero;
  final List<_HeldTimer> _timers = [];

  R run<R>(R Function() body) => runZoned(
    body,
    zoneSpecification: ZoneSpecification(
      createTimer: (self, parent, zone, duration, action) {
        final timer = _HeldTimer(_now + duration, () => zone.run(action));
        _timers.add(timer);
        return timer;
      },
    ),
  );

  Future<void> elapse(Duration time) async {
    final end = _now + time;
    await idle();
    while (true) {
      final due = _timers.where((timer) => timer.isDue(end)).toList()
        ..sort((left, right) => left.at.compareTo(right.at));
      if (due.isEmpty) break;
      final next = due.first;
      _timers.remove(next);
      if (next.at > _now) _now = next.at;
      next.fire();
      await idle();
    }
    _now = end;
  }
}

class _HeldTimer implements Timer {
  _HeldTimer(this.at, this._action);

  final Duration at;
  final void Function() _action;
  bool _isActive = true;

  bool isDue(Duration end) => _isActive && at <= end;

  void fire() {
    _isActive = false;
    _action();
  }

  @override
  void cancel() => _isActive = false;

  @override
  bool get isActive => _isActive;

  @override
  int get tick => _isActive ? 0 : 1;
}
