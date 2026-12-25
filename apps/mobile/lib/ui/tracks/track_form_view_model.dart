import 'dart:async';

import 'dart:convert';

import '../../document/fields.dart';
import '../../document/project.dart';
import '../../repositories/outcome.dart';
import '../../repositories/project_repository.dart';
import '../../repositories/track.dart';
import '../../repositories/track_repository.dart';
import '../core/view_model.dart';

enum TrackField { date, kind, title, body, technologies, links, project }

enum TrackSaveResult { saved, gone, failed }

enum TrackProblem { changed, projectDeleted, full, failed }

class TrackFormViewModel extends ViewModel {
  TrackFormViewModel(this._tracks, this._projects, {required this.entryId}) {
    if (_projects.projects == null) unawaited(_projects.load());
    watch(_projects);
    final id = entryId;
    if (id == null) {
      _use(
        TrackContent(
          date: trackDay(DateTime.now()),
          kind: TrackKind.learning,
          title: '',
        ),
      );
    } else {
      unawaited(load());
    }
  }

  final TrackRepository _tracks;
  final ProjectRepository _projects;
  final String? entryId;

  TrackEntry? _entry;
  late TrackContent _base;
  bool _isReady = false;
  bool _isBusy = false;
  bool _isGone = false;
  Failure? _loadFailure;
  TrackProblem? _problem;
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

  bool get isNew => entryId == null;

  int get generation => _generation;

  TrackEntry? get entry => _entry;

  Failure? get loadFailure => _loadFailure;

  TrackProblem? get problem => _problem;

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
    final isBlank = link.url.trim().isEmpty && link.label.trim().isEmpty;
    return !isBlank &&
        (!isHttpsLink(link.url.trim()) ||
            link.url.trim().length > maxTrackLinkLength);
  }

  bool isLongLabel(TrackLink link) =>
      codePoints(link.label.trim()) > maxTrackLinkLabelLength;

  TrackContent get content => TrackContent(
    date: date,
    kind: kind,
    title: title.trim(),
    body: body,
    technologies: technologies,
    links: [
      for (final link in links)
        if (link.url.trim().isNotEmpty || link.label.trim().isNotEmpty)
          TrackLink(url: link.url.trim(), label: link.label.trim()),
    ],
    projectId: projectId,
  );

  bool get isChanged =>
      _isReady && jsonEncode(content.toJson()) != jsonEncode(_base.toJson());

  bool get canSave =>
      isChanged &&
      !_isBusy &&
      title.trim().isNotEmpty &&
      !titleTooLong &&
      !bodyTooLong &&
      !links.any((link) => isBadAddress(link) || isLongLabel(link));

  Future<void> load() async {
    _loadFailure = null;
    changed();
    final known = _tracks.find(entryId!);
    if (known != null) {
      _entry = known;
      _use(known.content);
      changed();
      return;
    }
    await reload();
  }

  Future<void> reload() async {
    final outcome = await _tracks.read(entryId!);
    if (isDisposed) return;
    switch (outcome) {
      case Done(:final value):
        _entry = value;
        _use(value.content);
      case Failed(:final failure):
        if (failure.kind == FailureKind.notFound) {
          _isGone = true;
          _tracks.forget(entryId!);
        } else if (_isReady) {
          _problem = TrackProblem.failed;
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
    _refused = const {};
    _generation += 1;
    _isReady = true;
  }

  void set(TrackField field, void Function() change) {
    change();
    _refused = _refused.difference({field});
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

  Future<TrackSaveResult> save() async {
    _isBusy = true;
    _problem = null;
    _refused = const {};
    changed();
    final entry = _entry;
    final outcome = entry == null
        ? await _tracks.create(content)
        : await _tracks.replace(entry, content);
    _isBusy = false;
    if (isDisposed) return TrackSaveResult.failed;
    if (outcome case Failed(:final failure)) {
      if (failure.kind == FailureKind.notFound &&
          failure.code == 'track_entry_not_found') {
        _tracks.forget(entry!.id);
        return TrackSaveResult.gone;
      }
      _problem = switch ((failure.kind, failure.code)) {
        (FailureKind.changed, _) => TrackProblem.changed,
        (_, 'project_not_found') => TrackProblem.projectDeleted,
        (_, 'track_limit') => TrackProblem.full,
        (_, 'document_invalid') => null,
        _ => TrackProblem.failed,
      };
      if (_problem == TrackProblem.projectDeleted) {
        projectId = null;
        unawaited(_projects.load());
      }
      if (failure.code == 'document_invalid') {
        _refused = {for (final issue in failure.issues) ?_fieldOf(issue.path)};
        if (_refused.isEmpty) _problem = TrackProblem.failed;
      }
      changed();
      return TrackSaveResult.failed;
    }
    return TrackSaveResult.saved;
  }

  static TrackField? _fieldOf(String path) {
    final name = path
        .split(RegExp('[./]'))
        .firstWhere((part) => part.isNotEmpty, orElse: () => '');
    return name == 'projectId'
        ? TrackField.project
        : TrackField.values.asNameMap()[name];
  }

  Future<Outcome<void>> delete() => _tracks.delete(_entry!);
}
