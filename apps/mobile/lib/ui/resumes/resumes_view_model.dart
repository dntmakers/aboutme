import 'dart:async';

import '../../document/resume.dart';
import '../../editing/intents.dart';
import '../../editing/resume_queue.dart';
import '../../repositories/outcome.dart';
import '../../repositories/resume_repository.dart';
import '../core/app_state.dart';
import '../core/view_model.dart';

const int maxResumes = 3;

class ResumesViewModel extends ViewModel {
  ResumesViewModel(this._resumes, this._state) {
    watch(_resumes);
    unawaited(refresh());
  }

  final ResumeRepository _resumes;
  final AppState _state;
  Failure? _failure;

  List<ResumeSummary>? get resumes {
    final list = _resumes.summaries;
    if (list == null) return null;
    return [
      for (final summary in list)
        if (_resumes.queueOf(summary.id) case final ResumeQueue queue)
          ResumeSummary(
            metadata: queue.current.metadata,
            revision: queue.accepted.revision,
          )
        else
          summary,
    ];
  }

  Failure? get failure => _failure;

  Iterable<String> get unreadable => _resumes.unreadable.ids;

  String? unreadableText(String resumeId) =>
      _resumes.unreadable.textOf(resumeId);

  Future<void> dismissUnreadable(String resumeId) =>
      _resumes.dismissUnreadable(resumeId);

  bool get isFull => (resumes?.length ?? 0) >= maxResumes;

  SaveState? saveStateOf(String resumeId) {
    final queue = _resumes.queueOf(resumeId);
    return queue == null || !queue.hasWork ? null : queue.saveState;
  }

  bool holdsRename(String resumeId) {
    final queue = _resumes.queueOf(resumeId);
    return queue != null &&
        queue.unsent.any(
          (command) => switch (command.intent) {
            MetadataField(field: 'title') => true,
            _ => false,
          },
        ) &&
        const {
          SaveState.retrying,
          SaveState.error,
          SaveState.conflict,
        }.contains(queue.saveState);
  }

  Future<void> retry(String resumeId) async =>
      _resumes.queueOf(resumeId)?.retry();

  Future<void> refresh() async {
    final outcome = await _resumes.load();
    _failure = switch (outcome) {
      Done() => null,
      Failed(:final failure) => failure,
    };
    changed();
  }

  Future<bool> canOpen(String resumeId) async =>
      !_state.isOffline || await _resumes.isCached(resumeId);

  Future<Failure?> rename(String resumeId, String title) async {
    final outcome = await _resumes.open(resumeId);
    switch (outcome) {
      case Failed(:final failure):
        return failure;
      case Done(:final value):
        value.edit(MetadataField('title', title));
        await value.settle();
        return null;
    }
  }

  Future<Outcome<void>> delete(
    ResumeSummary summary, {
    bool isResend = false,
  }) async {
    final outcome = await _resumes.delete(summary, isResend: isResend);
    if (outcome case Failed(:final failure)) {
      if (failure.kind == FailureKind.changed) await refresh();
      if (failure.kind == FailureKind.notFound) {
        await _resumes.forgetResume(summary.id);
        return const Done(null);
      }
    }
    return outcome;
  }
}
