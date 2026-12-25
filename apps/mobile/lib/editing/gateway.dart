import '../document/json.dart';
import '../document/resume.dart';
import 'attempt.dart';

class FieldIssue {
  const FieldIssue({required this.path, required this.code});

  factory FieldIssue.fromJson(Json value) => FieldIssue(
    path: readString(value, 'path'),
    code: readString(value, 'code'),
  );

  final String path;
  final String code;
}

sealed class WriteResult {
  const WriteResult();
}

class WriteComplete extends WriteResult {
  const WriteComplete(this.accepted);

  final AcceptedResume accepted;
}

class WriteChildAcknowledged extends WriteResult {
  const WriteChildAcknowledged(this.revision);

  final String revision;
}

class WriteStale extends WriteResult {
  const WriteStale({required this.document, required this.revision});

  final Json document;
  final String revision;
}

class WriteSessionLost extends WriteResult {
  const WriteSessionLost();
}

class WriteInvalid extends WriteResult {
  const WriteInvalid(this.issues);

  final List<FieldIssue> issues;
}

class WriteDeferred extends WriteResult {
  const WriteDeferred(this.retryAfter);

  final Duration retryAfter;
}

class WriteKeyReused extends WriteResult {
  const WriteKeyReused();
}

class WriteRejected extends WriteResult {
  const WriteRejected(this.code);

  final String code;
}

class WriteUnknown extends WriteResult {
  const WriteUnknown({required this.transport});

  final bool transport;
}

sealed class ReadResult {
  const ReadResult();
}

class ReadComplete extends ReadResult {
  const ReadComplete(this.accepted);

  final AcceptedResume accepted;
}

class ReadUnchanged extends ReadResult {
  const ReadUnchanged();
}

class ReadGone extends ReadResult {
  const ReadGone();
}

class ReadSessionLost extends ReadResult {
  const ReadSessionLost();
}

class ReadUnsupported extends ReadResult {
  const ReadUnsupported();
}

class ReadFailed extends ReadResult {
  const ReadFailed({this.retryAfter = Duration.zero, this.transport = false});

  final Duration retryAfter;
  final bool transport;
}

abstract interface class ResumeGateway {
  String? get accountId;

  Future<WriteResult> dispatch(FrozenAttempt attempt);

  Future<ReadResult> read(String resumeId, {String? knownRevision});
}
