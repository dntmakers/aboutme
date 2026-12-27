import 'dart:async';
import 'dart:convert';

import '../api/operation.dart';
import '../api/request.dart';
import '../api/server_events.dart';
import '../api/transport.dart';
import '../document/json.dart';
import '../editing/gateway.dart';
import '../editing/runtime.dart';
import 'outcome.dart';
import 'proposal_repository.dart';
import 'resume_repository.dart';

const int _errorLimit = 3;
const Duration _silenceLimit = Duration(seconds: 60);
const Duration _pollEvery = Duration(seconds: 30);
const Duration _readRetry = Duration(seconds: 5);
const List<Duration> _reconnect = [
  Duration(seconds: 1),
  Duration(seconds: 3),
  Duration(seconds: 10),
  Duration(seconds: 30),
];

class Realtime {
  Realtime({
    required this._transport,
    required this._resumes,
    required this._proposals,
    this._runtime = const SystemRuntime(),
  });

  final ApiTransport _transport;
  final ResumeRepository _resumes;
  final ProposalRepository _proposals;
  final EditorRuntime _runtime;

  final Map<String, bool> _reading = {};
  final Set<String> _changed = {};
  StreamSubscription<ServerEvent>? _stream;
  Cancel? _silence;
  Cancel? _poll;
  Cancel? _retry;
  int _errors = 0;
  int _generation = 0;
  bool _running = false;
  bool _listing = false;
  bool _listAgain = false;

  bool get isRunning => _running;

  bool get isPolling => _poll != null;

  void start() {
    if (_running) return;
    _running = true;
    _errors = 0;
    _readEverything();
    unawaited(_connect());
  }

  void stop() {
    _running = false;
    _generation += 1;
    _disconnect();
    _cancelPoll();
    _retry?.call();
    _retry = null;
    _reading.clear();
    _changed.clear();
  }

  void readAgain() {
    if (_running) _readEverything();
  }

  void connectAgain() {
    if (_stream != null) _failed(_generation);
  }

  Future<void> _connect() async {
    final generation = ++_generation;
    _disconnect();
    try {
      final bytes = await _transport.open(
        const ApiRequest(ApiOperation.getOwnerEvents),
      );
      if (!_running || generation != _generation) {
        unawaited(bytes?.listen(null).cancel());
        return;
      }
      if (bytes == null) return _failed(generation);
      _watchSilence(generation);
      _stream = parseServerEvents(bytes).listen(
        (event) => _received(event, generation),
        onError: (Object _) => _failed(generation),
        onDone: () => _failed(generation),
        cancelOnError: true,
      );
    } on Object {
      _failed(generation);
    }
  }

  void _received(ServerEvent event, int generation) {
    if (!_running || generation != _generation) return;
    _errors = 0;
    _cancelPoll();
    _watchSilence(generation);
    final Json data;
    try {
      data = asJson(jsonDecode(event.data));
    } on Object {
      return;
    }
    if (data['version'] != 1) return;
    final resumeId = data['resume_id'];
    final projectId = data['project_id'];
    if (event.name == 'revision' && resumeId is String) {
      _read(resumeId);
      _readList();
    } else if (event.name == 'proposals') {
      _proposals.announce(
        resumeId: resumeId is String ? resumeId : null,
        projectId: projectId is String ? projectId : null,
      );
      _readList();
    }
  }

  void _failed(int generation) {
    if (!_running || generation != _generation) return;
    _disconnect();
    _errors += 1;
    if (_errors >= _errorLimit) _startPolling();
    final step = (_errors - 1).clamp(0, _reconnect.length - 1);
    _retry?.call();
    _retry = _runtime.after(_reconnect[step], () {
      _retry = null;
      if (!_running) return;
      _readEverything();
      unawaited(_connect());
    });
  }

  void _watchSilence(int generation) {
    _silence?.call();
    _silence = _runtime.after(_silenceLimit, () {
      if (!_running || generation != _generation) return;
      _startPolling();
      unawaited(_connect());
    });
  }

  void _startPolling() {
    if (_poll != null || !_running) return;
    _poll = _runtime.after(_pollEvery, () {
      _poll = null;
      for (final queue in _resumes.openQueues) {
        _read(queue.resumeId, unconditional: false);
      }
      _readList();
      _startPolling();
    });
  }

  void _cancelPoll() {
    _poll?.call();
    _poll = null;
  }

  void _disconnect() {
    _silence?.call();
    _silence = null;
    unawaited(_stream?.cancel());
    _stream = null;
  }

  void _readEverything() {
    for (final queue in _resumes.openQueues) {
      _read(queue.resumeId);
    }
    _readList();
  }

  void _read(String resumeId, {bool unconditional = true}) {
    if (_reading.containsKey(resumeId)) {
      _reading[resumeId] = (_reading[resumeId] ?? false) || unconditional;
      _changed.add(resumeId);
      return;
    }
    _reading[resumeId] = false;
    unawaited(_readOnce(resumeId, unconditional));
  }

  Future<void> _readOnce(String resumeId, bool unconditional) async {
    final result = await _resumes.poll(resumeId, unconditional: unconditional);
    final next = _reading.remove(resumeId) ?? false;
    if (!_running) return;
    if (_changed.remove(resumeId)) {
      _read(resumeId, unconditional: next);
    } else if (result is ReadFailed) {
      _runtime.after(_readRetry, () {
        if (_running) _read(resumeId);
      });
    }
  }

  void _readList() {
    if (_listing) {
      _listAgain = true;
      return;
    }
    _listing = true;
    unawaited(_readListOnce());
  }

  Future<void> _readListOnce() async {
    final outcome = await _resumes.load();
    _listing = false;
    if (!_running) return;
    if (_listAgain) {
      _listAgain = false;
      _readList();
    } else if (outcome is Failed<void>) {
      _runtime.after(_readRetry, () {
        if (_running) _readList();
      });
    }
  }
}
