import '../../document/public_page.dart';
import '../../repositories/outcome.dart';
import '../../repositories/publish_repository.dart';
import '../../repositories/resume_repository.dart';
import '../core/view_model.dart';
import '../resume/resume_view_model.dart';

enum PublishResult { none, published, unpublished }

enum PublishBlock { none, saving, conflict, issue, address, fields, private }

class PublishViewModel extends ViewModel {
  PublishViewModel(this._resume, this._publish)
    : _draft = _opening(PublishSettings.of(_resume.savedMetadata)),
      _stored = PublishSettings.of(_resume.savedMetadata) {
    _resume.addListener(_resumeChanged);
  }

  final ResumeViewModel _resume;
  final PublishRepository _publish;

  PublishSettings _draft;
  PublishSettings _stored;
  bool _isBusy = false;
  PublishResult _result = PublishResult.none;
  Failure? _failure;

  int _results = 0;

  static PublishSettings _opening(PublishSettings stored) =>
      stored.slug.isEmpty && !stored.live
      ? stored.copyWith(live: true)
      : stored;

  int get results => _results;

  PublishSettings get draft => _draft;

  PublishSettings get stored => _stored;

  bool get isBusy => _isBusy;

  PublishResult get result => _result;

  Failure? get failure => _failure;

  bool get isUnpublishing => _stored.live && !_draft.live;

  bool get changesAddress =>
      _stored.live && _draft.live && _draft.slug.trim() != _stored.slug;

  bool get turnsReviewOff => _stored.reviewEnabled && !_draft.reviewEnabled;

  int get waiting => _resume.savedMetadata.pendingChangeCount;

  bool get isUncertain => _failure?.isUncertain ?? false;

  PublishBlock get block => _resume.conflicts.isNotEmpty
      ? PublishBlock.conflict
      : _resume.hasIssues
      ? PublishBlock.issue
      : _resume.hasUnsent
      ? PublishBlock.saving
      : _draft.slug.trim().isEmpty
      ? (_draft.live ? PublishBlock.address : PublishBlock.private)
      : !isSlugValid ||
            publicTitleProblem(_draft.publicTitle) != null ||
            !isPublicIcon(_draft.faviconEmoji)
      ? PublishBlock.fields
      : PublishBlock.none;

  bool get isSlugValid {
    final slug = _draft.slug.trim();
    return slug == _stored.slug || isPublicSlug(slug);
  }

  bool get canSubmit => !_isBusy && block == PublishBlock.none;

  String? issueOf(String field) {
    final failure = _failure;
    if (failure == null) return null;
    if (field == 'slug' && failure.code == 'slug_taken') return 'slug_taken';
    return failure.issues
        .where((issue) => issue.path.split(RegExp('[./]')).last == field)
        .firstOrNull
        ?.code;
  }

  bool get hasFieldIssue => const [
    'slug',
    'publicTitle',
    'faviconEmoji',
    'showcaseEnabled',
    'showcaseRole',
  ].any((field) => issueOf(field) != null);

  void change(PublishSettings settings) {
    _draft = settings;
    _failure = null;
    _result = PublishResult.none;
    changed();
  }

  void closeFailure() {
    _failure = null;
    changed();
  }

  void setLive({required bool live}) => change(
    live
        ? _draft.copyWith(live: true)
        : _draft.copyWith(
            live: false,
            downloadEnabled: false,
            seoGeoEnabled: false,
          ),
  );

  void _resumeChanged() {
    if (!_resume.isReady || _isBusy) return;
    final latest = PublishSettings.of(_resume.savedMetadata);
    if (!_isSame(latest, _stored)) {
      final isUntouched = _isSame(_draft, _opening(_stored));
      _stored = latest;
      if (isUntouched) _draft = _opening(latest);
    }
    changed();
  }

  static bool _isSame(PublishSettings one, PublishSettings other) =>
      one.fingerprint.join('\n') == other.fingerprint.join('\n');

  Future<Outcome<void>> submit({bool isRepeat = false}) async {
    _isBusy = true;
    _failure = null;
    _result = PublishResult.none;
    changed();
    final outcome = await _publish.publish(_resume.resumeId, _draft);
    _isBusy = false;
    if (isDisposed) return outcome.map((_) {});
    switch (outcome) {
      case Done(:final value):
        _stored = PublishSettings.of(value.metadata);
        _draft = _stored;
        _result = _stored.live
            ? PublishResult.published
            : PublishResult.unpublished;
        _results += 1;
      case Failed(:final failure):
        if (failure.kind != FailureKind.reauthRequired || isRepeat) {
          _failure = failure;
        }
        if (issueOf('slug') != null) _results += 1;
        if (failure.kind == FailureKind.changed) {
          _stored = PublishSettings.of(_resume.savedMetadata);
          _draft = _opening(_stored);
        }
    }
    changed();
    return outcome.map((_) {});
  }

  bool get isBlockedBySaving => _failure?.code == unsentChangesCode;

  @override
  void dispose() {
    _resume.removeListener(_resumeChanged);
    super.dispose();
  }
}
