import '../api/error.dart';
import '../api/operation.dart';
import '../api/request.dart';
import '../api/transport.dart';
import '../document/json.dart';
import '../document/resume.dart';
import '../document/revision.dart';
import '../editing/attempt.dart';
import '../editing/gateway.dart';
import 'api_caller.dart';

const String ownerCachePolicy = 'no-store, no-transform';

AcceptedResume acceptedOf(ApiResponse response) {
  final accepted = AcceptedResume.fromJson(dataOf(response));
  if (response.etag != revisionTag(accepted.revision)) {
    throw const JsonShapeException('revision does not match its tag');
  }
  return accepted;
}

class ApiResumeGateway implements ResumeGateway {
  const ApiResumeGateway(this._transport, this._account);

  final ApiTransport _transport;
  final String? Function() _account;

  @override
  String? get accountId => _account();

  @override
  Future<WriteResult> dispatch(FrozenAttempt attempt) async {
    final ApiResponse response;
    try {
      response = await _transport.send(_requestOf(attempt));
    } on ApiTransportException {
      return const WriteUnknown(transport: true);
    } on NoSessionException {
      return const WriteSessionLost();
    } on UnwiredOperation {
      return const WriteRejected('unsupported_schema_version');
    }
    if (response.headers['cache-control'] != ownerCachePolicy) {
      return const WriteUnknown(transport: false);
    }
    try {
      return _writeResult(attempt, response);
    } on Object {
      return const WriteUnknown(transport: false);
    }
  }

  @override
  Future<ReadResult> read(String resumeId, {String? knownRevision}) async {
    final ApiResponse response;
    try {
      response = await _transport.send(
        ApiRequest(
          ApiOperation.getResume,
          path: {'id': resumeId},
          ifNoneMatch: knownRevision == null
              ? null
              : revisionTag(knownRevision),
        ),
      );
    } on ApiTransportException {
      return const ReadFailed(transport: true);
    } on NoSessionException {
      return const ReadSessionLost();
    } on UnwiredOperation {
      return const ReadUnsupported();
    }
    if (response.status == 304 && knownRevision != null) {
      return const ReadUnchanged();
    }
    if (response.isSuccess) {
      try {
        return ReadComplete(acceptedOf(response));
      } on UnknownDocumentVersion {
        return const ReadUnsupported();
      } on Object {
        return const ReadFailed();
      }
    }
    final failure = ApiFailure.of(response);
    if (failure.code == 'unsupported_schema_version') {
      return const ReadUnsupported();
    }
    return switch (failure.status) {
      401 => const ReadSessionLost(),
      404 => const ReadGone(),
      _ => ReadFailed(retryAfter: failure.retryAfter ?? Duration.zero),
    };
  }

  ApiRequest _requestOf(FrozenAttempt attempt) => ApiRequest(
    ApiOperation.values.byName(attempt.operation.name),
    path: {
      'id': attempt.resumeId,
      'sectionKey': ?attempt.sectionKey,
      'entryId': ?attempt.entryId,
    },
    body: attempt.body,
    ifMatch: attempt.ifMatch,
    idempotencyKey: attempt.idempotencyKey,
    timeout: writeTimeout,
  );

  WriteResult _writeResult(FrozenAttempt attempt, ApiResponse response) {
    if (response.status == 204) {
      if (attempt.operation != MutationOperation.deleteResumeEntry) {
        return const WriteUnknown(transport: false);
      }
      return WriteChildAcknowledged(parseRevisionTag(response.etag));
    }
    if (response.isSuccess) {
      final accepted = acceptedOf(response);
      final sent = parseRevisionTag(attempt.ifMatch);
      return compareRevision(accepted.revision, sent) < 0
          ? const WriteUnknown(transport: false)
          : WriteComplete(accepted);
    }
    final failure = ApiFailure.of(response);
    if (failure.status == 412) {
      return WriteStale(
        document: parseDocument(failure.details['document']),
        revision: parseRevision(failure.details['revision']),
      );
    }
    if (failure.status == 401) return const WriteSessionLost();
    if (failure.isBusy) {
      return WriteDeferred(failure.retryAfter ?? Duration.zero);
    }
    if (failure.status >= 500 || failure.code == 'unexpected') {
      return const WriteUnknown(transport: false);
    }
    if (failure.code == 'idempotency_key_reuse') return const WriteKeyReused();
    if (failure.status == 422 && failure.issues.isNotEmpty) {
      return WriteInvalid([
        for (final issue in failure.issues)
          FieldIssue(path: issue.path, code: issue.code),
      ]);
    }
    return WriteRejected(failure.code);
  }
}
