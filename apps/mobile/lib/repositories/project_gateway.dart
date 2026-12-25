import '../api/error.dart';
import '../api/operation.dart';
import '../api/request.dart';
import '../api/transport.dart';
import '../document/json.dart';
import '../document/project.dart';
import '../editing/gateway.dart';
import '../editing/project_queue.dart';
import 'api_caller.dart';

class ApiProjectGateway implements ProjectGateway {
  const ApiProjectGateway(this._transport, this._account, this._onSaved);

  final ApiTransport _transport;
  final String? Function() _account;
  final void Function(LibraryProject project, Set<String> resumeIds) _onSaved;

  @override
  String? get accountId => _account();

  @override
  Future<ProjectWriteResult> replace(ProjectAttempt attempt) => _send(
    ApiRequest(
      ApiOperation.replaceProject,
      path: {'id': attempt.projectId},
      body: attempt.body,
      ifMatch: attempt.ifMatch,
      idempotencyKey: attempt.idempotencyKey,
      timeout: writeTimeout,
    ),
    (data) {
      final project = LibraryProject(asJson(data['project'], 'project'));
      _onSaved(project, changedResumesOf(data));
      return project;
    },
  );

  @override
  Future<ProjectWriteResult> read(String projectId) => _send(
    ApiRequest(ApiOperation.getProject, path: {'id': projectId}),
    LibraryProject.new,
  );

  Future<ProjectWriteResult> _send(
    ApiRequest request,
    LibraryProject Function(Json data) decode,
  ) async {
    final ApiResponse response;
    try {
      response = await _transport.send(request);
    } on ApiTransportException {
      return const ProjectUnknown();
    } on NoSessionException {
      return const ProjectSessionLost();
    } on UnwiredOperation {
      return const ProjectRefused('unsupported');
    }
    try {
      if (response.isSuccess) return ProjectSaved(decode(dataOf(response)));
      final failure = ApiFailure.of(response);
      if (failure.status == 412) {
        return ProjectStale(
          LibraryProject(asJson(failure.details['project'], 'project')),
        );
      }
      if (failure.status == 401) return const ProjectSessionLost();
      if (failure.status == 404) return const ProjectGone();
      if (failure.isBusy) {
        return ProjectUnknown(failure.retryAfter ?? const Duration(seconds: 1));
      }
      if (failure.status >= 500 || failure.code == 'unexpected') {
        return const ProjectUnknown();
      }
      return ProjectRefused(failure.code, [
        for (final issue in failure.issues)
          FieldIssue(path: issue.path, code: issue.code),
      ]);
    } on Object {
      return const ProjectUnknown();
    }
  }
}

Set<String> changedResumesOf(Json data) => {
  for (final item in asList(data['changedResumes'], 'changed resumes'))
    if (item is String) item else if (item case {'id': final String id}) id,
};
