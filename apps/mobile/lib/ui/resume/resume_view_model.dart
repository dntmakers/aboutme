import 'dart:async';

import '../../document/document_view.dart';
import '../../document/json.dart';
import '../../document/resume.dart';
import '../../editing/commands.dart';
import '../../editing/gateway.dart';
import '../../editing/intents.dart';
import '../../editing/project_commands.dart';
import '../../editing/reconcile.dart';
import '../../editing/resume_queue.dart';
import '../../repositories/outcome.dart';
import '../../repositories/resume_repository.dart';
import '../core/view_model.dart';

enum ResumeView { edit, preview }

class ResumeViewModel extends ViewModel {
  ResumeViewModel(this.repository, this.resumeId) {
    repository.retain(resumeId);
    watch(repository);
    unawaited(open());
  }

  final ResumeRepository repository;
  final String resumeId;

  ResumeQueue? _queue;
  Failure? _failure;
  ResumeView _view = ResumeView.edit;
  bool _isOpening = true;
  bool _journalIsFull = false;

  ResumeQueue? get queue => _queue;

  bool get isReady => _queue != null;

  bool get isOpening => _isOpening;

  Failure? get failure => _failure;

  ResumeView get view => _view;

  bool get journalIsFull => _journalIsFull;

  bool get wasUnreadable => repository.unreadable.holds(resumeId);

  String? get unreadableText => repository.unreadable.textOf(resumeId);

  ResumeSnapshot get current => _queue!.current;

  Json get document => current.document;

  ResumeMetadata get metadata => current.metadata;

  ResumeMetadata get savedMetadata => _queue!.accepted.metadata;

  bool get isPublic => savedMetadata.isPublic;

  String get publicLink => 'aboutme.vn/${savedMetadata.slug}';

  SaveState get saveState => _queue!.saveState;

  List<EditConflict> get conflicts => _queue?.conflicts ?? const [];

  bool get isGone => _queue?.isGone ?? false;

  bool get hasUnsent => _queue?.hasWork ?? false;

  bool get isBlocked => _queue == null || hasUnsent || conflicts.isNotEmpty;

  bool get isHeldTooLong => _queue?.heldTooLong ?? false;

  bool get isRebasedTooOften => _queue?.rebasedTooOften ?? false;

  bool get showsOutline =>
      _queue == null || !isGone && failure?.kind != FailureKind.notFound;

  bool get hasIssues => _queue?.issues.isNotEmpty ?? false;

  set view(ResumeView value) {
    if (_view == value) return;
    _view = value;
    changed();
  }

  Future<void> open() async {
    _isOpening = true;
    changed();
    final outcome = await repository.open(resumeId);
    _isOpening = false;
    if (isDisposed) return;
    switch (outcome) {
      case Done(:final value):
        _queue = value;
        _failure = null;
      case Failed(:final failure):
        _failure = failure;
    }
    changed();
  }

  bool edit(EditIntent intent) {
    final outcome = _queue?.edit(intent) ?? EditOutcome.stopped;
    _journalIsFull = outcome == EditOutcome.journalFull;
    changed();
    return outcome == EditOutcome.queued || outcome == EditOutcome.unchanged;
  }

  List<FieldIssue> issuesWhere(bool Function(EditIntent intent) matches) => [
    for (final command in _queue?.unsent ?? const <EditCommand>[])
      if (matches(command.intent)) ...?_queue?.issues[command.id],
  ];

  EditConflict? conflictWhere(bool Function(EditIntent intent) matches) =>
      conflicts
          .where((conflict) => matches(conflict.command.intent))
          .firstOrNull;

  List<EditIntent> get refusedEdits => [
    for (final command in _queue?.unsent ?? const <EditCommand>[])
      if (_queue?.issues[command.id]?.isNotEmpty ?? false) command.intent,
  ];

  void dismissJournalFull() {
    _journalIsFull = false;
    changed();
  }

  ProjectNotice? takeNotice() => _queue?.takeNotice();

  Future<void> refresh() async => _queue?.refresh();

  Future<void> retry() async => _queue?.retry();

  Future<void> discardAndForget() async {
    await _queue?.discard();
    await repository.forgetResume(resumeId);
  }

  Future<void> dismissUnreadable() => repository.dismissUnreadable(resumeId);

  List<PlacedSection> get sections => placedSections(document);

  @override
  void dispose() {
    repository.release(resumeId);
    super.dispose();
  }
}
