import 'dart:async';
import 'dart:convert';

import '../document/json.dart';
import '../document/project.dart';
import '../document/revision.dart';
import 'gateway.dart';
import 'intents.dart';
import 'journal.dart';
import 'project_commands.dart';
import 'project_merge.dart';
import 'resume_queue.dart';
import 'runtime.dart';

class ProjectAttempt {
  const ProjectAttempt({
    required this.projectId,
    required this.ifMatch,
    required this.idempotencyKey,
    required this.body,
    required this.firstDispatchAt,
    this.replays = 0,
    this.staleRebases = 0,
  });

  factory ProjectAttempt.fromJson(Json value) => ProjectAttempt(
    projectId: readString(value, 'projectId'),
    ifMatch: readString(value, 'ifMatch'),
    idempotencyKey: readString(value, 'idempotencyKey'),
    body: readString(value, 'body'),
    firstDispatchAt: readTime(value, 'firstDispatchAt'),
    replays: readInt(value, 'replays'),
    staleRebases: readInt(value, 'staleRebases'),
  );

  final String projectId;
  final String ifMatch;
  final String idempotencyKey;
  final String body;
  final DateTime firstDispatchAt;
  final int replays;
  final int staleRebases;

  ProjectAttempt replayed() => ProjectAttempt(
    projectId: projectId,
    ifMatch: ifMatch,
    idempotencyKey: idempotencyKey,
    body: body,
    firstDispatchAt: firstDispatchAt,
    replays: replays + 1,
    staleRebases: staleRebases,
  );

  Json toJson() => {
    'projectId': projectId,
    'ifMatch': ifMatch,
    'idempotencyKey': idempotencyKey,
    'body': body,
    'firstDispatchAt': firstDispatchAt.toIso8601String(),
    'replays': replays,
    'staleRebases': staleRebases,
  };
}

sealed class ProjectWriteResult {
  const ProjectWriteResult();
}

class ProjectSaved extends ProjectWriteResult {
  const ProjectSaved(this.project);

  final LibraryProject project;
}

class ProjectStale extends ProjectWriteResult {
  const ProjectStale(this.project);

  final LibraryProject project;
}

class ProjectSessionLost extends ProjectWriteResult {
  const ProjectSessionLost();
}

class ProjectGone extends ProjectWriteResult {
  const ProjectGone();
}

class ProjectRefused extends ProjectWriteResult {
  const ProjectRefused(this.code, [this.issues = const []]);

  final String code;
  final List<FieldIssue> issues;
}

class ProjectUnknown extends ProjectWriteResult {
  const ProjectUnknown([this.retryAfter = Duration.zero]);

  final Duration retryAfter;
}

abstract interface class ProjectGateway {
  String? get accountId;

  Future<ProjectWriteResult> replace(ProjectAttempt attempt);

  Future<ProjectWriteResult> read(String projectId);
}

class ProjectQueue {
  ProjectQueue({
    required this._accepted,
    required this.accountId,
    required this._gateway,
    required this._journal,
    this._runtime = const SystemRuntime(),
  });

  factory ProjectQueue.restored(
    String contents, {
    required String accountId,
    required ProjectGateway gateway,
    required JournalStore journal,
    EditorRuntime runtime = const SystemRuntime(),
  }) {
    final value = asJson(jsonDecode(contents), 'project journal');
    if (value['version'] != journalVersion) {
      throw UnknownJournalVersion(value['version']);
    }
    if (readString(value, 'account') != accountId) {
      throw const OtherAccountJournal();
    }
    final attempt = value['attempt'];
    return ProjectQueue(
        accepted: LibraryProject(asJson(value['project'])),
        accountId: accountId,
        gateway: gateway,
        journal: journal,
        runtime: runtime,
      )
      .._edits = [
        for (final edit in asList(value['edits']))
          ProjectEdit.fromJson(asJson(edit)),
      ]
      .._attempt = attempt == null
          ? null
          : ProjectAttempt.fromJson(asJson(attempt))
      .._onDisk = true
      .._readRequired = true;
  }

  final String accountId;
  final ProjectGateway _gateway;
  final JournalStore _journal;
  final EditorRuntime _runtime;
  final List<void Function()> _listeners = [];

  LibraryProject _accepted;
  List<ProjectEdit> _edits = const [];
  List<ProjectConflict> _conflicts = const [];
  List<FieldIssue> _issues = const [];
  ProjectAttempt? _attempt;
  Cancel? _timer;
  Future<void>? _drain;
  String? _failure;
  int _failures = 0;
  bool _sending = false;
  bool _readRequired = false;
  bool _onDisk = false;
  bool _storageFailed = false;
  bool _recording = false;
  bool _stopped = false;
  bool _gone = false;
  bool _sessionLost = false;

