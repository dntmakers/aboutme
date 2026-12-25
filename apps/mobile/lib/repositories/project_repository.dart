import 'dart:async';
import 'dart:convert';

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
import 'api_caller.dart';
import 'held_requests.dart';
import 'journal_files.dart';
import 'observable.dart';
import 'outcome.dart';
import 'project_gateway.dart';
import 'resume_repository.dart';

const String _listKey = 'projects';

class ProjectRepository extends Observable {
  ProjectRepository({
    required ApiTransport transport,
    required AppStorage storage,
    required String? Function() account,
    required this._resumes,
    this._runtime = const SystemRuntime(),
  }) : _caller = ApiCaller(transport),
       _storage = storage,
       _account = account,
       _journals = FileJournalStore(storage.projectJournals) {
    _gateway = ApiProjectGateway(transport, account, (project, resumeIds) {
      unawaited(_resumes.refreshChanged(resumeIds));
    });
  }

  final ApiCaller _caller;
  final AppStorage _storage;
  final String? Function() _account;
  final ResumeRepository _resumes;
  final EditorRuntime _runtime;
  final JournalStore _journals;
  final HeldRequests _requests = HeldRequests();
  late final ProjectGateway _gateway;
  final Map<String, ProjectQueue> _queues = {};
  final Map<String, void Function()> _watchers = {};
  final Set<String> _screens = {};
  final Set<String> _unreadable = {};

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

  bool takeUnreadable(String projectId) => _unreadable.remove(projectId);

  Iterable<ProjectQueue> get unsent =>
      _queues.values.where((queue) => queue.hasWork);

  Future<void> restore(String accountId) async {
    for (final file in await _storage.projectJournals.readAll()) {
      if (_queues.containsKey(file.key)) continue;
      try {
        _adoptQueue(
          ProjectQueue.restored(
            file.contents ?? '',
            accountId: accountId,
            gateway: _gateway,
            journal: _journals,
            runtime: _runtime,
          ),
        ).start();
      } on Object {
        await _storage.projectJournals.setAside(file.key);
        _unreadable.add(file.key);
      }
    }
    notify();
  }

  Future<Outcome<void>> load() async {
    if (_projects == null) await _loadCached();
    final outcome = await _caller.data(
      const ApiRequest(ApiOperation.listProjects),
      (data) => [
        for (final item in asList(data['projects'], 'projects'))
          LibraryProject(asJson(item)),
      ],
    );
    return outcome.map((projects) {
      for (final project in projects) {
        _queues[project.id]?.adopt(project);
      }
      _set(projects);
    });
  }

  Future<Outcome<ProjectQueue>> open(String projectId) async {
    final known = _queues[projectId];
    if (known != null) {
      unawaited(known.refresh());
      return Done(known);
    }
    if (_projects == null) await _loadCached();
    final listed = find(projectId);
    if (listed != null) {
      final queue = _adoptQueue(_newQueue(listed));
      unawaited(queue.refresh());
      return Done(queue);
    }
    final outcome = await _caller.data(
      ApiRequest(ApiOperation.getProject, path: {'id': projectId}),
      LibraryProject.new,
    );
    return outcome.map((project) {
      _put(project);
      return _adoptQueue(_newQueue(project));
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

  Future<Outcome<Set<String>>> delete(String projectId) async {
    final queue = _queues[projectId];
    final revision = queue?.accepted.revision ?? find(projectId)?.revision;
    if (revision == null) return const Failed(Failure(FailureKind.notFound));
    final outcome = await _requests.send(
      'delete:$projectId',
      build: (key) => ApiRequest(
        ApiOperation.deleteProject,
        path: {'id': projectId},
        ifMatch: revisionTag(revision),
        idempotencyKey: key,
        timeout: writeTimeout,
      ),
      dispatch: (request) => _caller.data(request, changedResumesOf),
    );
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
    String slug,
  ) => replace(projectId, (project) => {...project.content, 'slug': slug});

  Future<Outcome<LibraryProject>> replace(
    String projectId,
    Json Function(LibraryProject accepted) change,
  ) async {
    final queue = _queues[projectId];
    if (queue == null) return const Failed(Failure(FailureKind.notFound));
    if (!await queue.settle()) {
      return const Failed(
        Failure(FailureKind.refused, code: unsentChangesCode),
      );
    }
    final accepted = queue.accepted;
    final body = {'slug': accepted.slug, ...change(accepted)};
    final outcome = await _requests.send(
      'replace:$projectId',
      intent: '${accepted.revision}:${jsonEncode(body)}',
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
    );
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
    _unreadable.clear();
    notify();
  }

  Future<Outcome<LibraryProject>> _create(Json body) async {
    final outcome = await _requests.send(
      'create',
      intent: jsonEncode(body),
      build: (key) => ApiRequest.json(
        ApiOperation.createProject,
        body: body,
        idempotencyKey: key,
      ),
      dispatch: (request) => _caller.data(request, LibraryProject.new),
    );
    if (outcome case Done(:final value)) _put(value);
    return outcome;
  }

  void _adoptChanged(String projectId, Failure failure) {
    if (failure.kind != FailureKind.changed) return;
    final latest = failure.details['project'];
    if (latest is Map<String, Object?>) adopt(LibraryProject(latest));
  }

  ProjectQueue _newQueue(LibraryProject project) => ProjectQueue(
    accepted: project,
    accountId: _account() ?? '',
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
    final queue = _queues[projectId];
    if (queue != null) {
      _drop(projectId);
      await queue.stop();
    }
    await _storage.projectJournals.remove(projectId);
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
    _projects = projects;
    unawaited(
      _storage.cache.write(
        _listKey,
        jsonEncode([for (final project in projects) project.json]),
      ),
    );
    notify();
  }

  Future<void> _loadCached() async {
    final stored = await _storage.cache.read(_listKey);
    if (stored == null || _projects != null) return;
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
