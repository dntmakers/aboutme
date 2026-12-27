import 'dart:async';
import 'dart:convert';
import 'dart:typed_data';

import 'package:aboutme/api/operation.dart';
import 'package:aboutme/api/transport.dart';
import 'package:aboutme/document/json.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;

import 'contract.dart';
import 'fake_account.dart';
import 'fake_library.dart';
import 'fake_resumes.dart';
import 'operations.dart';

typedef Handler = Reply Function(Call call);

class Reply {
  const Reply(this.status, {this.json, this.headers = const {}, this.bytes});

  Reply.data(Object? data, {int status = 200, String? revision})
    : this(
        status,
        json: {'data': data},
        headers: {if (revision != null) 'etag': '"r$revision"'},
      );

  Reply.error(int status, String code, {Json? details, int? retryAfter})
    : this(
        status,
        json: {
          'error': {'code': code, 'message': code, 'details': ?details},
        },
        headers: {if (retryAfter != null) 'retry-after': '$retryAfter'},
      );

  final int status;
  final Object? json;
  final Map<String, String> headers;
  final List<int>? bytes;
}

class Call {
  const Call({
    required this.operation,
    required this.path,
    required this.query,
    required this.headers,
    required this.bytes,
  });

  final String operation;
  final Map<String, String> path;
  final Map<String, String> query;
  final Map<String, String> headers;
  final Uint8List bytes;

  String get id => path['id']!;

  Json get body => asJson(jsonDecode(utf8.decode(bytes)));

  int get revision =>
      int.parse(RegExp(r'^"r(\d+)"$').firstMatch(headers['if-match']!)![1]!);
}

enum Fault { offline, lostResponse, serverError, overtaken }

class FakeServer extends http.BaseClient {
  FakeServer() {
    account = FakeAccount();
    resumes = FakeResumes(this);
    library = FakeLibrary(this);
    _handlers = {...account.handlers, ...resumes.handlers, ...library.handlers};
    addTearDown(() => expect(contractProblems, isEmpty));
  }

  late final FakeAccount account;
  late final FakeResumes resumes;
  late final FakeLibrary library;
  late final Map<String, Handler> _handlers;

  final List<Call> calls = [];
  final Set<String> contractProblems = {};
  final Map<String, int> applied = {};
  final Map<String, Reply> _answered = {};
  final Map<String, List<Object>> _planned = {};
  final Set<StreamController<List<int>>> _streams = {};
  final Set<String> _changes = {};
  final List<void Function()> _overtaken = [];
  bool isOffline = false;
  bool isClosed = false;

  int count(String operation) =>
      calls.where((call) => call.operation == operation).length;

  Iterable<Call> of(String operation) =>
      calls.where((call) => call.operation == operation);

  void plan(String operation, Object faultOrReply, {int times = 1}) => _planned
      .putIfAbsent(operation, () => [])
      .addAll(List.filled(times, faultOrReply));

  void recover(String operation) => _planned.remove(operation);

  Completer<void> hold(String operation) {
    final gate = Completer<void>();
    plan(operation, gate);
    return gate;
  }

  int deliverOvertaken() {
    final arriving = [..._overtaken];
    _overtaken.clear();
    for (final arrive in arriving) {
      arrive();
    }
    return arriving.length;
  }

  void push(String event, Json data) {
    final frame = utf8.encode(
      'event: $event\ndata: ${jsonEncode({'version': 1, ...data})}\n\n',
    );
    for (final stream in _streams) {
      stream.add(frame);
    }
  }

  void dropStreams() {
    for (final stream in [..._streams]) {
      unawaited(stream.close());
    }
    _streams.clear();
  }

