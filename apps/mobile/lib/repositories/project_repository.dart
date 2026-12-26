import 'dart:async';
import 'dart:convert';
import 'dart:io';

import '../api/operation.dart';
import '../api/request.dart';
import '../api/transport.dart';
import '../document/json.dart';
import '../document/project.dart';
import '../document/revision.dart';
import '../editing/journal.dart';
import '../editing/project_queue.dart';
import '../editing/runtime.dart';
import '../storage/app_storage.dart';
import '../storage/keyed_files.dart';
import 'account_lease.dart';
import 'api_caller.dart';
import 'held_requests.dart';
import 'journal_files.dart';
import 'observable.dart';
import 'outcome.dart';
import 'project_gateway.dart';
import 'resume_repository.dart';
import 'unreadable_journals.dart';
import 'unsent_text.dart';

const String _listKey = 'projects';
const Failure _accountLeft = Failure(FailureKind.sessionLost);

class ProjectRepository extends Observable {
  ProjectRepository({
    required ApiTransport transport,
    required AppStorage storage,
    required AccountScope scope,
    required this._resumes,
    this._runtime = const SystemRuntime(),
  }) : _caller = ApiCaller(transport, scope),
       _storage = storage,
       _scope = scope,
       _journals = FileJournalStore(storage.projectJournals),
       unreadable = UnreadableJournals(storage.projectJournals) {
    _gateway = ApiProjectGateway(transport, scope, (project, resumeIds) {
      unawaited(_resumes.refreshChanged(resumeIds));
    });
  }

  final ApiCaller _caller;
  final AppStorage _storage;
  final AccountScope _scope;
  final ResumeRepository _resumes;
  final EditorRuntime _runtime;
  final JournalStore _journals;
  final HeldRequests _requests = HeldRequests();
  late final ProjectGateway _gateway;
  final Map<String, ProjectQueue> _queues = {};
  final Map<String, void Function()> _watchers = {};
  final Set<String> _screens = {};
  final UnreadableJournals unreadable;
  Future<bool> _restored = Future.value(true);

  List<LibraryProject>? _projects;

  List<LibraryProject>? get projects {
    final list = _projects;
    return list == null
        ? null
        : [for (final project in list) _queues[project.id]?.current ?? project];
  }

  ProjectQueue? queueOf(String projectId) => _queues[projectId];

  LibraryProject? find(String projectId) =>
      projects?.where((project) => project.id == projectId).firstOrNull;

  String get allUnsentText => [
    for (final queue in unsent)
      unsentProjectText(queue.current.name, queue.unsent),
  ].join('\n\n');

  Future<void> dismissUnreadable(String projectId) async {
    await unreadable.dismiss(projectId);
    notify();
  }

  Future<Set<String>> keptIds() async => {
    for (final queue in unsent) queue.accepted.id,
    ...await _storage.projectJournals.keys(),
  };

  Iterable<ProjectQueue> get unsent =>
      _queues.values.where((queue) => queue.hasWork);

  Future<void> restore() => _restored = _restore(_scope.current);

