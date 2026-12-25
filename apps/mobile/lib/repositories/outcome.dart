import '../api/error.dart';

enum FailureKind {
  offline,
  busy,
  sessionLost,
  reauthRequired,
  notFound,
  changed,
  refused,
  unsupported,
  unexpected,
}

class Failure {
  const Failure(
    this.kind, {
    this.code = '',
    this.retryAfter,
    this.issues = const [],
    this.details = const {},
  });

  final FailureKind kind;
  final String code;
  final Duration? retryAfter;
  final List<ApiIssue> issues;
  final Map<String, Object?> details;

  bool get isUncertain =>
      kind == FailureKind.offline || kind == FailureKind.unexpected;
}

sealed class Outcome<T> {
  const Outcome();

  Outcome<R> map<R>(R Function(T value) convert) => switch (this) {
    Done(:final value) => Done(convert(value)),
    Failed(:final failure) => Failed(failure),
  };
}

class Done<T> extends Outcome<T> {
  const Done(this.value);

  final T value;
}

class Failed<T> extends Outcome<T> {
  const Failed(this.failure);

  final Failure failure;
}
