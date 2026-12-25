import '../editing/journal.dart';
import '../storage/keyed_files.dart';

class FileJournalStore implements JournalStore {
  const FileJournalStore(this._files);

  final KeyedFiles _files;

  @override
  Future<void> write(String resumeId, String contents) =>
      _files.write(resumeId, contents);

  @override
  Future<void> remove(String resumeId) => _files.remove(resumeId);
}
