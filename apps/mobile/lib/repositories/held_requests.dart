import '../api/request.dart';
import '../document/ids.dart';
import 'outcome.dart';

class HeldRequests {
  final Map<String, ({String intent, ApiRequest request})> _held = {};

  Future<Outcome<T>> send<T>(
    String name, {
    required ApiRequest Function(String key) build,
    required Future<Outcome<T>> Function(ApiRequest request) dispatch,
    String intent = '',
    String? key,
  }) async {
    final known = _held[name];
    final request = key == null && known != null && known.intent == intent
        ? known.request
        : build(key ?? newUuid());
    _held[name] = (intent: intent, request: request);
    final outcome = await dispatch(request);
    if (outcome case Failed(:final failure) when _mayHaveApplied(failure)) {
      return outcome;
    }
    if (identical(_held[name]?.request, request)) _held.remove(name);
    return outcome;
  }

  bool holds(String name) => _held.containsKey(name);

  void forget(String name) => _held.remove(name);

  void clear() => _held.clear();

  bool _mayHaveApplied(Failure failure) =>
      failure.isUncertain ||
      failure.kind == FailureKind.busy ||
      failure.kind == FailureKind.sessionLost;
}
