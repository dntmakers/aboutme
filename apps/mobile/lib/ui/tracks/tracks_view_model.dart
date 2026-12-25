import 'dart:async';

import '../../document/project.dart';
import '../../repositories/outcome.dart';
import '../../repositories/project_repository.dart';
import '../../repositories/track.dart';
import '../../repositories/track_draft.dart';
import '../../repositories/track_drafts.dart';
import '../../repositories/track_repository.dart';
import '../core/view_model.dart';

const Duration _searchDelay = Duration(milliseconds: 300);

class UnlinkedTrack {
  const UnlinkedTrack({
    required this.entryId,
    required this.projectId,
    required this.projectName,
    required this.isNewProject,
  });

  final String entryId;
  final String projectId;
  final String projectName;
  final bool isNewProject;
}

class TracksViewModel extends ViewModel {
  TracksViewModel(this._tracks, this._drafts, this._projects, String? projectId)
    : _search = projectId == null ? _tracks.filter.search : '' {
    watch(_tracks);
    watch(_drafts);
    watch(_projects);
    if (_projects.projects == null) unawaited(_projects.load());
    if (projectId == null) {
      unawaited(refresh());
    } else {
      unawaited(show(TrackFilter(projectId: projectId)));
    }
  }

  final TrackRepository _tracks;
  final TrackDrafts _drafts;
  final ProjectRepository _projects;
  Timer? _typing;
  String _search;
  Failure? _failure;
  bool _isLoadingMore = false;
  bool _moreFailed = false;
  bool _isLinking = false;
  UnlinkedTrack? _unlinked;

  List<TrackDraft> get drafts => _drafts.all;

  Future<void> discard(TrackDraft draft) => _drafts.discard(draft.id);

  List<TrackEntry>? get entries => _tracks.entries;

  int get total => _tracks.total;

  bool get isFull => total >= maxTrackEntries;

  bool get hasMore => _tracks.hasMore;

  bool get isLoadingMore => _isLoadingMore;

  bool get moreFailed => _moreFailed;

  TrackFilter get filter => _tracks.filter;

  List<String> get technologies => _tracks.technologies;

  List<LibraryProject>? get projects => _projects.projects;

  Failure? get failure => _failure;

  String get search => _search;

  UnlinkedTrack? get unlinked => _unlinked;

  bool get isLinking => _isLinking;

  set unlinked(UnlinkedTrack? value) {
    _unlinked = value;
    changed();
  }

  LibraryProject? projectOf(String? id) =>
      id == null ? null : _projects.find(id);

  Future<void> refresh() => _read(_tracks.load());

  Future<void> show(TrackFilter filter) {
    _search = filter.search;
    return _read(_tracks.show(filter));
  }

  void type(String value) {
    _search = value;
    _typing?.cancel();
    _typing = Timer(_searchDelay, () => find(value));
  }

  void find(String value) {
    _typing?.cancel();
    _search = value;
    final search = String.fromCharCodes(
      value.trim().runes.take(maxTrackSearchLength),
    ).trim();
    if (search == filter.search) return;
    unawaited(
      _read(
        _tracks.show(
          TrackFilter(
            search: search,
            kind: filter.kind,
            technology: filter.technology,
            projectId: filter.projectId,
          ),
        ),
      ),
    );
  }

  Future<void> _read(Future<Outcome<void>> read) async {
    final outcome = await read;
    if (isDisposed) return;
    _moreFailed = false;
    _failure = switch (outcome) {
      Done() => null,
      Failed(:final failure) => failure,
    };
    changed();
  }

  Future<String?> more() async {
    final count = entries?.length ?? 0;
    _isLoadingMore = true;
    _moreFailed = false;
    changed();
    final outcome = await _tracks.loadMore();
    _isLoadingMore = false;
    _moreFailed = outcome is Failed;
    changed();
    final list = entries ?? const <TrackEntry>[];
    return outcome is Done && list.length > count ? list[count].id : null;
  }

  Future<Outcome<void>> delete(TrackEntry entry) => _tracks.delete(entry);

  Future<bool> linkAgain() async {
    final unlinked = _unlinked;
    final entry = unlinked == null ? null : _tracks.find(unlinked.entryId);
    if (unlinked == null || entry == null) return false;
    _isLinking = true;
    changed();
    final outcome = await _tracks.replace(
      entry,
      entry.content.linkedTo(unlinked.projectId),
    );
    _isLinking = false;
    if (outcome is Done) _unlinked = null;
    changed();
    return outcome is Done;
  }

  @override
  void dispose() {
    _typing?.cancel();
    super.dispose();
  }
}