  LibraryProject get accepted => _accepted;

  LibraryProject get current =>
      _accepted.withContent(applyProjectEdits(_accepted.content, _edits));

  List<ProjectConflict> get conflicts => _conflicts;

  List<FieldIssue> get issues => _issues;

  String? get failure => _failure;

  bool get isGone => _gone;

  List<ProjectEdit> get unsent => _edits;

  bool get hasWork => _edits.isNotEmpty || _attempt != null;

  bool get isSettled => !hasWork && !_recording && !_storageFailed;

  SaveState get saveState {
    if (_sessionLost) return SaveState.sessionLost;
    if (_storageFailed) return SaveState.storageFailed;
    if (_conflicts.isNotEmpty) return SaveState.conflict;
    if (_failure != null) return SaveState.error;
    if (_sending) return SaveState.saving;
    if (_attempt != null) return SaveState.retrying;
    if (_recording) return SaveState.recording;
    return _edits.isEmpty ? SaveState.saved : SaveState.unsaved;
  }

  void addListener(void Function() listener) => _listeners.add(listener);

  void removeListener(void Function() listener) => _listeners.remove(listener);

  EditOutcome edit(List<String> path, Presence value) {
    if (_stopped || _gone) return EditOutcome.stopped;
    final shown = projectValue(current.content, path);
    if (shown == value) return EditOutcome.unchanged;
    final key = path.join('.');
    final before = _edits;
    final known = _edits.where((edit) => edit.key == key).firstOrNull;
    final next = ProjectEdit(
      path: path,
      base: known?.base ?? projectValue(_accepted.content, path),
      value: value,
      madeAt: _runtime.now(),
    );
    _edits = [
      for (final edit in _edits)
        if (edit.key != key) edit,
      if (_attempt != null || next.value != next.base) next,
    ];
    if (!fitsJournal(_encode())) {
      _edits = before;
      return EditOutcome.journalFull;
    }
    _failure = null;
    _issues = const [];
    unawaited(_store());
    _schedule(debounceDelay);
    return EditOutcome.queued;
  }

  void start() => _schedule(Duration.zero);

  Future<void> flush() => _drain ??= _run().whenComplete(() => _drain = null);

  Future<bool> settle() async {
    _timer?.call();
    await flush();
    return isSettled;
  }

  Future<void> retry() {
    _failure = null;
    _failures = 0;
    _timer?.call();
    return flush();
  }

  Future<void> refresh() async {
    final result = await _gateway.read(_accepted.id);
    if (_stopped) return;
    _applyRead(result);
    if (hasWork) _schedule(Duration.zero);
  }

  void adopt(LibraryProject project) {
    if (_stopped || project.id != _accepted.id) return;
    _merge(project);
    unawaited(_store());
  }

  Future<void> resolve(String key, {required bool keepMine}) async {
    if (_stopped) return;
    final conflict = _conflicts.where((item) => item.key == key).firstOrNull;
    if (conflict == null) return;
    _edits = [
      for (final edit in _edits)
        if (edit.key != key)
          edit
        else if (keepMine)
          edit.withBase(conflict.latest),
    ];
    _conflicts = [
      for (final item in _conflicts)
        if (item.key != key) item,
    ];
    if (_conflicts.isEmpty) _attempt = null;
    await _store();
    _schedule(Duration.zero);
  }

  Future<void> discard() async {
    if (_stopped) return;
    _timer?.call();
    _edits = const [];
    _conflicts = const [];
    _issues = const [];
    _failure = null;
    _readRequired = _attempt != null;
    _attempt = null;
    await _store();
    if (_readRequired) _schedule(Duration.zero);
  }

  void loseSession() {
    _timer?.call();
    _sessionLost = true;
    _notify();
  }

  Future<void> resumeSession() {
    if (_stopped || _gateway.accountId != accountId) return Future.value();
    _sessionLost = false;
    _readRequired = true;
    _notify();
    return retry();
  }

  Future<void> stop() async {
    _stopped = true;
    _timer?.call();
    await _writes;
  }

  void _notify() {
    for (final listener in [..._listeners]) {
      listener();
    }
  }

  String _encode() => jsonEncode({
    'version': journalVersion,
    'account': accountId,
    'project': _accepted.json,
    'edits': [for (final edit in _edits) edit.toJson()],
    'attempt': _attempt?.toJson(),
  });

  Future<void> _writes = Future.value();

