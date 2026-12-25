import 'dart:async';

import '../document/ids.dart';

typedef Cancel = void Function();

abstract interface class EditorRuntime {
  DateTime now();

  String uuid();

  Cancel after(Duration wait, void Function() action);
}

class SystemRuntime implements EditorRuntime {
  const SystemRuntime();

  @override
  DateTime now() => DateTime.now().toUtc();

  @override
  String uuid() => newUuid();

  @override
  Cancel after(Duration wait, void Function() action) =>
      Timer(wait, action).cancel;
}

Future<void> delay(EditorRuntime runtime, Duration wait) {
  final done = Completer<void>();
  runtime.after(wait, done.complete);
  return done.future;
}

const Duration debounceDelay = Duration(seconds: 1);
const Duration unknownReplayDelay = Duration(milliseconds: 250);
const Duration retryFirst = Duration(seconds: 1);
const Duration retryMaximum = Duration(seconds: 30);
const Duration retryWindow = Duration(hours: 23);
const Duration heldWriteAlert = Duration(seconds: 60);
const int staleRebaseLimit = 3;

Duration retryDelay(int failures) {
  if (failures >= 5) return retryMaximum;
  final wait = retryFirst * (1 << failures);
  return wait > retryMaximum ? retryMaximum : wait;
}
