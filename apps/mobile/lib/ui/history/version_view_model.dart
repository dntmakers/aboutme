import 'dart:async';

import '../../repositories/history_repository.dart';
import '../../repositories/outcome.dart';
import '../core/view_model.dart';

class VersionViewModel extends ViewModel {
  VersionViewModel(this._history, this._resumeId, this._id) {
    unawaited(load());
  }

  final HistoryRepository _history;
  final String _resumeId;
  final String _id;

  CheckpointContent? _content;
  Failure? _failure;

  CheckpointContent? get content => _content;

  Failure? get failure => _failure;

  bool get isGone => _failure?.kind == FailureKind.notFound;

  Future<void> load() async {
    _failure = null;
    changed();
    final outcome = await _history.read(_resumeId, _id);
    if (isDisposed) return;
    switch (outcome) {
      case Done(:final value):
        _content = value;
      case Failed(:final failure):
        _failure = failure;
    }
    changed();
  }

  Future<Outcome<void>> delete() => _history.delete(_resumeId, _id);
}
