import 'dart:async';
import 'dart:convert';

import '../../document/fields.dart';
import '../../document/project.dart';
import '../../document/revision.dart';
import '../../repositories/account_lease.dart';
import '../../repositories/outcome.dart';
import '../../repositories/project_repository.dart';
import '../../repositories/track.dart';
import '../../repositories/track_draft.dart';
import '../../repositories/track_drafts.dart';
import '../../repositories/track_repository.dart';
import '../core/chips.dart';
import '../core/view_model.dart';

const Duration _draftDelay = Duration(seconds: 1);

enum TrackField { date, kind, title, body, technologies, links, project }

class TrackFormViewModel extends ViewModel {
  TrackFormViewModel(
    this._tracks,
    this._drafts,
    this._projects, {
    required String? entryId,
  }) : _id = entryId ?? newTrackId,
       _owner = _drafts.owner {
    if (_projects.projects == null) unawaited(_projects.load());
    watch(_projects);
    _drafts.addListener(_draftsChanged);
    final draft = _drafts.find(_id);
    if (draft != null) {
      _restore(draft);
    } else if (entryId == null) {
      _use(_blank);
    } else {
      unawaited(load());
    }
  }

  static TrackContent get _blank => TrackContent(
    date: trackDay(DateTime.now()),
    kind: TrackKind.learning,
    title: '',
  );

  final TrackRepository _tracks;
  final TrackDrafts _drafts;
  final ProjectRepository _projects;
  final String _id;
  final AccountLease? _owner;

  TrackEntry? _entry;
  TrackContent? _queued;
  late TrackContent _base;
  bool _isReady = false;
  bool _isBusy = false;
  bool _isGone = false;
  Failure? _loadFailure;
  TrackDraftProblem? _problem;
  bool _wasRestored = false;
  bool _isFinished = false;
  Timer? _typing;
  String _pending = '';
  Set<TrackField> _refused = const {};
  int _generation = 0;

  late String date;
  late TrackKind kind;
  late String title;
  late String body;
  late List<String> technologies;
  late List<TrackLink> links;
  String? projectId;

  bool get isReady => _isReady;

  bool get isBusy => _isBusy;

  bool get isGone => _isGone;

  bool get isNew => _entry == null;

  bool get wasRestored => _wasRestored;

  bool get isQueued => switch (_queued) {
    final TrackContent queued => sameTrack(queued, content),
    null => false,
  };

  int get generation => _generation;

  TrackEntry? get entry => _entry;

  Failure? get loadFailure => _loadFailure;

  TrackDraftProblem? get problem => _problem;

  bool get hasRefusedFields => _refused.isNotEmpty;

  bool refuses(TrackField field) => _refused.contains(field);

  List<String> get suggestions => _tracks.technologies;

  List<LibraryProject> get projects => _projects.projects ?? const [];

  LibraryProject? get project =>
      projectId == null ? null : _projects.find(projectId!);

  static String trackDay(DateTime day) =>
      day.toIso8601String().substring(0, 10);

  bool get titleTooLong => codePoints(title.trim()) > maxTrackTitleLength;

  int get bodyBytes => utf8.encode(body).length;

  bool get bodyTooLong => bodyBytes > maxTrackBodyBytes;

  bool isBadAddress(TrackLink link) {
    final address = withScheme(link.url);
    final isBlank = address.isEmpty && link.label.trim().isEmpty;
    return !isBlank &&
        (address.isEmpty ||
            !isHttpsLink(address) ||
            address.length > maxTrackLinkLength);
  }

  bool isLongLabel(TrackLink link) =>
      codePoints(link.label.trim()) > maxTrackLinkLabelLength;

  TrackContent get content => TrackContent(
    date: date,
    kind: kind,
    title: title.trim(),
    body: body,
    technologies: addChips(
      technologies,
      _pending,
      maxCount: maxTrackTechnologies,
      maxLength: maxTrackTechnologyLength,
    ).values,
    links: [
      for (final link in links)
        if (link.url.trim().isNotEmpty || link.label.trim().isNotEmpty)
          TrackLink(url: withScheme(link.url), label: link.label.trim()),
    ],
    projectId: projectId,
  );

  bool get isChanged => _isReady && !sameTrack(content, _base);

  bool get needsTitle => title.trim().isEmpty;

  bool get hasBadFields =>
      titleTooLong ||
      bodyTooLong ||
      links.any((link) => isBadAddress(link) || isLongLabel(link));

  bool get canSave => isChanged && !_isBusy && !needsTitle && !hasBadFields;

  void typeTechnology(String value) {
    _pending = value;
    _keepSoon();
    changed();
  }

  void _keepSoon() {
    _typing?.cancel();
    _typing = Timer(_draftDelay, keepDraft);
  }

  Future<bool> keepDraft() async {
    _typing?.cancel();
    _typing = null;
    if (!_isReady || _isBusy || _isFinished || !_owner.holds) return true;
    if (isChanged) {
      return _drafts.keep(_id, content, entry: _entry, owner: _owner);
    }
    await _drafts.discard(_id);
    return true;
  }