  Future<bool> _store() {
    if (_stopped) return Future.value(false);
    _recording = true;
    _notify();
    final write = _writes.then((_) async {
      try {
        if (hasWork) {
          await _journal.write(_accepted.id, _encode());
          _onDisk = true;
        } else if (_onDisk) {
          await _journal.remove(_accepted.id);
          _onDisk = false;
        }
        _storageFailed = false;
      } on Object {
        _storageFailed = true;
      }
      return !_storageFailed;
    });
    late final Future<void> tail;
    tail = write.then((_) {
      if (identical(_writes, tail)) _recording = false;
      _notify();
    });
    _writes = tail;
    return write;
  }

  void _schedule(Duration wait) {
    if (_stopped || _sessionLost) return;
    _timer?.call();
    _timer = _runtime.after(wait, () => unawaited(flush()));
  }

  void _merge(LibraryProject latest) {
    if (compareRevision(latest.revision, _accepted.revision) < 0) return;
    _accepted = latest;
    final merge = mergeProject(latest.content, _edits);
    _edits = merge.edits;
    _conflicts = merge.conflicts;
    _readRequired = false;
  }

  void _applyRead(ProjectWriteResult result) {
    switch (result) {
      case ProjectSaved(:final project):
      case ProjectStale(:final project):
        if (_attempt == null) {
          _merge(project);
        } else {
          _readRequired = false;
        }
        _failures = 0;
        unawaited(_store());
      case ProjectSessionLost():
        loseSession();
      case ProjectGone():
        _gone = true;
        _notify();
      case ProjectRefused():
      case ProjectUnknown():
        final wait = retryDelay(_failures);
        final asked = result is ProjectUnknown
            ? result.retryAfter
            : Duration.zero;
        _failures += 1;
        if (_readRequired || hasWork) _schedule(asked > wait ? asked : wait);
    }
  }

  Future<void> _run() async {
    while (!_stopped && !_gone && !_sessionLost) {
      if (_gateway.accountId != accountId) return;
      if (_conflicts.isNotEmpty || _failure != null) return;
      if (_storageFailed && !await _store()) return;
      final held = _attempt;
      if (held != null &&
          !_runtime.now().isBefore(held.firstDispatchAt.add(retryWindow))) {
        _attempt = null;
        _readRequired = true;
        await _store();
        continue;
      }
      if (_readRequired && held == null) {
        final result = await _gateway.read(_accepted.id);
        if (_stopped) return;
        _applyRead(result);
        if (_readRequired) return;
        continue;
      }
      if (held == null && _edits.isEmpty) return;
      final attempt = held ?? _freeze(0);
      _attempt = attempt;
      if (!await _store()) {
        if (held == null) _attempt = null;
        return;
      }
      if (_attempt != attempt) continue;
      _sending = true;
      _notify();
      final result = await _gateway.replace(attempt);
      _sending = false;
      if (_stopped || !identical(_attempt, attempt)) continue;
      if (!await _settle(attempt, result)) return;
    }
  }

  ProjectAttempt _freeze(int rebases) => ProjectAttempt(
    projectId: _accepted.id,
    ifMatch: revisionTag(_accepted.revision),
    idempotencyKey: _runtime.uuid(),
    body: jsonEncode({...current.content, 'slug': _accepted.slug}),
    firstDispatchAt: _runtime.now(),
    staleRebases: rebases,
  );

  Future<bool> _settle(
    ProjectAttempt attempt,
    ProjectWriteResult result,
  ) async {
    switch (result) {
      case ProjectSaved(:final project):
        final sent = asJson(jsonDecode(attempt.body));
        _attempt = null;
        _failures = 0;
        _edits = [
          for (final edit in _edits)
            if (projectValue(sent, edit.path) != edit.value)
              edit.withBase(projectValue(project.content, edit.path)),
        ];
        _merge(project);
        return _store();
      case ProjectStale(:final project):
        _attempt = null;
        _merge(project);
        if (_conflicts.isEmpty && _edits.isNotEmpty) {
          if (attempt.staleRebases >= staleRebaseLimit) {
            _failure = staleLimitFailure;
          } else {
            _attempt = _freeze(attempt.staleRebases + 1);
            await _store();
            await delay(_runtime, retryDelay(attempt.staleRebases));
            return true;
          }
        }
        return _store();
      case ProjectSessionLost():
        loseSession();
        return false;
      case ProjectGone():
        _gone = true;
        _notify();
        return false;
      case ProjectRefused(:final code, :final issues):
        _attempt = null;
        _failure = code;
        _issues = issues;
        await _store();
        return false;
      case ProjectUnknown(:final retryAfter):
        _attempt = attempt.replayed();
        await _store();
        if (attempt.replays == 0 && retryAfter == Duration.zero) {
          await delay(_runtime, unknownReplayDelay);
          return true;
        }
        final wait = retryDelay(_failures);
        _failures += 1;
        _schedule(retryAfter > wait ? retryAfter : wait);
        return false;
    }
  }
}
