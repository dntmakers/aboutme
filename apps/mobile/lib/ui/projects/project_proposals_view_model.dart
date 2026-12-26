import 'dart:async';

import '../../document/json.dart';
import '../../repositories/outcome.dart';
import '../../repositories/proposal_repository.dart';
import '../../repositories/proposals.dart';
import '../core/view_model.dart';
import '../proposals/proposals_view_model.dart';
import 'project_view_model.dart';

enum ProjectDecisionNotice { accepted, rejected, dismissed, gone }

enum AddressProblem { taken, held }

class ProjectAlert {
  const ProjectAlert(this.problem, {this.address});

  final DecisionProblem problem;
  final AddressProblem? address;
}

class ProjectProposalsViewModel extends ViewModel {
  ProjectProposalsViewModel(this._project, this._proposals) {
    _revision = _project.queue?.accepted.revision;
    _project.addListener(_projectChanged);
    _announcements = _proposals.changes.listen((change) {
      if (change.projectId == _project.projectId) unawaited(load());
    });
    unawaited(load());
  }

  final ProjectViewModel _project;
  final ProposalRepository _proposals;
  late final StreamSubscription<Object?> _announcements;

  ProjectProposals? _list;
  Failure? _failure;
  ProjectDecisionNotice? _notice;
  String? _revision;
  String? _busy;
  Decision? _decision;
  bool _isLoading = false;
  bool _needsLoad = false;
  final Map<String, ProjectAlert> _alerts = {};
  final Set<String> _updated = {};

  List<ProjectProposal> get proposals => _list?.proposals ?? const [];

  Json get current => _list!.current;

  List<String> get publishedResumeIds => _list?.publishedResumeIds ?? const [];

  Failure? get failure => _failure;

  ProjectDecisionNotice? takeNotice() {
    final notice = _notice;
    _notice = null;
    return notice;
  }

  bool get isBusy => _busy != null;

  bool get isBlocked => _project.isBlocked;

  Decision? decisionOn(String id) => _busy == id ? _decision : null;

  ProjectAlert? alertOn(String id) => _alerts[id];

  bool wasUpdated(String id) => _updated.contains(id);

  void _projectChanged() {
    final revision = _project.queue?.accepted.revision;
    if (revision != _revision) {
      _revision = revision;
      unawaited(load());
    }
    changed();
  }

  Future<void> load() async {
    if (_isLoading || _busy != null) {
      _needsLoad = true;
      return;
    }
    _needsLoad = false;
    _isLoading = true;
    final outcome = await _proposals.ofProject(_project.projectId);
    _isLoading = false;
    if (isDisposed) return;
    switch (outcome) {
      case Done(:final value):
        final known = {for (final item in proposals) item.id: item.sequence};
        _updated.addAll([
          for (final item in value.proposals)
            if (known[item.id] case final int sequence
                when sequence != item.sequence)
              item.id,
        ]);
        _list = value;
        _failure = null;
      case Failed(:final failure):
        _failure = failure;
    }
    changed();
    if (_needsLoad) await load();
  }

  Future<Outcome<void>> accept(
    ProjectProposal proposal, {
    bool isResend = false,
  }) => _decide(proposal, Decision.accept, () async {
    final outcome = await _proposals.acceptForProject(
      _project.projectId,
      proposal,
      revision: _project.saved.revision,
      isResend: isResend,
    );
    return outcome.map((_) {});
  });

  Future<Outcome<void>> reject(ProjectProposal proposal) => _decide(
    proposal,
    proposal.isStale ? Decision.dismiss : Decision.reject,
    () => _proposals.rejectForProject(_project.projectId, proposal),
  );

  Future<Outcome<void>> _decide(
    ProjectProposal proposal,
    Decision decision,
    Future<Outcome<void>> Function() send,
  ) async {
    _busy = proposal.id;
    _decision = decision;
    _notice = null;
    _alerts.remove(proposal.id);
    changed();
    final outcome = await send();
    _busy = null;
    _decision = null;
    if (isDisposed) return outcome;
    switch (outcome) {
      case Done():
        if (!(proposal.isDeletion && decision == Decision.accept)) {
          _notice = switch (decision) {
            Decision.accept => ProjectDecisionNotice.accepted,
            Decision.reject => ProjectDecisionNotice.rejected,
            Decision.dismiss => ProjectDecisionNotice.dismissed,
          };
          _drop(proposal.id);
          await load();
        }
      case Failed(:final failure):
        await _failed(failure, proposal.id);
    }
    changed();
    return outcome;
  }

  void _drop(String id) {
    final list = _list;
    if (list == null) return;
    _list = ProjectProposals(
      revision: list.revision,
      current: list.current,
      publishedResumeIds: list.publishedResumeIds,
      proposals: [
        for (final item in list.proposals)
          if (item.id != id) item,
      ],
    );
  }

  Future<void> _failed(Failure failure, String id) async {
    if (failure.isUncertain) {
      _alerts[id] = const ProjectAlert(DecisionProblem.network);
      return;
    }
    switch ((failure.kind, failure.code)) {
      case (FailureKind.reauthRequired, _):
        return;
      case (FailureKind.notFound, _):
        _notice = ProjectDecisionNotice.gone;
        await _project.queue?.refresh();
        await load();
      case (FailureKind.busy, _):
        _alerts[id] = const ProjectAlert(DecisionProblem.busy);
      case (FailureKind.changed, _):
        _alerts[id] = const ProjectAlert(DecisionProblem.revision);
        await _project.queue?.refresh();
        await load();
      case (_, 'proposal_changed'):
        await load();
        if (proposals.any((item) => item.id == id)) {
          _alerts[id] = const ProjectAlert(DecisionProblem.changed);
        } else {
          _notice = ProjectDecisionNotice.gone;
        }
      case (_, 'proposal_stale'):
        await load();
        _alerts[id] = const ProjectAlert(DecisionProblem.stale);
      case (_, 'document_invalid'):
        _alerts[id] = const ProjectAlert(DecisionProblem.invalid);
      case (_, 'project_slug_taken'):
        _alerts[id] = const ProjectAlert(
          DecisionProblem.failed,
          address: AddressProblem.taken,
        );
      case (_, 'project_slug_held'):
        _alerts[id] = const ProjectAlert(
          DecisionProblem.failed,
          address: AddressProblem.held,
        );
      default:
        _alerts[id] = const ProjectAlert(DecisionProblem.failed);
    }
  }

  @override
  void dispose() {
    unawaited(_announcements.cancel());
    _project.removeListener(_projectChanged);
    super.dispose();
  }
}
