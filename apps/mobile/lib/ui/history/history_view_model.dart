import 'dart:async';

import '../../repositories/history_repository.dart';
import '../../repositories/outcome.dart';
import '../core/view_model.dart';
import '../resume/resume_view_model.dart';

class RestoredVersion {
  const RestoredVersion({required this.startedAt, required this.undo});

  final DateTime startedAt;
  final Checkpoint? undo;
}

class HistoryViewModel extends ViewModel {
  HistoryViewModel(this._resume, this._history) {
    _revision = _resume.queue?.accepted.revision;
    _resume.addListener(_resumeChanged);
  }

  final ResumeViewModel _resume;
  final HistoryRepository _history;

  List<Checkpoint>? _versions;
  Failure? _failure;
  RestoredVersion? _restored;
  String? _revision;
  bool _isLoading = false;
  bool _needsLoad = false;
  bool _isOpen = false;

  List<Checkpoint>? get versions => _versions;

  Failure? get failure => _failure;

  RestoredVersion? get restored => _restored;

  void _resumeChanged() {
    final revision = _resume.queue?.accepted.revision;
    if (revision != _revision) {
      _revision = revision;
      if (_isOpen) unawaited(load());
    }
    changed();
  }

  void open() {
    _isOpen = true;
    unawaited(load());
  }

  void close() {
    _isOpen = false;
    _restored = null;
  }

  Future<void> load() async {
    if (_isLoading) {
      _needsLoad = true;
      return;
    }
    _isLoading = true;
    final restored = _restored;
    final outcome = await _history.list(_resume.resumeId);
    _isLoading = false;
    if (isDisposed) return;
    switch (outcome) {
      case Done(:final value):
        _versions = value;
        _failure = null;
        if (restored != null &&
            restored.undo == null &&
            identical(restored, _restored)) {
          _restored = RestoredVersion(
            startedAt: restored.startedAt,
            undo: value
                .where((version) => version.cause == CheckpointCause.restore)
                .firstOrNull,
          );
        }
      case Failed(:final failure):
        _failure = failure;
    }
    changed();
    if (_needsLoad) {
      _needsLoad = false;
      await load();
    }
  }

  void noteRestored(DateTime startedAt) {
    _restored = RestoredVersion(startedAt: startedAt, undo: null);
    changed();
    unawaited(load());
  }

  Future<Outcome<CheckpointContent>> read(Checkpoint version) =>
      _history.read(_resume.resumeId, version.id);

  Future<Outcome<void>> clear() async {
    final outcome = await _history.clear(_resume.resumeId);
    if (outcome is Done<void>) {
      _versions = const [];
      _restored = null;
      changed();
    }
    return outcome;
  }

  @override
  void dispose() {
    _resume.removeListener(_resumeChanged);
    super.dispose();
  }
}
