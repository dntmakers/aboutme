import 'dart:async';

import '../../repositories/outcome.dart';
import '../../repositories/proposal_repository.dart';
import '../../repositories/proposals.dart';
import '../core/view_model.dart';
import '../resume/resume_view_model.dart';
import 'part_forms.dart';

enum Decision { accept, reject, dismiss }

enum DecisionProblem {
  changed,
  stale,
  revision,
  invalid,
  linked,
  network,
  busy,
  failed,
}

class Decided {
  const Decided(this.decision, this.count);

  final Decision decision;
  final int count;
}

class DecisionAlert {
  const DecisionAlert(this.problem, {this.staleCount = 0});

  final DecisionProblem problem;
  final int staleCount;
}

class ProposalsViewModel extends ViewModel {
  ProposalsViewModel(this._resume, this._proposals) {
    _revision = _resume.queue?.accepted.revision;
    _resume.addListener(_resumeChanged);
    _announcements = _proposals.changes.listen((change) {
      if (change.resumeId == _resume.resumeId) unawaited(load());
    });
    unawaited(load());
  }

  final ResumeViewModel _resume;
  final ProposalRepository _proposals;
  late final StreamSubscription<Object?> _announcements;

  ResumeProposals? _list;
  DateTime? _loadedAt;
  Failure? _failure;
  Decided? _decided;
  bool _isGone = false;
  bool _isLoading = false;
  bool _needsLoad = false;
  bool _isHeld = false;
  bool _isWaiting = false;
  Timer? _wait;
  String? _revision;
  String? _busy;
  Decision? _busyDecision;
  final Map<String, DecisionAlert> _alerts = {};
  final Set<String> _updated = {};
  final Map<String, int> _arrivals = {};
  int _withdrawals = 0;

  List<ResumeProposal>? get proposals => _list?.proposals;

  DateTime? get loadedAt => _loadedAt;

  Failure? get failure => _failure;

  Decided? get decided => _decided;

  bool get isGone => _isGone;

  bool get isBusy => _busy != null || _isWaiting;

  bool get isBlocked => _resume.isBlocked;

  int get count =>
      proposals?.fold<int>(0, (sum, item) => sum + item.changes.length) ?? 0;

  Decision? decisionOn(String id) => _busy == id ? _busyDecision : null;

  DecisionAlert? alertOn(String id) => _alerts[id];

  bool wasUpdated(String changeId) => _updated.contains(changeId);

  Map<String, int> takeArrivals() {
    final arrivals = {..._arrivals};
    _arrivals.clear();
    return arrivals;
  }

  bool takeWithdrawals() {
    final had = _withdrawals > 0;
    _withdrawals = 0;
    return had;
  }

  void closeResult() {
    _decided = null;
    _isGone = false;
    changed();
  }

  void _resumeChanged() {
    final revision = _resume.queue?.accepted.revision;
    if (revision != _revision) {
      _revision = revision;
      unawaited(load());
    }
    changed();
  }

  void hold() => _isHeld = true;

  void release() {
    _isHeld = false;
    if (_needsLoad) unawaited(load());
  }

  Future<void> load() async {
    if (_isLoading || _isHeld || _busy != null) {
      _needsLoad = true;
      return;
    }
    _needsLoad = false;
    _isLoading = true;
    final outcome = await _proposals.ofResume(_resume.resumeId);
    _isLoading = false;
    if (isDisposed) return;
    switch (outcome) {
      case Done(:final value):
        _follow(value);
        _list = value;
        _loadedAt = DateTime.now();
        _failure = null;
      case Failed(:final failure):
        _failure = failure;
    }
    changed();
    if (_needsLoad) await load();
  }

  void _follow(ResumeProposals next) {
    final before = _list;
    if (before == null) return;
    final known = {
      for (final proposal in before.proposals)
        for (final change in proposal.changes) change.id: change.sequence,
    };
    final listed = {
      for (final proposal in next.proposals)
        for (final change in proposal.changes) change.id,
    };
    final replaced = <String>{};
    for (final proposal in next.proposals) {
      final gone = [
        for (final change in _changesOf(proposal.id))
          if (!listed.contains(change.id)) change,
      ];
      for (final change in proposal.changes) {
        final sequence = known.remove(change.id);
        final earlier = gone.where((item) => _shareAPart(item, change));
        if (sequence == null && earlier.isNotEmpty) {
          replaced.addAll([for (final item in earlier) item.id]);
          _updated.add(change.id);
        } else if (sequence == null) {
          _arrivals.update(
            proposal.source.name,
            (count) => count + 1,
            ifAbsent: () => 1,
          );
        } else if (sequence != change.sequence) {
          _updated.add(change.id);
        }
      }
    }
    _withdrawals += known.keys.toSet().difference(replaced).length;
    _alerts.removeWhere((id, _) => known.containsKey(id));
  }

  List<ProposalChange> _changesOf(String proposalId) => [
    for (final proposal in proposals ?? const <ResumeProposal>[])
      if (proposal.id == proposalId) ...proposal.changes,
  ];

  static bool _shareAPart(ProposalChange first, ProposalChange second) {
    final parts = {for (final item in first.items) _partOf(item)};
    return second.items.any((item) => parts.contains(_partOf(item)));
  }

  static String _partOf(ProposalItem item) =>
      item.key.startsWith('photo:') ? 'photo' : item.key;

