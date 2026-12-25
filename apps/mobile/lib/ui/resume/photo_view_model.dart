import 'dart:typed_data';

import '../../document/document_view.dart';
import '../../document/json.dart';
import '../../repositories/outcome.dart';
import '../../repositories/photo_repository.dart';
import '../../repositories/resume_repository.dart';
import '../core/device_services.dart';
import '../core/view_model.dart';
import 'resume_view_model.dart';

enum PhotoProblem { none, type, tooLarge, blocked, failed }

class PhotoViewModel extends ViewModel {
  PhotoViewModel(this._resume, this._photos, this._device) {
    _resume.addListener(_resumeChanged);
    _resumeChanged();
  }

  final ResumeViewModel _resume;
  final PhotoRepository _photos;
  final DeviceServices _device;

  String? _shownKey;
  Uint8List? _bytes;
  Future<void> _reading = Future.value();
  bool _isLoading = false;
  bool _isUploading = false;
  PhotoProblem _problem = PhotoProblem.none;
  Failure? _failure;

  Json? get photo => photoOf(_resume.document);

  Uint8List? get bytes => _bytes;

  bool get isLoading => _isLoading;

  bool get isMissing => photo != null && _bytes == null && !_isLoading;

  Future<void> get read => _reading;

  bool get isUploading => _isUploading;

  PhotoProblem get problem => _problem;

  Failure? get failure => _failure;

  void _resumeChanged() {
    final key = photo?['key'] as String?;
    if (key == _shownKey) return;
    _shownKey = key;
    _bytes = null;
    if (key != null) _reading = _read(key);
    changed();
  }

  Future<void> _read(String key) async {
    _isLoading = true;
    final outcome = await _photos.read(_resume.resumeId, key);
    if (isDisposed || _shownKey != key) return;
    _isLoading = false;
    if (outcome case Done(:final value)) _bytes = value;
    changed();
  }

  Future<bool> replace() async {
    final Uint8List? picked;
    try {
      picked = await _device.pickPhoto();
    } on Object {
      _problem = PhotoProblem.failed;
      changed();
      return false;
    }
    if (picked == null) return false;
    final type = photoMediaType(picked);
    _failure = null;
    _problem = type == null
        ? PhotoProblem.type
        : picked.length > maxPhotoBytes
        ? PhotoProblem.tooLarge
        : PhotoProblem.none;
    if (_problem != PhotoProblem.none) {
      changed();
      return false;
    }
    _isUploading = true;
    changed();
    final outcome = await _photos.upload(_resume.resumeId, picked, type!);
    _isUploading = false;
    return _finish(outcome);
  }

  Future<Outcome<void>> delete() async {
    final outcome = await _photos.delete(_resume.resumeId);
    await _finish(outcome);
    return outcome;
  }

  Future<bool> _finish(Outcome<Object?> outcome) async {
    switch (outcome) {
      case Done():
        _problem = PhotoProblem.none;
      case Failed(:final failure):
        _failure = failure;
        _problem = failure.code == unsentChangesCode
            ? PhotoProblem.blocked
            : PhotoProblem.failed;
    }
    changed();
    return outcome is Done;
  }

  @override
  void dispose() {
    _resume.removeListener(_resumeChanged);
    super.dispose();
  }
}
