import 'dart:async';

import '../document/revision.dart';
import '../editing/runtime.dart';
import '../storage/keyed_files.dart';
import 'account_lease.dart';
import 'observable.dart';
import 'outcome.dart';
import 'track.dart';
import 'track_draft.dart';
import 'track_repository.dart';

enum TrackSaveResult { saved, queued, unkept, gone, failed }

class TrackSubmission {
  const TrackSubmission(this.result, {this.draft, this.failure});

  final TrackSaveResult result;
  final TrackDraft? draft;
  final Failure? failure;
}

class TrackDrafts extends Observable {
  TrackDrafts(
    this._tracks,
    this._files,
    this._scope, {
    this._runtime = const SystemRuntime(),
  });

  final TrackRepository _tracks;
  final KeyedFiles _files;
  final AccountScope _scope;
  final EditorRuntime _runtime;
  final Map<String, TrackDraft> _drafts = {};
  final Map<String, TrackEntry> _sent = {};
  final Set<String> _unkept = {};
  Future<void> _work = Future.value();
  Future<void> _turn = Future.value();
  bool _isWaking = false;
  Cancel? _retry;
  int _failures = 0;

  List<TrackDraft> get all =>
      _drafts.values.toList()
        ..sort((left, right) => right.updatedAt.compareTo(left.updatedAt));

  TrackDraft? find(String id) => _drafts[id];

  TrackEntry? sentAs(String id) => _sent[id];

  String get allText => [
    for (final draft in all)
      [
        draft.content.title,
        draft.content.body,
      ].where((text) => text.trim().isNotEmpty).join('\n\n'),
  ].where((text) => text.isNotEmpty).join('\n\n');

  Future<Set<String>> keptIds() async => {
    ..._drafts.keys,
    ...await _files.keys(),
  };

  Future<void> restore() async {
    final lease = _scope.current;
    if (lease == null) return;
    for (final file in await _files.readAll()) {
      if (!lease.isOpen) return;
      try {
        _drafts[file.key] = TrackDraft.decode(
          file.key,
          file.contents ?? '',
          lease.accountId,
        );
      } on Object {
        await _files.remove(file.key);
      }
    }
    notify();
    wake();
  }

  AccountLease? get owner => _scope.current;

  Future<bool> keep(
    String id,
    TrackContent content, {
    TrackEntry? entry,
    required AccountLease? owner,
  }) async {
    if (!owner.holds) return true;
    final known = _drafts[id];
    if (known != null && known.isQueued && sameTrack(known.content, content)) {
      return !_unkept.contains(id);
    }
    return _put(
      TrackDraft(
        id: id,
        content: content,
        updatedAt: _runtime.now(),
        entry: _latest(entry, known?.entry),
        earlier: known?.lastSend,
        problem: known?.problem,
      ),
    );
  }

  Future<void> discard(String id) => _remove(id);

  Future<void> flush() async {
    for (final id in [..._unkept]) {
      if (_drafts[id] case final TrackDraft draft) unawaited(_put(draft));
    }
    await _work;
  }

  Future<TrackSubmission> submit(
    String id,
    TrackContent content, {
    TrackEntry? entry,
    bool isOffline = false,
  }) async {
    final queueId = id == newTrackId ? _runtime.uuid() : id;
    final known = _drafts[id];
    final draft = TrackDraft(
      id: queueId,
      content: content,
      updatedAt: _runtime.now(),
      entry: _latest(entry, known?.entry),
      earlier: known?.lastSend,
      key: _runtime.uuid(),
    );
    final isKept = await _put(draft);
    if (id != queueId) await _remove(id);
    if (isOffline) {
      return TrackSubmission(
        isKept ? TrackSaveResult.queued : TrackSaveResult.unkept,
        draft: draft,
      );
    }
    final sent = await _alone(() async {
      final current = _drafts[queueId];
      return current != null && current.key == draft.key
          ? await _send(current)
          : TrackSubmission(
              current == null ? TrackSaveResult.saved : TrackSaveResult.queued,
            );
    });
    final left = sent.draft;
    if (sent.result != TrackSaveResult.failed ||
        id == queueId ||
        left == null) {
      return sent;
    }
    final reopened = left.under(id);
    await _put(reopened);
    await _remove(queueId);
    return TrackSubmission(sent.result, draft: reopened, failure: sent.failure);
  }

  void wake() {
    if (_isWaking || _drafts.values.every((draft) => !draft.isQueued)) return;
    _isWaking = true;
    unawaited(_alone(_sendAll).whenComplete(() => _isWaking = false));
  }

  Future<T> _alone<T>(Future<T> Function() work) {
    final done = _turn.then((_) => work());
    _turn = done.then((_) {}, onError: (Object _) {});
    return done;
  }

  void _tryLater() {
    _retry?.call();
    _retry = _runtime.after(retryDelay(_failures), wake);
    _failures += 1;
  }

  void _settled() {
    _retry?.call();
    _retry = null;
    _failures = 0;
  }

  Future<void> close() async {
    _settled();
    _drafts.clear();
    _sent.clear();
    _unkept.clear();
    notify();
    await _work;
  }

  Future<void> _sendAll() async {
    for (final id in [for (final draft in all.reversed) draft.id]) {
      final draft = _drafts[id];
      if (draft == null || !draft.isQueued) continue;
      final sent = await _send(draft);
      if (sent.result == TrackSaveResult.queued) return;
    }
  }

  bool _isTooOld(DateTime sentAt) =>
      _runtime.now().difference(sentAt) >= retryWindow;

