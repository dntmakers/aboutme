import '../api/error.dart';
import '../api/operation.dart';
import '../api/request.dart';
import '../api/transport.dart';
import '../document/json.dart';
import '../document/resume.dart';
import 'outcome.dart';

class ApiCaller {
  const ApiCaller(this.transport);

  final ApiTransport transport;

  Future<Outcome<T>> call<T>(
    ApiRequest request,
    T Function(ApiResponse response) read,
  ) async {
    final ApiResponse response;
    try {
      response = await transport.send(request);
    } on ApiTransportException {
      return const Failed(Failure(FailureKind.offline));
    } on NoSessionException {
      return const Failed(Failure(FailureKind.sessionLost));
    } on UnwiredOperation {
      return const Failed(Failure(FailureKind.unsupported));
    }
    if (!response.isSuccess) return Failed(failureOf(response));
    try {
      transport.operations.shape(request.operation).check?.call(response.json);
      return Done(read(response));
    } on UnknownDocumentVersion {
      return const Failed(Failure(FailureKind.unsupported));
    } on Object {
      return const Failed(Failure(FailureKind.unexpected));
    }
  }

  Future<Outcome<T>> data<T>(ApiRequest request, T Function(Json data) read) =>
      call(request, (response) => read(dataOf(response)));

  Future<Outcome<List<T>>> list<T>(
    ApiRequest request,
    T Function(Json item) read,
  ) => call(
    request,
    (response) => [
      for (final item in asList(
        asJson(response.json, 'envelope')['data'],
        'data',
      ))
        read(asJson(item)),
    ],
  );

  Future<Outcome<void>> done(ApiRequest request) => call(request, (_) {});
}

Json dataOf(ApiResponse response) =>
    asJson(asJson(response.json, 'envelope')['data'], 'data');

Failure failureOf(ApiResponse response) {
  final failure = ApiFailure.of(response);
  final kind = switch (failure) {
    ApiFailure(code: 'unsupported_schema_version') => FailureKind.unsupported,
    ApiFailure(code: 'reauth_required') => FailureKind.reauthRequired,
    ApiFailure(status: 401) => FailureKind.sessionLost,
    ApiFailure(isBusy: true) => FailureKind.busy,
    ApiFailure(status: 404) => FailureKind.notFound,
    ApiFailure(status: 412) => FailureKind.changed,
    ApiFailure(status: >= 400 && < 500) => FailureKind.refused,
    _ => FailureKind.unexpected,
  };
  return Failure(
    kind,
    code: failure.code,
    retryAfter: failure.retryAfter,
    issues: failure.issues,
    details: failure.details,
  );
}