  void _draftsChanged() {
    if (isDisposed || !_isReady || _isFinished) return;
    final draft = _drafts.find(_id);
    final wasQueued = _queued != null;
    _queued = draft != null && draft.isQueued ? draft.content : null;
    final latest = draft?.entry ?? _drafts.sentAs(_id);
    final known = _entry;
    if (latest != null &&
        (known == null ||
            compareRevision(known.revision, latest.revision) < 0)) {
      _entry = latest;
      _base = latest.content;
      if (isChanged) {
        _keepSoon();
      } else {
        _wasRestored = false;
      }
    }
    if (wasQueued && !_isBusy) _problem = draft?.problem ?? _problem;
    changed();
  }

  void _restore(TrackDraft draft) {
    _entry = draft.entry;
    _use(draft.content);
    _queued = draft.isQueued ? draft.content : null;
    _base = draft.entry?.content ?? _blank;
    _problem = draft.problem;
    _wasRestored = true;
    if (_problem == TrackDraftProblem.projectDeleted) {
      unawaited(_projects.load());
    }
  }

  Future<void> discardDraft() async {
    await _drafts.discard(_id);
    if (isDisposed) return;
    _use(_entry?.content ?? _blank);
    changed();
  }

  void closeProblem() {
    _problem = null;
    changed();
  }

  Future<void> load() async {
    _loadFailure = null;
    changed();
    final known = _tracks.find(_id);
    if (known != null) {
      _entry = known;
      _use(known.content);
      changed();
      return;
    }
    await reload();
  }

  Future<void> reload() async {
    final entryId = _entry?.id ?? _id;
    final outcome = await _tracks.read(entryId);
    if (isDisposed) return;
    switch (outcome) {
      case Done(:final value):
        await _drafts.discard(_id);
        if (isDisposed) return;
        _entry = value;
        _use(value.content);
      case Failed(:final failure):
        if (failure.kind == FailureKind.notFound) {
          _isGone = true;
          _tracks.forget(entryId);
        } else if (_isReady) {
          _problem = TrackDraftProblem.refused;
        } else {
          _loadFailure = failure;
        }
    }
    changed();
  }

  void _use(TrackContent content) {
    _base = content;
    date = content.date;
    kind = content.kind;
    title = content.title;
    body = content.body;
    technologies = content.technologies;
    links = content.links;
    projectId = content.projectId;
    _problem = null;
    _wasRestored = false;
    _pending = '';
    _refused = const {};
    _generation += 1;
    _isReady = true;
  }

  void set(TrackField field, void Function() change) {
    change();
    _refused = _refused.difference({field});
    _keepSoon();
    changed();
  }

  void setLink(int index, {String? url, String? label}) =>
      set(TrackField.links, () {
        links = [
          for (final (at, link) in links.indexed)
            at == index
                ? TrackLink(url: url ?? link.url, label: label ?? link.label)
                : link,
        ];
      });

  void addLink() =>
      set(TrackField.links, () => links = [...links, const TrackLink(url: '')]);

  void removeLink(int index) => set(TrackField.links, () {
    links = [...links]..removeAt(index);
    _generation += 1;
  });

  Future<TrackSaveResult> save({required bool isOffline}) async {
    _typing?.cancel();
    _isBusy = true;
    _problem = null;
    _refused = const {};
    changed();
    final sent = await _drafts.submit(
      _id,
      content,
      entry: _entry,
      isOffline: isOffline,
    );
    _isBusy = false;
    if (sent.result != TrackSaveResult.failed) {
      _isFinished = true;
      return sent.result;
    }
    if (isDisposed) return sent.result;
    _problem = sent.draft?.problem ?? TrackDraftProblem.refused;
    if (_problem == TrackDraftProblem.projectDeleted) {
      projectId = null;
      unawaited(_projects.load());
    }
    _refused = {
      for (final issue in [...?sent.failure?.issues]) ?_fieldOf(issue.path),
    };
    changed();
    return sent.result;
  }

  static TrackField? _fieldOf(String path) {
    final name = path
        .split(RegExp('[./]'))
        .firstWhere((part) => part.isNotEmpty, orElse: () => '');
    return name == 'projectId'
        ? TrackField.project
        : TrackField.values.asNameMap()[name];
  }

  Future<Outcome<void>> delete() async {
    final outcome = await _tracks.delete(_entry!);
    final isGone = switch (outcome) {
      Done() => true,
      Failed(:final failure) => failure.kind == FailureKind.notFound,
    };
    if (isGone) {
      _isFinished = true;
      _typing?.cancel();
      await _drafts.discard(_id);
    }
    return outcome;
  }

  @override
  void dispose() {
    if (_typing?.isActive ?? false) scheduleMicrotask(keepDraft);
    _drafts.removeListener(_draftsChanged);
    super.dispose();
  }
}