  Future<TrackSubmission> _send(TrackDraft draft) async {
    final lease = _scope.current;
    const waiting = TrackSubmission(TrackSaveResult.queued);
    if (!lease.holds) return waiting;
    final entry = draft.entry;
    final first = entry == null ? draft.lastSend : null;
    if (first != null && _isTooOld(first.sentAt)) {
      return _stop(draft, TrackDraftProblem.uncertain);
    }
    if (first != null && first.key != draft.key) {
      return _sendFirst(draft, first, lease);
    }
    final sent = draft.sent(_runtime.now());
    await _put(sent);
    if (!lease.holds) return waiting;
    final outcome = entry == null
        ? await _tracks.create(sent.content, key: sent.key)
        : await _tracks.replace(entry, sent.content, key: sent.key);
    if (!lease.holds) return waiting;
    final isReplaced = !identical(_drafts[draft.id], sent);
    switch (outcome) {
      case Done(:final value):
        _settled();
        await _land(draft.id, value, isDone: !isReplaced);
        return const TrackSubmission(TrackSaveResult.saved);
      case Failed(:final failure):
        return isReplaced ? waiting : _settle(sent, failure);
    }
  }

  Future<TrackSubmission> _sendFirst(
    TrackDraft draft,
    EarlierSend first,
    AccountLease? lease,
  ) async {
    const waiting = TrackSubmission(TrackSaveResult.queued);
    final outcome = await _tracks.create(first.content, key: first.key);
    if (!lease.holds) return waiting;
    final isReplaced = !identical(_drafts[draft.id], draft);
    switch (outcome) {
      case Done(:final value):
        final isDone = !isReplaced && sameTrack(value.content, draft.content);
        await _land(draft.id, value, isDone: isDone);
        if (isDone) return const TrackSubmission(TrackSaveResult.saved);
      case Failed(:final failure):
        if (isReplaced) return waiting;
        if (_mayStillLand(failure)) return _settle(draft, failure);
        await _put(draft.basedOn(null));
    }
    final next = _drafts[draft.id];
    if (!lease.holds) return waiting;
    return next == null || !next.isQueued
        ? const TrackSubmission(TrackSaveResult.saved)
        : _send(next);
  }

  static bool _mayStillLand(Failure failure) =>
      failure.isUncertain ||
      failure.kind == FailureKind.busy ||
      failure.kind == FailureKind.sessionLost;

  Future<void> _land(
    String id,
    TrackEntry entry, {
    required bool isDone,
  }) async {
    _sent[id] = entry;
    final left = _drafts[id];
    if (isDone || left == null) {
      await _remove(id);
      notify();
    } else {
      await _put(left.basedOn(entry));
    }
  }

  Future<TrackSubmission> _settle(TrackDraft draft, Failure failure) async {
    final latest = _tracks.latestIn(failure);
    if (latest != null && sameTrack(latest.content, draft.content)) {
      await _land(draft.id, latest, isDone: true);
      return const TrackSubmission(TrackSaveResult.saved);
    }
    final earlier = draft.earlier;
    if (latest != null &&
        earlier != null &&
        sameTrack(latest.content, earlier.content)) {
      final next = draft.basedOn(latest, key: _runtime.uuid());
      await _put(next);
      return _send(next);
    }
    if (failure.kind == FailureKind.sessionLost) {
      return TrackSubmission(TrackSaveResult.queued, draft: draft);
    }
    if (failure.isUncertain || failure.kind == FailureKind.busy) {
      _tryLater();
      return TrackSubmission(TrackSaveResult.queued, draft: draft);
    }
    return _stop(draft, switch ((failure.kind, failure.code)) {
      (FailureKind.changed, _) => TrackDraftProblem.changed,
      (FailureKind.notFound, 'track_entry_not_found') => TrackDraftProblem.gone,
      (_, 'project_not_found') => TrackDraftProblem.projectDeleted,
      (_, 'track_limit') => TrackDraftProblem.full,
      _ => TrackDraftProblem.refused,
    }, failure);
  }

  Future<TrackSubmission> _stop(
    TrackDraft draft,
    TrackDraftProblem problem, [
    Failure? failure,
  ]) async {
    final stopped = draft.stopped(problem);
    if (problem != TrackDraftProblem.gone) {
      await _put(stopped);
      return TrackSubmission(
        TrackSaveResult.failed,
        draft: stopped,
        failure: failure,
      );
    }
    _tracks.forget(draft.entry?.id ?? draft.id);
    final kept = stopped.under(_runtime.uuid());
    await _put(kept);
    await _remove(draft.id);
    return TrackSubmission(TrackSaveResult.gone, draft: kept, failure: failure);
  }

  static TrackEntry? _latest(TrackEntry? one, TrackEntry? other) {
    if (one == null || other == null) return one ?? other;
    return compareRevision(one.revision, other.revision) < 0 ? other : one;
  }

  Future<bool> _put(TrackDraft draft) async {
    final lease = _scope.current;
    if (lease == null) return true;
    _drafts[draft.id] = draft;
    notify();
    final isKept = await _then(lease, () async {
      if (!identical(_drafts[draft.id], draft)) return;
      await _files.write(draft.id, draft.encode(lease.accountId));
    });
    if (isKept) {
      _unkept.remove(draft.id);
    } else if (lease.isOpen) {
      _unkept.add(draft.id);
    }
    return isKept;
  }

  Future<void> _remove(String id) {
    final lease = _scope.current;
    if (lease == null || _drafts.remove(id) == null) {
      return Future.value();
    }
    _unkept.remove(id);
    notify();
    return _then(lease, () => _files.remove(id));
  }

  Future<bool> _then(AccountLease lease, Future<void> Function() work) {
    final done = _work.then((_) async {
      if (!lease.isOpen) return true;
      try {
        await work();
        return true;
      } on Object {
        return false;
      }
    });
    _work = done;
    return done;
  }
}
