import 'dart:async';
import 'dart:convert';
import 'dart:io';

import '../api/operation.dart';
import '../api/request.dart';
import '../api/transport.dart';
import '../document/document_view.dart';
import '../document/json.dart';
import '../document/resume.dart';
import '../document/revision.dart';
import '../editing/gateway.dart';
import '../editing/journal.dart';
import '../editing/resume_queue.dart';
import '../editing/runtime.dart';
import '../storage/app_storage.dart';
import '../storage/keyed_files.dart';
import 'account_lease.dart';
import 'api_caller.dart';
import 'held_requests.dart';
import 'journal_files.dart';
import 'observable.dart';
import 'outcome.dart';
import 'resume_gateway.dart';
import 'unreadable_journals.dart';
import 'unsent_text.dart';

const String unsentChangesCode = 'unsent_changes';
const String _listKey = 'resumes';
const Failure _accountLeft = Failure(FailureKind.sessionLost);

String _cacheKey(String resumeId) => 'resume-$resumeId';

class ResumeRepository extends Observable {
  ResumeRepository({
    required ApiTransport transport,
    required AppStorage storage,
    required AccountScope scope,
    this._runtime = const SystemRuntime(),
  }) : _caller = ApiCaller(transport, scope),
       _storage = storage,
       _scope = scope,
       _gateway = ApiResumeGateway(transport, scope),
       _journals = FileJournalStore(storage.journals),
       unreadable = UnreadableJournals(storage.journals);

  final ApiCaller _caller;
  final AppStorage _storage;
  final AccountScope _scope;
  final EditorRuntime _runtime;
  final ResumeGateway _gateway;
  final JournalStore _journals;
  final HeldRequests _requests = HeldRequests();

  final Map<String, ResumeQueue> _queues = {};
  final Map<String, void Function()> _watchers = {};
  final Map<String, int> _screens = {};
  final Map<String, String> _cached = {};
  final UnreadableJournals unreadable;
  Future<bool> _restored = Future.value(true);
  final Map<String, Future<Outcome<ResumeQueue>>> _opening = {};

  List<ResumeSummary>? _summaries;
  bool _isUnsupported = false;

  Future<void> Function(String resumeId) forgetCopies = _nothing;

  static Future<void> _nothing(String resumeId) async {}

  List<ResumeSummary>? get summaries => _summaries;

  bool get isUnsupported =>
      _isUnsupported || _queues.values.any((queue) => queue.isUnsupported);

  Iterable<ResumeQueue> get openQueues => _queues.values;

  ResumeQueue? queueOf(String resumeId) => _queues[resumeId];

  Future<void> dismissUnreadable(String resumeId) async {
    await unreadable.dismiss(resumeId);
    notify();
  }

  Iterable<ResumeQueue> get unsent =>
      _queues.values.where((queue) => queue.hasWork);

  String get allUnsentText => [
    for (final queue in unsent)
      unsentText(queue.current.metadata.title, queue.unsent),
  ].join('\n\n');

  Future<Set<String>> keptIds() async => {
    for (final queue in unsent) queue.resumeId,
    ...await _storage.journals.keys(),
  };

  Future<void> restore() => _restored = _restore(_scope.current);

  Future<bool> _restore(AccountLease? lease) async {
    if (lease == null) return false;
    try {
      await unreadable.restore();
      for (final file in await _storage.journals.readAll()) {
        if (!lease.isOpen) return false;
        await _restoreJournal(file, lease);
      }
    } on FileSystemException {
      return false;
    }
    if (!lease.isOpen) return false;
    notify();
    return true;
  }

  Future<void> _restoreJournal(StoredFile file, AccountLease lease) async {
    final StoredJournal stored;
    try {
      stored = StoredJournal.decode(file.contents ?? '');
      if (stored.record.accepted.metadata.id != file.key) {
        throw const JsonShapeException('journal names another resume');
      }
    } on Object {
      return unreadable.setAside(file);
    }
    if (stored.accountId != lease.accountId) {
      return _storage.journals.remove(file.key);
    }
    _adoptQueue(
      ResumeQueue.restored(
        stored,
        gateway: _gateway,
        journal: _journals,
        runtime: _runtime,
      ),
    ).start();
  }

