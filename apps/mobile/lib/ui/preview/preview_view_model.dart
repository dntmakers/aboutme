import 'dart:async';

import '../../repositories/outcome.dart';
import '../../repositories/pdf_repository.dart';
import '../core/app_state.dart';
import '../core/device_services.dart';
import '../core/view_model.dart';
import '../resume/resume_view_model.dart';

const Duration previewInterval = Duration(seconds: 10);

class PreviewViewModel extends ViewModel {
  PreviewViewModel(this._resume, this._pdfs, this._device, this._state) {
    _resume.addListener(_resumeChanged);
    _state.addListener(_resumeChanged);
    unawaited(_start());
  }

  final ResumeViewModel _resume;
  final PdfRepository _pdfs;
  final DeviceServices _device;
  final AppState _state;

  double _width = 0;
  ResumePdf? _pdf;
  List<PdfPagePicture>? _pages;
  Failure? _failure;
  bool _isLoading = false;
  DateTime? _lastRequest;
  DateTime? _notBefore;
  Timer? _timer;

  List<PdfPagePicture>? get pages => _pages;

  Failure? get failure => _failure;

  bool get isLoading => _isLoading;

  bool get isLatest =>
      !_resume.hasUnsent && _pdf?.revision == _resume.queue?.accepted.revision;

  bool get isWaiting => _notBefore?.isAfter(DateTime.now()) ?? false;

  set width(double value) {
    if (value <= 0 || _width == value) return;
    _width = value;
    final pdf = _pdf;
    if (pdf != null) unawaited(_draw(pdf));
  }

  Future<void> _start() async {
    final kept = _pdfs.kept(_resume.resumeId);
    if (kept != null) await _draw(kept);
    await _resume.queue?.settle();
    if (!isDisposed) await load();
  }

  void _resumeChanged() {
    if (isDisposed) return;
    final revision = _resume.queue?.accepted.revision;
    if (revision != null &&
        revision != _pdf?.revision &&
        !_state.isOffline &&
        _failure == null) {
      _schedule();
    }
    changed();
  }

  void _schedule() {
    if (_timer != null || _isLoading) return;
    final last = _lastRequest;
    final wait = last == null
        ? Duration.zero
        : previewInterval - DateTime.now().difference(last);
    _timer = Timer(wait.isNegative ? Duration.zero : wait, () {
      _timer = null;
      unawaited(load());
    });
  }

  Future<void> load() async {
    final queue = _resume.queue;
    if (_isLoading || isDisposed || queue == null) return;
    if (_state.isOffline && _pdf != null) return;
    _isLoading = true;
    _failure = null;
    changed();
    if (_pdf?.revision != queue.accepted.revision) {
      _lastRequest = DateTime.now();
    }
    final outcome = await _pdfs.load(_resume.resumeId, queue.accepted.revision);
    if (isDisposed) return;
    _isLoading = false;
    switch (outcome) {
      case Done(:final value):
        await _draw(value);
        if (!isDisposed && queue.accepted.revision != value.revision) {
          _schedule();
        }
      case Failed(:final failure):
        _failure = failure;
        final wait = failure.retryAfter;
        if (wait != null) {
          _notBefore = DateTime.now().add(wait);
          _timer?.cancel();
          _timer = Timer(wait, () {
            _timer = null;
            _notBefore = null;
            changed();
          });
        }
    }
    changed();
  }

  Future<void> _draw(ResumePdf pdf) async {
    _pdf = pdf;
    if (_width <= 0) return;
    try {
      _pages = await _device.readPdf(pdf.file, width: _width);
    } on Object {
      _failure = const Failure(FailureKind.unexpected);
    }
    changed();
  }

  @override
  void dispose() {
    _timer?.cancel();
    _resume.removeListener(_resumeChanged);
    _state.removeListener(_resumeChanged);
    super.dispose();
  }
}
