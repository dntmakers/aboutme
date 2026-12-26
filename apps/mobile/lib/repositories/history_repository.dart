import '../api/operation.dart';
import '../api/request.dart';
import '../api/transport.dart';
import '../document/hidden_characters.dart';
import '../document/json.dart';
import '../document/resume.dart';
import '../document/revision.dart';
import 'account_lease.dart';
import 'api_caller.dart';
import 'held_requests.dart';
import 'outcome.dart';
import 'resume_repository.dart';

enum CheckpointCause { edit, assistant, restore, accept }

class Checkpoint {
  const Checkpoint({
    required this.id,
    required this.startedAt,
    required this.cause,
    required this.assistantName,
    required this.title,
  });

  factory Checkpoint.fromJson(Json value) {
    final actor = asJson(value['actor'], 'actor');
    return Checkpoint(
      id: readString(value, 'id'),
      startedAt: readTime(value, 'startedAt'),
      cause:
          CheckpointCause.values.asNameMap()[value['cause']] ??
          CheckpointCause.edit,
      assistantName: actor['kind'] == 'assistant'
          ? withoutHiddenCharacters(readOptionalString(actor, 'name') ?? '')
          : null,
      title: readString(value, 'title'),
    );
  }

  final String id;
  final DateTime startedAt;
  final CheckpointCause cause;
  final String? assistantName;
  final String title;
}

class CheckpointContent {
  const CheckpointContent({
    required this.summary,
    required this.lng,
    required this.document,
  });

  factory CheckpointContent.fromJson(Json value) => CheckpointContent(
    summary: Checkpoint.fromJson(value),
    lng: readString(value, 'lng'),
    document: parseDocument({
      ...asJson(value['document'], 'document'),
      'schemaVersion': value['schemaVersion'],
    }),
  );

  final Checkpoint summary;
  final String lng;
  final Json document;
}

class HistoryRepository {
  HistoryRepository(ApiTransport transport, this._resumes, AccountScope scope)
    : _caller = ApiCaller(transport, scope);

  final ApiCaller _caller;
  final ResumeRepository _resumes;
  final HeldRequests _requests = HeldRequests();

  Future<Outcome<List<Checkpoint>>> list(String resumeId) => _caller.list(
    ApiRequest(ApiOperation.listResumeCheckpoints, path: {'id': resumeId}),
    Checkpoint.fromJson,
  );

  Future<Outcome<CheckpointContent>> read(
    String resumeId,
    String checkpointId,
  ) => _caller.data(
    ApiRequest(
      ApiOperation.getResumeCheckpoint,
      path: {'id': resumeId, 'checkpointId': checkpointId},
      timeout: documentTimeout,
    ),
    CheckpointContent.fromJson,
  );

  Future<Outcome<AcceptedResume>> restore(
    String resumeId,
    String checkpointId, {
    bool isResend = false,
  }) => _resumes.changeDirectly(
    resumeId,
    name: 'restore',
    intent: checkpointId,
    isResend: isResend,
    build: (accepted, key) => ApiRequest(
      ApiOperation.restoreResumeCheckpoint,
      path: {'id': resumeId, 'checkpointId': checkpointId},
      ifMatch: revisionTag(accepted.revision),
      idempotencyKey: key,
      timeout: writeTimeout,
    ),
  );

  Future<Outcome<void>> delete(String resumeId, String checkpointId) =>
      _requests.send(
        'delete:$resumeId:$checkpointId',
        build: (key) => ApiRequest(
          ApiOperation.deleteResumeCheckpoint,
          path: {'id': resumeId, 'checkpointId': checkpointId},
          idempotencyKey: key,
          timeout: writeTimeout,
        ),
        dispatch: _caller.done,
      );

  Future<Outcome<void>> clear(String resumeId) => _requests.send(
    'clear:$resumeId',
    build: (key) => ApiRequest(
      ApiOperation.clearResumeCheckpoints,
      path: {'id': resumeId},
      idempotencyKey: key,
      timeout: writeTimeout,
    ),
    dispatch: _caller.done,
  );

  void forgetRequests() => _requests.clear();
}
