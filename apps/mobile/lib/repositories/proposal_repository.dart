import 'dart:async';
import 'dart:convert';

import '../api/operation.dart';
import '../api/request.dart';
import '../api/transport.dart';
import '../document/json.dart';
import '../document/project.dart';
import '../document/resume.dart';
import '../document/revision.dart';
import 'account_lease.dart';
import 'api_caller.dart';
import 'held_requests.dart';
import 'outcome.dart';
import 'project_gateway.dart';
import 'project_repository.dart';
import 'proposals.dart';
import 'resume_repository.dart';

const OperationTable proposalOperations = OperationTable({
  'listResumeProposals': OperationShape(
    id: 'listResumeProposals',
    method: 'GET',
    path: '/resumes/{id}/proposals',
    needsSession: true,
    successStatuses: [200],
  ),
  'acceptResumeProposal': OperationShape(
    id: 'acceptResumeProposal',
    method: 'POST',
    path: '/resumes/{id}/proposals/{proposalId}/accept',
    needsSession: true,
    successStatuses: [200],
    requestMediaType: 'application/json',
  ),
  'rejectResumeProposal': OperationShape(
    id: 'rejectResumeProposal',
    method: 'POST',
    path: '/resumes/{id}/proposals/{proposalId}/reject',
    needsSession: true,
    successStatuses: [204],
    requestMediaType: 'application/json',
  ),
  'listProjectProposals': OperationShape(
    id: 'listProjectProposals',
    method: 'GET',
    path: '/projects/{id}/proposals',
    needsSession: true,
    successStatuses: [200],
  ),
  'acceptProjectProposal': OperationShape(
    id: 'acceptProjectProposal',
    method: 'POST',
    path: '/projects/{id}/proposals/{proposalId}/accept',
    needsSession: true,
    successStatuses: [200],
    requestMediaType: 'application/json',
  ),
  'rejectProjectProposal': OperationShape(
    id: 'rejectProjectProposal',
    method: 'POST',
    path: '/projects/{id}/proposals/{proposalId}/reject',
    needsSession: true,
    successStatuses: [204],
    requestMediaType: 'application/json',
  ),
});

class ProposalRepository {
  ProposalRepository(
    ApiTransport transport,
    this._resumes,
    this._projects,
    this._scope,
  ) : _caller = ApiCaller(transport, _scope);

  final AccountScope _scope;
  final ApiCaller _caller;
  final ResumeRepository _resumes;
  final ProjectRepository _projects;
  final HeldRequests _requests = HeldRequests();
  final StreamController<({String? resumeId, String? projectId})> _changes =
      StreamController.broadcast();

  Stream<({String? resumeId, String? projectId})> get changes =>
      _changes.stream;

  void announce({String? resumeId, String? projectId}) =>
      _changes.add((resumeId: resumeId, projectId: projectId));

  Future<Outcome<ResumeProposals>> ofResume(String resumeId) => _caller.data(
    ApiRequest(
      ApiOperation.listResumeProposals,
      path: {'id': resumeId},
      timeout: documentTimeout,
    ),
    ResumeProposals.fromJson,
  );

  Future<Outcome<AcceptedResume>> accept(
    String resumeId,
    ResumeProposal proposal,
    List<ProposalChange> changes, {
    required String revision,
  }) {
    final body = _decision(changes);
    return _resumes.changeDirectly(
      resumeId,
      name: 'accept:${proposal.id}',
      intent: jsonEncode(body),
      build: (accepted, key) => ApiRequest.json(
        ApiOperation.acceptResumeProposal,
        path: {'id': resumeId, 'proposalId': proposal.id},
        body: body,
        ifMatch: revisionTag(revision),
        idempotencyKey: key,
      ),
    );
  }

  Future<Outcome<void>> reject(
    String resumeId,
    ResumeProposal proposal,
    List<ProposalChange> changes,
  ) {
    final body = _decision(changes);
    return _requests.send(
      'reject:${proposal.id}',
      intent: jsonEncode(body),
      build: (key) => ApiRequest.json(
        ApiOperation.rejectResumeProposal,
        path: {'id': resumeId, 'proposalId': proposal.id},
        body: body,
        idempotencyKey: key,
      ),
      dispatch: _caller.done,
    );
  }

  Future<Outcome<ProjectProposals>> ofProject(String projectId) => _caller.data(
    ApiRequest(
      ApiOperation.listProjectProposals,
      path: {'id': projectId},
      timeout: documentTimeout,
    ),
    ProjectProposals.fromJson,
  );

  Future<Outcome<LibraryProject?>> acceptForProject(
    String projectId,
    ProjectProposal proposal, {
    required String revision,
  }) async {
    final lease = _scope.current;
    final outcome = (await _requests.send(
      'accept:${proposal.id}',
      intent: '${proposal.sequence}',
      build: (key) => ApiRequest.json(
        ApiOperation.acceptProjectProposal,
        path: {'id': projectId, 'proposalId': proposal.id},
        body: {'sequence': proposal.sequence},
        ifMatch: revisionTag(revision),
        idempotencyKey: key,
      ),
      dispatch: (request) => _caller.data(
        request,
        (data) => (
          project: data['project'] == null
              ? null
              : LibraryProject(asJson(data['project'])),
          resumes: changedResumesOf(data),
        ),
      ),
    )).within(lease);
    if (outcome case Done(:final value)) {
      final project = value.project;
      if (project == null) {
        await _projects.dropped(projectId);
      } else {
        _projects.adopt(project);
      }
      unawaited(_resumes.refreshChanged(value.resumes));
    }
    return outcome.map((value) => value.project);
  }

  Future<Outcome<void>> rejectForProject(
    String projectId,
    ProjectProposal proposal,
  ) => _requests.send(
    'reject:${proposal.id}',
    intent: '${proposal.sequence}',
    build: (key) => ApiRequest.json(
      ApiOperation.rejectProjectProposal,
      path: {'id': projectId, 'proposalId': proposal.id},
      body: {'sequence': proposal.sequence},
      idempotencyKey: key,
    ),
    dispatch: _caller.done,
  );

  void clear() => _requests.clear();

  Json _decision(List<ProposalChange> changes) => {
    'changes': [
      for (final change in changes)
        {'id': change.id, 'sequence': change.sequence},
    ],
  };
}
