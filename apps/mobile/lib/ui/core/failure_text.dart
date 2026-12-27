import '../../l10n/generated/messages.dart';
import '../../repositories/outcome.dart';

String failureText(Messages messages, Failure failure, {String? fallback}) =>
    switch (failure.kind) {
      FailureKind.offline => messages.commonNeedsConnection,
      FailureKind.busy => busyText(messages, failure.retryAfter),
      FailureKind.sessionLost => messages.sessionBody,
      FailureKind.reauthRequired => messages.reauthFailed,
      _ => fallback ?? messages.commonError,
    };

String busyText(Messages messages, Duration? wait) =>
    wait == null || wait.inSeconds < 1
    ? messages.commonBusySoon
    : messages.commonBusy(wait.inSeconds);