  Future<Outcome<void>> accept(
    ResumeProposal proposal,
    List<ProposalChange> changes, {
    bool isGroup = false,
  }) => _decide(
    proposal,
    changes,
    Decision.accept,
    isGroup: isGroup,
    send: () async {
      final outcome = await _proposals.accept(
        _resume.resumeId,
        proposal,
        changes,
        revision: _resume.queue!.accepted.revision,
      );
      return outcome.map((_) {});
    },
  );

  Future<Outcome<void>> reject(
    ResumeProposal proposal,
    List<ProposalChange> changes, {
    bool isGroup = false,
  }) => _decide(
    proposal,
    changes,
    !isGroup && changes.single.isStale ? Decision.dismiss : Decision.reject,
    isGroup: isGroup,
    send: () => _proposals.reject(_resume.resumeId, proposal, changes),
  );

  Future<Outcome<void>> _decide(
    ResumeProposal proposal,
    List<ProposalChange> changes,
    Decision decision, {
    required bool isGroup,
    required Future<Outcome<void>> Function() send,
  }) async {
    final target = isGroup ? proposal.id : changes.single.id;
    _busy = target;
    _busyDecision = decision;
    _decided = null;
    _isGone = false;
    _alerts.remove(target);
    changed();
    final outcome = await send();
    _busy = null;
    _busyDecision = null;
    if (isDisposed) return outcome;
    switch (outcome) {
      case Done():
        _decided = Decided(decision, changes.length);
        _drop({for (final change in changes) change.id});
        await _reload();
      case Failed(:final failure):
        await _failed(failure, proposal, changes, isGroup: isGroup);
    }
    changed();
    return outcome;
  }

  void _drop(Set<String> ids) {
    final list = _list;
    if (list == null) return;
    _alerts.removeWhere((id, _) => ids.contains(id));
    _list = ResumeProposals(
      revision: list.revision,
      proposals: [
        for (final proposal in list.proposals)
          if (proposal.changes.any((change) => !ids.contains(change.id)))
            ResumeProposal(
              id: proposal.id,
              source: proposal.source,
              changes: [
                for (final change in proposal.changes)
                  if (!ids.contains(change.id)) change,
              ],
            ),
      ],
    );
  }

  Future<void> _reload() async {
    final wasHeld = _isHeld;
    _isHeld = false;
    await load();
    _isHeld = wasHeld;
  }

  Future<void> _failed(
    Failure failure,
    ResumeProposal proposal,
    List<ProposalChange> changes, {
    required bool isGroup,
  }) async {
    final target = isGroup ? proposal.id : changes.single.id;
    if (failure.kind == FailureKind.notFound) {
      _isGone = true;
      await _reload();
      return;
    }
    if (failure.isUncertain) {
      _alerts[target] = const DecisionAlert(DecisionProblem.network);
      return;
    }
    switch ((failure.kind, failure.code)) {
      case (FailureKind.busy, _):
        _alerts[target] = const DecisionAlert(DecisionProblem.busy);
        _pause(failure.retryAfter);
      case (FailureKind.changed, _):
        await _reload();
        _tellAfterReload(
          DecisionProblem.revision,
          proposal,
          changes,
          isGroup: isGroup,
        );
      case (_, 'proposal_changed'):
        await _reload();
        _tellAfterReload(
          DecisionProblem.changed,
          proposal,
          changes,
          isGroup: isGroup,
        );
      case (_, 'proposal_stale'):
        await _reload();
        _tellAfterReload(
          DecisionProblem.stale,
          proposal,
          changes,
          isGroup: isGroup,
        );
      case (_, 'document_invalid'):
        _alerts[target] = const DecisionAlert(DecisionProblem.invalid);
      case (_, 'project_already_linked'):
        _alerts[target] = const DecisionAlert(DecisionProblem.linked);
      default:
        _alerts[target] = const DecisionAlert(DecisionProblem.failed);
    }
  }

  void _tellAfterReload(
    DecisionProblem problem,
    ResumeProposal proposal,
    List<ProposalChange> changes, {
    required bool isGroup,
  }) {
    final listed = _changesOf(proposal.id);
    final now = [
      for (final change in listed)
        if (changes.any(
          (item) => item.id == change.id || _shareAPart(item, change),
        ))
          change,
    ];
    if (isGroup ? listed.isEmpty : now.isEmpty) {
      _isGone = true;
      return;
    }
    final stale = now.where((change) => change.isStale);
    final isStillStale = problem == DecisionProblem.stale && stale.isNotEmpty;
    final target = isGroup
        ? proposal.id
        : (isStillStale ? stale.first : now.first).id;
    _alerts[target] = DecisionAlert(
      problem == DecisionProblem.stale && !isStillStale
          ? DecisionProblem.changed
          : problem,
      staleCount: stale.length,
    );
  }

  void _pause(Duration? wait) {
    if (wait == null || wait <= Duration.zero) return;
    _isWaiting = true;
    _wait?.cancel();
    _wait = Timer(wait, () {
      _isWaiting = false;
      changed();
    });
  }

  List<ProposalChange> acceptable(ResumeProposal proposal) => [
    for (final change in proposal.open)
      if (canShow(change)) change,
  ];

  @override
  void dispose() {
    _wait?.cancel();
    unawaited(_announcements.cancel());
    _resume.removeListener(_resumeChanged);
    super.dispose();
  }
}
