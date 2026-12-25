import 'dart:async';
import 'dart:convert';

import '../api/operation.dart';
import '../api/request.dart';
import '../api/transport.dart';
import '../document/revision.dart';
import 'account_lease.dart';
import 'api_caller.dart';
import 'held_requests.dart';
import 'observable.dart';
import 'outcome.dart';
import 'track.dart';

const int _pageSize = 50;

const OperationTable trackOperations = OperationTable({
  'listTrackEntries': OperationShape(
    id: 'listTrackEntries',
    method: 'GET',
    path: '/tracks',
    needsSession: true,
    successStatuses: [200],
  ),
  'createTrackEntry': OperationShape(
    id: 'createTrackEntry',
    method: 'POST',
    path: '/tracks',
    needsSession: true,
    successStatuses: [201],
    requestMediaType: 'application/json',
  ),
  'getTrackEntry': OperationShape(
    id: 'getTrackEntry',
    method: 'GET',
    path: '/tracks/{id}',
    needsSession: true,
    successStatuses: [200],
  ),
  'replaceTrackEntry': OperationShape(
    id: 'replaceTrackEntry',
    method: 'PUT',
    path: '/tracks/{id}',
    needsSession: true,
    successStatuses: [200],
    requestMediaType: 'application/json',
  ),
  'deleteTrackEntry': OperationShape(
    id: 'deleteTrackEntry',
    method: 'DELETE',
    path: '/tracks/{id}',
    needsSession: true,
    successStatuses: [200],
  ),
});

class TrackRepository extends Observable {
  TrackRepository(ApiTransport transport, this._scope)
    : _caller = ApiCaller(transport, _scope);

  final AccountScope _scope;
  final ApiCaller _caller;
  final HeldRequests _requests = HeldRequests();
  List<TrackEntry>? _entries;
  String? _nextCursor;
  TrackFilter _filter = const TrackFilter();
  int _total = 0;
  int _reads = 0;
  List<String> _technologies = const [];

  TrackFilter get filter => _filter;

  int get total => _total;

  List<String> get technologies => _technologies;

  List<TrackEntry>? get entries => _entries;

  bool get hasMore => _nextCursor != null;

  TrackEntry? find(String id) =>
      _entries?.where((entry) => entry.id == id).firstOrNull;

  Future<Outcome<void>> load() => _page(null);

  Future<Outcome<void>> show(TrackFilter filter) {
    _filter = filter;
    return _page(null);
  }

  Future<Outcome<List<TrackEntry>>> ofProject(String projectId, int limit) =>
      _caller.data(
        _list({'projectId': projectId, 'limit': '$limit'}),
        (data) => TrackPage.fromJson(data).entries,
      );

  Future<Outcome<void>> loadMore() async {
    final cursor = _nextCursor;
    return cursor == null ? const Done(null) : _page(cursor);
  }

  Future<Outcome<TrackEntry>> read(String id) => _caller.data(
    ApiRequest(ApiOperation.getTrackEntry, path: {'id': id}),
    TrackEntry.fromJson,
  );

  Future<Outcome<TrackEntry>> create(TrackContent content) async {
    final body = content.toJson();
    final lease = _scope.current;
    final outcome = (await _requests.send(
      'create',
      intent: jsonEncode(body),
      build: (key) => ApiRequest.json(
        ApiOperation.createTrackEntry,
        body: body,
        idempotencyKey: key,
      ),
      dispatch: (request) => _caller.data(request, TrackEntry.fromJson),
    )).within(lease);
    if (outcome case Done(:final value)) {
      _total += 1;
      _put(value);
    }
    return outcome;
  }

  Future<Outcome<TrackEntry>> replace(
    TrackEntry entry,
    TrackContent content,
  ) async {
    final body = content.toJson();
    final lease = _scope.current;
    final outcome = (await _requests.send(
      'replace:${entry.id}',
      intent: '${entry.revision}:${jsonEncode(body)}',
      build: (key) => ApiRequest.json(
        ApiOperation.replaceTrackEntry,
        path: {'id': entry.id},
        body: body,
        ifMatch: revisionTag(entry.revision),
        idempotencyKey: key,
      ),
      dispatch: (request) => _caller.data(request, TrackEntry.fromJson),
    )).within(lease);
    switch (outcome) {
      case Done(:final value):
        _put(value);
      case Failed(:final failure):
        if (latestIn(failure) case final TrackEntry latest) _put(latest);
    }
    return outcome;
  }

  Future<Outcome<void>> delete(TrackEntry entry) async {
    final lease = _scope.current;
    final outcome = (await _requests.send(
      'delete:${entry.id}',
      intent: entry.revision,
      build: (key) => ApiRequest(
        ApiOperation.deleteTrackEntry,
        path: {'id': entry.id},
        ifMatch: revisionTag(entry.revision),
        idempotencyKey: key,
        timeout: writeTimeout,
      ),
      dispatch: _caller.done,
    )).within(lease);
    switch (outcome) {
      case Done():
        forget(entry.id);
      case Failed(:final failure):
        if (latestIn(failure) case final TrackEntry latest) _put(latest);
    }
    return outcome;
  }

  void forget(String id) {
    final list = _entries;
    if (list == null || !list.any((item) => item.id == id)) return;
    _entries = [
      for (final item in list)
        if (item.id != id) item,
    ];
    if (_total > 0) _total -= 1;
    notify();
  }

  TrackEntry? latestIn(Failure failure) {
    final latest = failure.details['entry'];
    if (failure.kind != FailureKind.changed ||
        latest is! Map<String, Object?>) {
      return null;
    }
    return TrackEntry.fromJson(latest);
  }

  void clear() {
    _entries = null;
    _nextCursor = null;
    _filter = const TrackFilter();
    _total = 0;
    _technologies = const [];
    _reads += 1;
    _requests.clear();
    notify();
  }

  ApiRequest _list(Map<String, String> query) =>
      ApiRequest(ApiOperation.listTrackEntries, query: query);

  Future<Outcome<void>> _page(String? cursor) async {
    _reads += 1;
    final read = _reads;
    final outcome = await _caller.data(
      _list({..._filter.query, 'limit': '$_pageSize', 'cursor': ?cursor}),
      TrackPage.fromJson,
    );
    if (read != _reads) return const Done(null);
    return outcome.map((page) {
      _entries = [if (cursor != null) ...?_entries, ...page.entries];
      _nextCursor = page.next;
      _total = page.total;
      _technologies = page.technologies;
      notify();
    });
  }

  void _put(TrackEntry entry) {
    final list = _entries;
    if (list == null) return;
    if (!_filter.isEmpty) {
      _entries = [for (final item in list) item.id == entry.id ? entry : item];
      notify();
      unawaited(_page(null));
      return;
    }
    final others = [
      for (final item in list)
        if (item.id != entry.id) item,
    ];
    final place = others.indexWhere(
      (item) => item.content.date.compareTo(entry.content.date) <= 0,
    );
    others.insert(place < 0 ? others.length : place, entry);
    _entries = others;
    _technologies = {..._technologies, ...entry.content.technologies}.toList();
    notify();
  }
}
