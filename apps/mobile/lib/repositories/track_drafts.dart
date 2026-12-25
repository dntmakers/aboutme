import 'dart:async';
import 'dart:convert';

import '../editing/runtime.dart';
import '../storage/keyed_files.dart';
import 'account_lease.dart';
import 'observable.dart';
import 'outcome.dart';
import 'track.dart';
import 'track_draft.dart';
import 'track_repository.dart';

enum TrackSaveResult { saved, queued, gone, failed }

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
  Future<void> _work = Future.value();
  Future<void> _turn = Future.value();
  bool _isWaking = false;
  Cancel? _retry;
  int _failures = 0;

  List<TrackDraft> get all =>
      _drafts.values.toList()
        ..sort((left, right) => right.updatedAt.compareTo(left.updatedAt));

  TrackDraft? find(String id) => _drafts[id];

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

  void keep(String id, TrackContent content, {TrackEntry? entry}) {
    final known = _drafts[id];
    if (known?.isQueued ?? false) return;
    unawaited(
      _put(
        TrackDraft(
          id: id,
          content: content,
          updatedAt: _runtime.now(),
          entry: entry,
          problem: known?.problem,
        ),
      ),
    );
  }

  Future<void> discard(String id) => _remove(id);

  TrackDraft? reopen(String id) {
    final draft = _drafts[id];
    if (draft == null || !draft.isQueued || draft.isUncertainCreate) {
      return draft;
    }
    final open = draft.under(id);
    unawaited(_put(open));
    return open;
  }

  Future<TrackSubmission> submit(
    String id,
    TrackContent content, {
    TrackEntry? entry,
    bool isOffline = false,
  }) async {
    final queueId = id == newTrackId ? _runtime.uuid() : id;
    final draft = TrackDraft(
      id: queueId,
      content: content,
      updatedAt: _runtime.now(),
      entry: entry,
      key: _runtime.uuid(),
    );
    await _put(draft);
    if (id != queueId) await _remove(id);
    if (isOffline) return TrackSubmission(TrackSaveResult.queued, draft: draft);
    final sent = await _alone(
      () async => identical(_drafts[queueId], draft)
          ? await _send(draft)
          : TrackSubmission(
              _drafts.containsKey(queueId)
                  ? TrackSaveResult.queued
                  : TrackSaveResult.saved,
            ),
    );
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
    notify();
    await _work;
  }

  Future<void> _sendAll() async {
    for (final draft in all.reversed.toList()) {
      if (!draft.isQueued || !identical(_drafts[draft.id], draft)) continue;
      final sent = await _send(draft);
      if (sent.result == TrackSaveResult.queued) return;
    }
  }

  Future<TrackSubmission> _send(TrackDraft draft) async {
    final lease = _scope.current;
    const waiting = TrackSubmission(TrackSaveResult.queued);
    if (!lease.holds) return waiting;
    final now = _runtime.now();
    final entry = draft.entry;
    final started = draft.sentAt;
    if (entry == null &&
        started != null &&
        now.difference(started) >= retryWindow) {
      return _stop(draft, TrackDraftProblem.uncertain);
    }
    final sent = draft.sent(now);
    await _put(sent);
    if (!lease.holds) return waiting;
    final outcome = entry == null
        ? await _tracks.create(sent.content, key: sent.key)
        : await _tracks.replace(entry, sent.content, key: sent.key);
    if (!lease.holds) return waiting;
    final isReplaced = !identical(_drafts[draft.id], sent);
    switch (outcome) {
      case Done():
        _settled();
        if (!isReplaced) await _remove(draft.id);
        return const TrackSubmission(TrackSaveResult.saved);
      case Failed(:final failure):
        return isReplaced ? waiting : _settle(sent, failure);
    }
  }

  Future<TrackSubmission> _settle(TrackDraft draft, Failure failure) async {
    final latest = _tracks.latestIn(failure);
    if (latest != null && _same(latest.content, draft.content)) {
      await _remove(draft.id);
      return const TrackSubmission(TrackSaveResult.saved);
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
    _tracks.forget(draft.id);
    final kept = stopped.under(_runtime.uuid());
    await _put(kept);
    await _remove(draft.id);
    return TrackSubmission(TrackSaveResult.gone, draft: kept, failure: failure);
  }

  static bool _same(TrackContent one, TrackContent other) =>
      jsonEncode(one.toJson()) == jsonEncode(other.toJson());

  Future<void> _put(TrackDraft draft) {
    final lease = _scope.current;
    if (lease == null) return Future.value();
    _drafts[draft.id] = draft;
    notify();
    return _then(lease, () async {
      if (!identical(_drafts[draft.id], draft)) return;
      await _files.write(draft.id, draft.encode(lease.accountId));
    });
  }

  Future<void> _remove(String id) {
    final lease = _scope.current;
    if (lease == null || _drafts.remove(id) == null) {
      return Future.value();
    }
    notify();
    return _then(lease, () => _files.remove(id));
  }

  Future<void> _then(AccountLease lease, Future<void> Function() work) =>
      _work = _work
          .then((_) async {
            if (lease.isOpen) await work();
          })
          .catchError((Object _) {});
}
