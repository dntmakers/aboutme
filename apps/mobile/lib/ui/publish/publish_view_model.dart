import '../../document/public_page.dart';
import '../../repositories/outcome.dart';
import '../../repositories/publish_repository.dart';
import '../../repositories/resume_repository.dart';
import '../core/view_model.dart';
import '../resume/resume_view_model.dart';

enum PublishResult { none, published, kept }

enum PublishBlock { none, saving, conflict, issue, address, fields, unchanged }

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
  bool _staysPrivate = false;

  static PublishSettings _opening(PublishSettings stored) =>
      stored.live ? stored : stored.copyWith(live: true);

  PublishSettings _start(PublishSettings stored) =>
      _staysPrivate ? stored : _opening(stored);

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
      : _draft.live && _draft.slug.trim().isEmpty
      ? PublishBlock.address
      : !isUncertain && _draft.isSameAs(_stored)
      ? PublishBlock.unchanged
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

  void closeResult() {
    _result = PublishResult.none;
    changed();
  }

  void _resumeChanged() {
    if (!_resume.isReady || _isBusy) return;
    final latest = PublishSettings.of(_resume.savedMetadata);
    if (!latest.isSameAs(_stored)) {
      final isUntouched = _draft.isSameAs(_start(_stored));
      _stored = latest;
      if (isUntouched) _draft = _start(latest);
    }
    changed();
  }

  Future<Outcome<void>> submit({bool isResend = false}) async {
    _isBusy = true;
    _failure = null;
    _result = PublishResult.none;
    changed();
    final outcome = await _publish.publish(
      _resume.resumeId,
      _draft,
      isResend: isResend,
    );
    _isBusy = false;
    if (isDisposed) return outcome.map((_) {});
    switch (outcome) {
      case Done(:final value):
        _stored = PublishSettings.of(value.metadata);
        _draft = _stored;
        _staysPrivate = !_stored.live;
        _result = _stored.live ? PublishResult.published : PublishResult.kept;
        if (_stored.live) _results += 1;
      case Failed(:final failure):
        if (failure.kind != FailureKind.reauthRequired || isResend) {
          _failure = failure;
        }
        if (failure.kind == FailureKind.changed) {
          _staysPrivate = !_draft.live;
          _stored = PublishSettings.of(_resume.savedMetadata);
          _draft = _start(_stored);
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