  Future<Outcome<void>> load() async {
    final lease = _scope.current;
    if (_summaries == null) await _loadCachedList(lease);
    final outcome = (await _caller.list(
      const ApiRequest(ApiOperation.listResumes),
      ResumeSummary.fromJson,
    )).within(lease);
    switch (outcome) {
      case Done(:final value):
        _setSummaries(value);
        return const Done(null);
      case Failed(:final failure):
        _noteUnsupported(failure);
        return Failed(failure);
    }
  }

  Future<Outcome<ResumeQueue>> open(String resumeId) {
    final known = _queues[resumeId];
    if (known != null) {
      unawaited(known.refresh());
      return Future.value(Done(known));
    }
    final running = _opening[resumeId];
    if (running != null) return running;
    late final Future<Outcome<ResumeQueue>> opening;
    opening = _open(resumeId, _scope.current).whenComplete(() {
      if (identical(_opening[resumeId], opening)) {
        unawaited(_opening.remove(resumeId));
      }
    });
    return _opening[resumeId] = opening;
  }

  Future<bool> isCached(String resumeId) async {
    final lease = _scope.current;
    if (lease == null) return false;
    return _queues.containsKey(resumeId) ||
        await _readCached(resumeId, lease) != null;
  }

  void retain(String resumeId) =>
      _screens.update(resumeId, (count) => count + 1, ifAbsent: () => 1);

  void release(String resumeId) {
    final left = (_screens[resumeId] ?? 1) - 1;
    if (left > 0) {
      _screens[resumeId] = left;
    } else {
      _screens.remove(resumeId);
      _retire(resumeId);
    }
  }

  bool get hasUncertainCreate => _requests.holds('create');

  Future<Outcome<ResumeQueue>> create({
    required String title,
    required String? lng,
  }) async {
    final lease = _scope.current;
    final isRestored = await _restored;
    if (!lease.holds) return const Failed(_accountLeft);
    if (!isRestored) return const Failed(Failure(FailureKind.unexpected));
    final body = {'title': title, 'lng': ?lng};
    final outcome = (await _requests.send(
      'create',
      intent: jsonEncode(body),
      build: (key) => ApiRequest.json(
        ApiOperation.createResume,
        body: body,
        idempotencyKey: key,
      ),
      dispatch: (request) => _caller.call(request, acceptedOf),
    )).within(lease);
    return outcome.map((accepted) {
      _putSummary(accepted.summary);
      return _adoptQueue(_newQueue(accepted, lease!));
    });
  }

  void abandonCreate() => _requests.forget('create');

  Future<Outcome<void>> delete(
    ResumeSummary summary, {
    bool isResend = false,
  }) async {
    final revision = _queues[summary.id]?.accepted.revision ?? summary.revision;
    final outcome = await _requests.send(
      'delete:${summary.id}',
      isResend: isResend,
      build: (key) => ApiRequest(
        ApiOperation.deleteResume,
        path: {'id': summary.id},
        ifMatch: revisionTag(revision),
        idempotencyKey: key,
        timeout: writeTimeout,
      ),
      dispatch: _caller.done,
    );
    if (outcome is Done<void>) await forgetResume(summary.id);
    return outcome;
  }

  Future<void> forgetResume(String resumeId) async {
    final lease = _scope.current;
    final queue = _queues[resumeId];
    if (queue != null) {
      _drop(resumeId);
      await queue.stop();
    }
    await _storage.journals.remove(resumeId);
    await _storage.cache.remove(_cacheKey(resumeId));
    await forgetCopies(resumeId);
    if (!lease.holds) return;
    final list = _summaries;
    if (list != null) {
      _setSummaries([
        for (final summary in list)
          if (summary.id != resumeId) summary,
      ]);
    }
    notify();
  }

