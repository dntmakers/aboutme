import 'dart:typed_data';

import '../api/operation.dart';
import '../api/request.dart';
import '../document/resume.dart';
import '../document/revision.dart';
import 'account_lease.dart';
import 'outcome.dart';
import 'resume_repository.dart';

const int maxPhotoBytes = 2 * 1024 * 1024;

String? photoMediaType(Uint8List bytes) {
  bool startsWith(List<int> mark) =>
      bytes.length >= mark.length &&
      [for (final (index, value) in mark.indexed) bytes[index] == value]
          .every((same) => same);
  if (startsWith([0xFF, 0xD8, 0xFF])) return 'image/jpeg';
  if (startsWith([0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A])) {
    return 'image/png';
  }
  return null;
}

class PhotoRepository {
  PhotoRepository(this._resumes, this._scope);

  final AccountScope _scope;
  final ResumeRepository _resumes;
  final Map<String, ({String key, Uint8List bytes})> _kept = {};

  Uint8List? kept(String resumeId, String photoKey) {
    final photo = _kept[resumeId];
    return photo?.key == photoKey ? photo?.bytes : null;
  }

  Future<Outcome<Uint8List>> read(String resumeId, String photoKey) async {
    final known = kept(resumeId, photoKey);
    if (known != null) return Done(known);
    final lease = _scope.current;
    final outcome = (await _resumes.readPhoto(resumeId)).within(lease);
    return outcome.map((response) {
      _kept[resumeId] = (key: photoKey, bytes: response.bytes);
      return response.bytes;
    });
  }

  Future<Outcome<AcceptedResume>> upload(
    String resumeId,
    Uint8List bytes,
    String mediaType,
  ) => _resumes.changeDirectly(
    resumeId,
    name: 'photo',
    intent: '${identityHashCode(bytes)}:${bytes.length}',
    build: (accepted, key) => ApiRequest(
      ApiOperation.uploadResumePhoto,
      path: {'id': resumeId},
      file: ApiFile(
        field: 'file',
        bytes: bytes,
        fileName: 'photo.${mediaType.split('/').last}',
        mediaType: mediaType,
      ),
      ifMatch: revisionTag(accepted.revision),
      idempotencyKey: key,
      timeout: documentTimeout,
    ),
  );

  Future<Outcome<void>> delete(String resumeId) =>
      _resumes.deletePhoto(resumeId);

  void forget(String resumeId) => _kept.remove(resumeId);

  void clear() => _kept.clear();
}