  Future<bool> _restore(AccountLease? lease) async {
    if (lease == null) return false;
    try {
      await unreadable.restore();
      for (final file in await _storage.projectJournals.readAll()) {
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
    final ProjectQueue queue;
    try {
      queue = ProjectQueue.restored(
        file.contents ?? '',
        accountId: lease.accountId,
        gateway: _gateway,
        journal: _journals,
        runtime: _runtime,
      );
      if (queue.accepted.id != file.key) {
        throw const JsonShapeException('journal names another project');
      }
    } on OtherAccountJournal {
      return _storage.projectJournals.remove(file.key);
    } on Object {
      return unreadable.setAside(file);
    }
    _adoptQueue(queue).start();
  }

  Future<Outcome<void>> load() async {
    final lease = _scope.current;
    if (_projects == null) await _loadCached(lease);
    final outcome = (await _caller.data(
      const ApiRequest(ApiOperation.listProjects),
      (data) => [
        for (final item in asList(data['projects'], 'projects'))
          LibraryProject(asJson(item)),
      ],
    )).within(lease);
    return outcome.map((projects) {
      for (final project in projects) {
        _queues[project.id]?.adopt(project);
      }
      _set(projects);
    });
  }

  Future<Outcome<ProjectQueue>> open(String projectId) async {
    final lease = _scope.current;
    final isRestored = await _restored;
    if (!lease.holds) return const Failed(_accountLeft);
    if (!isRestored) return const Failed(Failure(FailureKind.unexpected));
    if (_projects == null) await _loadCached(lease);
    if (!lease.holds) return const Failed(_accountLeft);
    final known = _queues[projectId];
    if (known != null) {
      unawaited(known.refresh());
      return Done(known);
    }
    final listed = find(projectId);
    if (listed != null) {
      final queue = _adoptQueue(_newQueue(listed, lease!));
      unawaited(queue.refresh());
      return Done(queue);
    }
    final outcome = (await _caller.data(
      ApiRequest(ApiOperation.getProject, path: {'id': projectId}),
      LibraryProject.new,
    )).within(lease);
    return outcome.map((project) {
      _put(project);
      return _adoptQueue(_newQueue(project, lease!));
    });
  }

  void retain(String projectId) => _screens.add(projectId);

  void release(String projectId) {
    _screens.remove(projectId);
    _retire(projectId);
  }

  Future<Outcome<LibraryProject>> create({
    required String name,
    required String language,
  }) => _create({
    'defaultLanguage': language,
    'text': {
      language: {'name': name},
    },
  });

  Future<Outcome<LibraryProject>> createFrom(Json content) => _create(content);

  Future<Outcome<Set<String>>> delete(
    String projectId, {
    bool isResend = false,
  }) async {
    final queue = _queues[projectId];
    final revision = queue?.accepted.revision ?? find(projectId)?.revision;
    if (revision == null) return const Failed(Failure(FailureKind.notFound));
    final lease = _scope.current;
    final outcome = (await _requests.send(
      'delete:$projectId',
      isResend: isResend,
      build: (key) => ApiRequest(
        ApiOperation.deleteProject,
        path: {'id': projectId},
        ifMatch: revisionTag(revision),
        idempotencyKey: key,
        timeout: writeTimeout,
      ),
      dispatch: (request) => _caller.data(request, changedResumesOf),
    )).within(lease);
    switch (outcome) {
      case Done(:final value):
        await _remove(projectId);
        unawaited(_resumes.refreshChanged(value));
      case Failed(:final failure):
        _adoptChanged(projectId, failure);
    }
    return outcome;
  }

  Future<Outcome<LibraryProject>> changeAddress(
    String projectId,
    String slug, {
    bool isResend = false,
  }) => replace(
    projectId,
    (project) => {...project.content, 'slug': slug},
    isResend: isResend,
  );

  Future<Outcome<LibraryProject>> replace(
    String projectId,
    Json Function(LibraryProject accepted) change, {
    bool isResend = false,
  }) async {
    final lease = _scope.current;
    final queue = _queues[projectId];
    if (queue == null) return const Failed(Failure(FailureKind.notFound));
    if (!await queue.settle()) {
      return const Failed(
        Failure(FailureKind.refused, code: unsentChangesCode),
      );
    }
    final accepted = queue.accepted;
    final body = {'slug': accepted.slug, ...change(accepted)};
    final outcome = (await _requests.send(
      'replace:$projectId',
      intent: '${accepted.revision}:${jsonEncode(body)}',
      isResend: isResend,
      build: (key) => ApiRequest.json(
        ApiOperation.replaceProject,
        path: {'id': projectId},
        body: body,
        ifMatch: revisionTag(accepted.revision),
        idempotencyKey: key,
      ),
      dispatch: (request) => _caller.data(
        request,
        (data) => (
          project: LibraryProject(asJson(data['project'], 'project')),
          resumes: changedResumesOf(data),
        ),
      ),
    )).within(lease);
    switch (outcome) {
      case Done(:final value):
        queue.adopt(value.project);
        _put(value.project);
        unawaited(_resumes.refreshChanged(value.resumes));
      case Failed(:final failure):
        _adoptChanged(projectId, failure);
    }
    return outcome.map((value) => value.project);
  }

  void adopt(LibraryProject project) {
    _queues[project.id]?.adopt(project);
    _put(project);
  }

  Future<void> dropped(String projectId) => _remove(projectId);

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
    _projects = null;
    _requests.clear();
    unreadable.clear();
    notify();
  }

  Future<Outcome<LibraryProject>> _create(Json body) async {
    final lease = _scope.current;
    final outcome = (await _requests.send(
      'create',
      intent: jsonEncode(body),
      build: (key) => ApiRequest.json(
        ApiOperation.createProject,
        body: body,
        idempotencyKey: key,
      ),
      dispatch: (request) => _caller.data(request, LibraryProject.new),
    )).within(lease);
    if (outcome case Done(:final value)) _put(value);
    return outcome;
  }

  void _adoptChanged(String projectId, Failure failure) {
    if (failure.kind != FailureKind.changed) return;
    final latest = failure.details['project'];
    if (latest is Map<String, Object?>) adopt(LibraryProject(latest));
  }

  ProjectQueue _newQueue(LibraryProject project, AccountLease lease) =>
      ProjectQueue(
        accepted: project,
        accountId: lease.accountId,
        gateway: _gateway,
        journal: _journals,
        runtime: _runtime,
      );

  ProjectQueue _adoptQueue(ProjectQueue queue) {
    final id = queue.accepted.id;
    final known = _queues[id];
    if (known != null) return known;
    void watch() => _queueChanged(queue);
    _queues[id] = queue;
    _watchers[id] = watch;
    queue.addListener(watch);
    return queue;
  }

  void _queueChanged(ProjectQueue queue) {
    final accepted = queue.accepted;
    final listed = _projects
        ?.where((project) => project.id == accepted.id)
        .firstOrNull;
    if (listed != null &&
        compareRevision(accepted.revision, listed.revision) > 0) {
      _put(accepted);
    }
    notify();
    if (queue.isSettled) scheduleMicrotask(() => _retire(accepted.id));
  }

  void _retire(String projectId) {
    final queue = _queues[projectId];
    if (queue == null || _screens.contains(projectId) || !queue.isSettled) {
      return;
    }
    _drop(projectId);
    unawaited(queue.stop());
  }

  void _drop(String projectId) {
    final queue = _queues.remove(projectId);
    final watcher = _watchers.remove(projectId);
    if (queue != null && watcher != null) queue.removeListener(watcher);
  }

  Future<void> _remove(String projectId) async {
    final lease = _scope.current;
    final queue = _queues[projectId];
    if (queue != null) {
      _drop(projectId);
      await queue.stop();
    }
    await _storage.projectJournals.remove(projectId);
    if (!lease.holds) return;
    final list = _projects;
    if (list != null) {
      _set([
        for (final project in list)
          if (project.id != projectId) project,
      ]);
    }
  }

  void _put(LibraryProject project) {
    final list = _projects;
    if (list == null) return;
    final known = list.any((item) => item.id == project.id);
    _set([
      if (!known) project,
      for (final item in list) item.id == project.id ? project : item,
    ]);
  }

  void _set(List<LibraryProject> projects) {
    final account = _scope.current?.accountId;
    if (account == null) return;
    _projects = projects;
    unawaited(
      _storage.cache.write(
        account,
        _listKey,
        jsonEncode([for (final project in projects) project.json]),
      ),
    );
    notify();
  }

  Future<void> _loadCached(AccountLease? lease) async {
    if (lease == null) return;
    final stored = await _storage.cache.read(lease.accountId, _listKey);
    if (!lease.isOpen || stored == null || _projects != null) return;
    try {
      _projects = [
        for (final item in asList(jsonDecode(stored)))
          LibraryProject(asJson(item)),
      ];
      notify();
    } on Object {
      await _storage.cache.remove(_listKey);
    }
  }
}