  Future<Outcome<AcceptedResume>> changeDirectly(
    String resumeId, {
    required String name,
    required ApiRequest Function(AcceptedResume accepted, String key) build,
    String intent = '',
    bool isResend = false,
  }) => _exclusively(resumeId, (queue, accepted) async {
    final lease = _scope.current;
    final outcome = (await _requests.send(
      '$name:$resumeId',
      intent: intent,
      isResend: isResend,
      build: (key) => build(accepted, key),
      dispatch: (request) => _caller.call(request, acceptedOf),
    )).within(lease);
    switch (outcome) {
      case Done(:final value):
        queue.adopt(value);
      case Failed(:final failure):
        _noteUnsupported(failure);
        if (failure.kind == FailureKind.changed) {
          await queue.refresh(unconditional: true);
        }
    }
    return outcome;
  });

  Future<Outcome<void>> deletePhoto(String resumeId) =>
      _exclusively(resumeId, (queue, accepted) async {
        final outcome = await _requests.send(
          'photo-delete:$resumeId',
          build: (key) => ApiRequest(
            ApiOperation.deleteResumePhoto,
            path: {'id': resumeId},
            ifMatch: revisionTag(accepted.revision),
            idempotencyKey: key,
            timeout: writeTimeout,
          ),
          dispatch: _caller.done,
        );
        await queue.refresh(unconditional: true);
        return outcome;
      });

  Future<Outcome<T>> _exclusively<T>(
    String resumeId,
    Future<Outcome<T>> Function(ResumeQueue queue, AcceptedResume accepted)
    action,
  ) async {
    final queue = _queues[resumeId];
    if (queue == null) return const Failed(Failure(FailureKind.notFound));
    try {
      return await queue.runExclusive((accepted) => action(queue, accepted));
    } on QueueBusyException {
      return const Failed(
        Failure(FailureKind.refused, code: unsentChangesCode),
      );
    }
  }

  Future<Outcome<ApiResponse>> readPhoto(String resumeId) => _caller.call(
    ApiRequest(ApiOperation.getResumePhoto, path: {'id': resumeId}),
    (response) => response,
  );

  Future<void> refreshChanged(Iterable<String> resumeIds) async {
    await Future.wait([
      for (final id in resumeIds)
        if (_queues[id] case final ResumeQueue queue) queue.refresh(),
    ]);
  }

  Future<ReadResult?> poll(String resumeId, {bool unconditional = false}) =>
      _queues[resumeId]?.refresh(unconditional: unconditional) ??
      Future.value();

  Future<void> flushAll() =>
      Future.wait([for (final queue in _queues.values) queue.settle()]);

  void wake() {
    for (final queue in unsent) {
      unawaited(queue.retry());
    }
  }

  void loseSession() {
    for (final queue in _queues.values) {
      queue.loseSession();
    }
  }

  Future<void> resumeSession() async {
    for (final queue in [..._queues.values]) {
      unawaited(queue.resumeSession());
    }
  }

  Future<void> close() async {
    final queues = [..._queues.values];
    [..._queues.keys].forEach(_drop);
    await Future.wait([for (final queue in queues) queue.stop()]);
    _summaries = null;
    _cached.clear();
    _opening.clear();
    unreadable.clear();
    _requests.clear();
    _isUnsupported = false;
    notify();
  }

  Future<Outcome<ResumeQueue>> _open(
    String resumeId,
    AccountLease? lease,
  ) async {
    final isRestored = await _restored;
    if (!lease.holds) return const Failed(_accountLeft);
    if (!isRestored) return const Failed(Failure(FailureKind.unexpected));
    final restored = _queues[resumeId];
    if (restored != null) {
      unawaited(restored.refresh());
      return Done(restored);
    }
    final cached = await _readCached(resumeId, lease!);
    if (!lease.isOpen) return const Failed(_accountLeft);
    if (cached != null) {
      final queue = _adoptQueue(_newQueue(cached, lease));
      unawaited(queue.refresh(unconditional: true));
      return Done(queue);
    }
    final result = await _gateway.read(resumeId);
    if (!lease.isOpen) return const Failed(_accountLeft);
    final raced = _queues[resumeId];
    if (raced != null) return Done(raced);
    switch (result) {
      case ReadComplete(:final accepted):
        _putSummary(accepted.summary);
        return Done(_adoptQueue(_newQueue(accepted, lease)));
      case ReadGone():
        return const Failed(Failure(FailureKind.notFound));
      case ReadSessionLost():
        return const Failed(Failure(FailureKind.sessionLost));
      case ReadUnsupported():
        _isUnsupported = true;
        notify();
        return const Failed(Failure(FailureKind.unsupported));
      case ReadUnchanged():
        return const Failed(Failure(FailureKind.unexpected));
      case ReadFailed(:final transport, :final retryAfter):
        return Failed(
          Failure(
            transport ? FailureKind.offline : FailureKind.unexpected,
            retryAfter: retryAfter,
          ),
        );
    }
  }

