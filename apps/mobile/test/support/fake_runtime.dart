import 'dart:async';

import 'package:aboutme/editing/runtime.dart';

class FakeRuntime implements EditorRuntime {
  FakeRuntime([DateTime? start]) : _now = start ?? DateTime.utc(2026, 3, 1, 8);

  FakeRuntime.after(FakeRuntime earlier)
    : _now = earlier._now,
      _ids = earlier._ids;

  DateTime _now;
  int _ids = 0;
  final List<_FakeTimer> _timers = [];

  @override
  DateTime now() => _now;

  @override
  String uuid() {
    _ids += 1;
    return '00000000-0000-4000-8000-${_ids.toString().padLeft(12, '0')}';
  }

  @override
  Cancel after(Duration wait, void Function() action) {
    final timer = _FakeTimer(_now.add(wait), action);
    _timers.add(timer);
    return () => _timers.remove(timer);
  }

  int get waiting => _timers.length;

  Future<void> pass(Duration time) async {
    final end = _now.add(time);
    await idle();
    while (true) {
      final due = _timers.where((timer) => !timer.at.isAfter(end)).toList()
        ..sort((left, right) => left.at.compareTo(right.at));
      if (due.isEmpty) break;
      final next = due.first;
      _timers.remove(next);
      if (next.at.isAfter(_now)) _now = next.at;
      next.action();
      await idle();
    }
    _now = end;
    await idle();
  }
}

class _FakeTimer {
  _FakeTimer(this.at, this.action);

  final DateTime at;
  final void Function() action;
}

Future<void> idle([int turns = 12]) async {
  for (var turn = 0; turn < turns; turn += 1) {
    await Future<void>.delayed(Duration.zero);
  }
}