  @override
  Future<http.StreamedResponse> send(http.BaseRequest request) async {
    final aborted = switch (request) {
      http.Abortable(:final Future<void> abortTrigger) => abortTrigger,
      _ => null,
    };
    final gone = aborted?.then<Never>(
      (_) => throw http.RequestAbortedException(request.url),
    );
    gone?.ignore();
    final bytes = await request.finalize().toBytes();
    if (isOffline) throw http.ClientException('no connection', request.url);
    final (shape, values) = _match(request);
    final call = Call(
      operation: shape.id,
      path: values,
      query: request.url.queryParameters,
      headers: {
        for (final MapEntry(:key, :value) in request.headers.entries)
          key.toLowerCase(): value,
      },
      bytes: bytes,
    );
    calls.add(call);
    final problem = requestProblem(
      shape.id,
      query: call.query,
      headers: call.headers,
      bytes: bytes,
    );
    if (problem != null) contractProblems.add(problem);
    final planned = _planned[shape.id];
    final next = planned == null || planned.isEmpty
        ? null
        : planned.removeAt(0);
    if (next == Fault.offline) {
      throw http.ClientException('no connection', request.url);
    }
    if (next == Fault.overtaken) {
      calls.removeLast();
      void arrive() {
        calls.add(call);
        if (!shape.needsSession ||
            account.admits(call.headers['authorization'])) {
          _answer(shape, call);
        }
      }

      _overtaken.add(arrive);
      try {
        return await (gone ?? Completer<Never>().future);
      } finally {
        _overtaken.remove(arrive);
      }
    }
    if (next == Fault.serverError) {
      return _respond(shape, Reply.error(500, 'internal_error'));
    }
    if (next is Reply) return _respond(shape, next);
    final isAdmitted =
        !shape.needsSession || account.admits(call.headers['authorization']);
    if (isAdmitted && shape.id == 'getOwnerEvents') return _openStream();
    final reply = isAdmitted
        ? _answer(shape, call)
        : Reply.error(401, 'session_required');
    if (next is Completer<void>) {
      await Future.any([next.future, ?gone]);
    }
    if (next == Fault.lostResponse) {
      throw http.ClientException('connection closed', request.url);
    }
    return _respond(shape, reply);
  }

  Reply _answer(OperationShape shape, Call call) {
    final key = call.headers['idempotency-key'];
    final kept = key == null ? null : _answered[key];
    if (kept != null) return kept;
    final reply = _handlers[shape.id]!(call);
    if (key != null && reply.status < 300) {
      _answered[key] = reply;
      applied.update(key, (count) => count + 1, ifAbsent: () => 1);
    }
    return reply;
  }

  (OperationShape, Map<String, String>) _match(http.BaseRequest request) {
    final path = request.url.path.replaceFirst('/api/v1', '');
    for (final operation in ApiOperation.values) {
      final shape = testOperations.shape(operation);
      if (shape.method != request.method) continue;
      final names = <String>[];
      final pattern = shape.path.replaceAllMapped(RegExp(r'\{([^}]+)\}'), (
        match,
      ) {
        names.add(match[1]!);
        return '([^/]+)';
      });
      final match = RegExp('^$pattern\$').firstMatch(path);
      if (match == null) continue;
      return (
        shape,
        {
          for (final (index, name) in names.indexed)
            name: Uri.decodeComponent(match[index + 1]!),
        },
      );
    }
    throw StateError('the fake server has no ${request.method} $path');
  }

  http.StreamedResponse _openStream() {
    final stream = StreamController<List<int>>();
    _streams.add(stream);
    stream
      ..onCancel = () {
        _streams.remove(stream);
      }
      ..add(utf8.encode('event: heartbeat\ndata: {"version":1}\n\n'));
    return http.StreamedResponse(
      stream.stream,
      200,
      headers: {'content-type': 'text/event-stream'},
    );
  }

  http.StreamedResponse _respond(OperationShape shape, Reply reply) {
    final json = reply.json;
    final problem = responseProblem(shape.id, reply.status, json);
    if (problem != null) contractProblems.add(problem);
    final bytes =
        reply.bytes ??
        (json == null ? const <int>[] : utf8.encode(jsonEncode(json)));
    return http.StreamedResponse(
      Stream.value(bytes),
      reply.status,
      headers: {
        'cache-control': 'no-store, no-transform',
        'content-type': jsonMediaType,
        ...reply.headers,
      },
    );
  }

  void noteChange(String resumeId, int revision) {
    _changes.add(resumeId);
    push('revision', {'resume_id': resumeId, 'revision': '$revision'});
  }

  @override
  void close() {
    isClosed = true;
    dropStreams();
  }
}