  ResumeQueue _newQueue(AcceptedResume accepted, AccountLease lease) =>
      ResumeQueue(
        accepted: accepted,
        accountId: lease.accountId,
        gateway: _gateway,
        journal: _journals,
        runtime: _runtime,
      );

  ResumeQueue _adoptQueue(ResumeQueue queue) {
    final id = queue.resumeId;
    final known = _queues[id];
    if (known != null) return known;
    void watch() => _queueChanged(queue);
    _queues[id] = queue;
    _watchers[id] = watch;
    queue.addListener(watch);
    _queueChanged(queue);
    return queue;
  }

  void _queueChanged(ResumeQueue queue) {
    final accepted = queue.accepted;
    if (_cached[queue.resumeId] != accepted.revision) {
      _cached[queue.resumeId] = accepted.revision;
      unawaited(
        _storage.cache.write(
          queue.accountId,
          _cacheKey(queue.resumeId),
          jsonEncode(accepted.toJson()),
        ),
      );
      _putSummary(accepted.summary, onlyKnown: true);
    }
    notify();
    if (queue.isSettled) {
      scheduleMicrotask(() => _retire(queue.resumeId));
    }
  }

  void _retire(String resumeId) {
    final queue = _queues[resumeId];
    if (queue == null || _screens.containsKey(resumeId) || !queue.isSettled) {
      return;
    }
    _drop(resumeId);
    unawaited(queue.stop());
  }

  void _drop(String resumeId) {
    final queue = _queues.remove(resumeId);
    final watcher = _watchers.remove(resumeId);
    if (queue != null && watcher != null) queue.removeListener(watcher);
  }

  Future<AcceptedResume?> _readCached(
    String resumeId,
    AccountLease lease,
  ) async {
    final stored = await _storage.cache.read(
      lease.accountId,
      _cacheKey(resumeId),
    );
    if (stored == null) return null;
    try {
      return AcceptedResume.fromJson(asJson(jsonDecode(stored)));
    } on Object {
      await _storage.cache.remove(_cacheKey(resumeId));
      return null;
    }
  }

  Future<void> _loadCachedList(AccountLease? lease) async {
    if (lease == null) return;
    final stored = await _storage.cache.read(lease.accountId, _listKey);
    if (!lease.isOpen || stored == null || _summaries != null) return;
    try {
      _summaries = [
        for (final item in asList(jsonDecode(stored)))
          ResumeSummary.fromJson(asJson(item)),
      ];
      notify();
    } on Object {
      await _storage.cache.remove(_listKey);
    }
  }

  void _putSummary(ResumeSummary summary, {bool onlyKnown = false}) {
    final list = _summaries;
    if (list == null) return;
    final known = list.where((item) => item.id == summary.id).firstOrNull;
    if (known == null) {
      if (!onlyKnown) _setSummaries([...list, summary]);
      return;
    }
    if (compareRevision(summary.revision, known.revision) < 0) return;
    _setSummaries([
      for (final item in list) item.id == summary.id ? summary : item,
    ]);
  }

  void _setSummaries(List<ResumeSummary> summaries) {
    final account = _scope.current?.accountId;
    if (account == null) return;
    _summaries = summaries;
    unawaited(
      _storage.cache.write(
        account,
        _listKey,
        jsonEncode([for (final summary in summaries) summary.toJson()]),
      ),
    );
    notify();
  }

  void _noteUnsupported(Failure failure) {
    if (failure.kind != FailureKind.unsupported) return;
    _isUnsupported = true;
    notify();
  }
}

String? photoKeyOf(ResumeSnapshot resume) =>
    photoOf(resume.document)?['key'] as String?;
