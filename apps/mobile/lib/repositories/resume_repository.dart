import 'dart:async';
import 'dart:convert';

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
import 'api_caller.dart';
import 'held_requests.dart';
import 'journal_files.dart';
import 'observable.dart';
import 'outcome.dart';
import 'resume_gateway.dart';
import 'unsent_text.dart';

const String unsentChangesCode = 'unsent_changes';
const String _listKey = 'resumes';

String _cacheKey(String resumeId) => 'resume-$resumeId';

class ResumeRepository extends Observable {
  ResumeRepository({
    required ApiTransport transport,
    required AppStorage storage,
    required String? Function() account,
    this._runtime = const SystemRuntime(),
  }) : _caller = ApiCaller(transport),
       _storage = storage,
       _account = account,
       _gateway = ApiResumeGateway(transport, account),
       _journals = FileJournalStore(storage.journals);

  final ApiCaller _caller;
  final AppStorage _storage;
  final String? Function() _account;
  final EditorRuntime _runtime;
  final ResumeGateway _gateway;
  final JournalStore _journals;
  final HeldRequests _requests = HeldRequests();

  final Map<String, ResumeQueue> _queues = {};
  final Map<String, void Function()> _watchers = {};
  final Map<String, int> _screens = {};
  final Map<String, String> _cached = {};
  final Set<String> _unreadable = {};
  final Map<String, Future<Outcome<ResumeQueue>>> _opening = {};

  List<ResumeSummary>? _summaries;
  bool _isUnsupported = false;

  List<ResumeSummary>? get summaries => _summaries;

  bool get isUnsupported =>
      _isUnsupported || _queues.values.any((queue) => queue.isUnsupported);

  Iterable<ResumeQueue> get openQueues => _queues.values;

  ResumeQueue? queueOf(String resumeId) => _queues[resumeId];

  bool takeUnreadable(String resumeId) => _unreadable.remove(resumeId);

  Iterable<ResumeQueue> get unsent =>
      _queues.values.where((queue) => queue.hasWork);

  String get allUnsentText => [
    for (final queue in unsent)
      unsentText(queue.current.metadata.title, queue.unsent),
  ].join('\n\n');

  Future<List<String>> storedJournalIds() async => [
    for (final file in await _storage.journals.readAll()) file.key,
  ];

  Future<void> restore(String accountId) async {
    for (final file in await _storage.journals.readAll()) {
      if (_queues.containsKey(file.key)) continue;
      final StoredJournal stored;
      try {
        stored = StoredJournal.decode(file.contents ?? '');
      } on Object {
        await _storage.journals.setAside(file.key);
        _unreadable.add(file.key);
        continue;
      }
      if (stored.accountId != accountId ||
          stored.record.accepted.metadata.id != file.key) {
        continue;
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
    notify();
  }

  Future<Outcome<void>> load() async {
    if (_summaries == null) await _loadCachedList();
    final outcome = await _caller.list(
      const ApiRequest(ApiOperation.listResumes),
      ResumeSummary.fromJson,
    );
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
    return _opening[resumeId] ??= _open(resumeId).whenComplete(() {
      unawaited(_opening.remove(resumeId));
    });
  }

  Future<bool> isCached(String resumeId) async =>
      _queues.containsKey(resumeId) || await _readCached(resumeId) != null;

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
    final body = {'title': title, 'lng': ?lng};
    final outcome = await _requests.send(
      'create',
      intent: jsonEncode(body),
      build: (key) => ApiRequest.json(
        ApiOperation.createResume,
        body: body,
        idempotencyKey: key,
      ),
      dispatch: (request) => _caller.call(request, acceptedOf),
    );
    return outcome.map((accepted) {
      _putSummary(accepted.summary);
      return _adoptQueue(_newQueue(accepted));
    });
  }

  void abandonCreate() => _requests.forget('create');

  Future<Outcome<void>> delete(ResumeSummary summary) async {
    final revision = _queues[summary.id]?.accepted.revision ?? summary.revision;
    final outcome = await _requests.send(
      'delete:${summary.id}',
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
    final queue = _queues[resumeId];
    if (queue != null) {
      _drop(resumeId);
      await queue.stop();
    }
    await _storage.journals.remove(resumeId);
    await _storage.cache.remove(_cacheKey(resumeId));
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
  }) => _exclusively(resumeId, (queue, accepted) async {
    final outcome = await _requests.send(
      '$name:$resumeId',
      intent: intent,
      build: (key) => build(accepted, key),
      dispatch: (request) => _caller.call(request, acceptedOf),
    );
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
    _unreadable.clear();
    _requests.clear();
    _isUnsupported = false;
    notify();
  }

  Future<Outcome<ResumeQueue>> _open(String resumeId) async {
    final cached = await _readCached(resumeId);
    if (cached != null) {
      final queue = _adoptQueue(_newQueue(cached));
      unawaited(queue.refresh(unconditional: true));
      return Done(queue);
    }
    final result = await _gateway.read(resumeId);
    final raced = _queues[resumeId];
    if (raced != null) return Done(raced);
    switch (result) {
      case ReadComplete(:final accepted):
        _putSummary(accepted.summary);
        return Done(_adoptQueue(_newQueue(accepted)));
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

  ResumeQueue _newQueue(AcceptedResume accepted) => ResumeQueue(
    accepted: accepted,
    accountId: _account() ?? '',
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

  Future<AcceptedResume?> _readCached(String resumeId) async {
    final stored = await _storage.cache.read(_cacheKey(resumeId));
    if (stored == null) return null;
    try {
      return AcceptedResume.fromJson(asJson(jsonDecode(stored)));
    } on Object {
      await _storage.cache.remove(_cacheKey(resumeId));
      return null;
    }
  }

  Future<void> _loadCachedList() async {
    final stored = await _storage.cache.read(_listKey);
    if (stored == null || _summaries != null) return;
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
    _summaries = summaries;
    unawaited(
      _storage.cache.write(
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
