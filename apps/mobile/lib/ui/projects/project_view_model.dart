import 'dart:async';

import '../../document/project.dart';
import '../../document/resume.dart';
import '../../editing/gateway.dart';
import '../../editing/intents.dart';
import '../../editing/project_merge.dart';
import '../../editing/project_queue.dart';
import '../../editing/resume_queue.dart';
import '../../repositories/outcome.dart';
import '../../repositories/project_repository.dart';
import '../../repositories/resume_repository.dart';
import '../core/app_state.dart';
import '../core/view_model.dart';
import 'project_linking.dart';

enum LinkProblem { cannotTake, busy, needsConnection }

class ProjectViewModel extends ViewModel {
  ProjectViewModel(this._projects, this._resumes, this._state, this.projectId) {
    _projects.retain(projectId);
    watch(_projects);
    watch(_resumes);
    unawaited(open());
  }

  final ProjectRepository _projects;
  final ResumeRepository _resumes;
  final AppState _state;
  final String projectId;

  ProjectQueue? _queue;
  Failure? _failure;
  bool _isOpening = true;
  bool _journalIsFull = false;
  String? _language;
  String? _linking;
  ({String title, LinkProblem problem})? _linkProblem;

  ProjectQueue? get queue => _queue;

  bool get isReady => _queue != null;

  bool get isOpening => _isOpening;

  Failure? get failure => _failure;

  bool get journalIsFull => _journalIsFull;

  LibraryProject get project => _queue!.current;

  LibraryProject get saved => _queue!.accepted;

  SaveState get saveState => _queue!.saveState;

  bool get isBlocked =>
      _queue == null || _queue!.hasWork || _queue!.conflicts.isNotEmpty;

  bool get isGone =>
      (_queue?.isGone ?? false) || _failure?.kind == FailureKind.notFound;

  List<ProjectConflict> get conflicts => _queue?.conflicts ?? const [];

  List<ResumeSummary>? get resumes => _resumes.summaries;

  List<String> get linkedResumeIds =>
      _projects.find(projectId)?.linkedResumeIds ?? saved.linkedResumeIds;

  List<ResumeSummary> get publicResumes => [
    for (final summary in resumes ?? const <ResumeSummary>[])
      if (summary.metadata.isPublic && linkedResumeIds.contains(summary.id))
        summary,
  ];

  String? get linking => _linking;

  ({String title, LinkProblem problem})? get linkProblem => _linkProblem;

  String get language {
    final chosen = _language;
    return chosen != null && project.text.containsKey(chosen)
        ? chosen
        : project.defaultLanguage;
  }

  set language(String value) {
    _language = value;
    changed();
  }

  Future<void> open() async {
    _isOpening = true;
    changed();
    if (_resumes.summaries == null) unawaited(_resumes.load());
    final outcome = await _projects.open(projectId);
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

  bool edit(List<String> path, Object? value) {
    final outcome = _queue?.edit(
      path,
      value == null ? const Presence.absent() : Presence.of(value),
    );
    _journalIsFull = outcome == EditOutcome.journalFull;
    changed();
    return outcome == EditOutcome.queued || outcome == EditOutcome.unchanged;
  }

  void dismissJournalFull() {
    _journalIsFull = false;
    changed();
  }

  FieldIssue? issueAt(List<String> path) => _queue?.issues
      .where((issue) => issue.path.endsWith(path.join('.')))
      .firstOrNull;

  bool conflictsAt(List<String> path) =>
      conflicts.any((conflict) => conflict.key == path.join('.'));

  void addLanguage(String code) {
    if (edit(['text', code], const <String, Object?>{})) language = code;
  }

  bool removeLanguage(String code) => edit(['text', code], null);

  void makeDefault(String code) => edit(['defaultLanguage'], code);

  Future<Outcome<LibraryProject>> changeAddress(
    String slug, {
    bool isResend = false,
  }) => _projects.changeAddress(projectId, slug, isResend: isResend);

  Future<Outcome<void>> delete({bool isResend = false}) async =>
      (await _projects.delete(projectId, isResend: isResend)).map((_) {});

  Future<String?> addTo(ResumeSummary summary) async {
    final title = summary.metadata.title;
    _linking = summary.id;
    _linkProblem = null;
    changed();
    final opened = await _resumes.open(summary.id);
    String? linked;
    LinkProblem? problem;
    switch (opened) {
      case Done(:final value):
        final location = await linkToResume(
          value,
          ProjectLink(projectId),
          projectId,
        );
        final notice = value.takeNotice();
        if (location == null) {
          problem = notice != null
              ? LinkProblem.cannotTake
              : _state.isOffline
              ? LinkProblem.needsConnection
              : LinkProblem.busy;
        } else {
          linked = title;
        }
      case Failed(:final failure):
        problem = failure.kind == FailureKind.offline
            ? LinkProblem.needsConnection
            : LinkProblem.busy;
    }
    if (linked != null) await _projects.load();
    _linking = null;
    if (problem != null) _linkProblem = (title: title, problem: problem);
    changed();
    return linked;
  }

  @override
  void dispose() {
    _projects.release(projectId);
    super.dispose();
  }
}
