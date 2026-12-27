import '../storage/keyed_files.dart';

class UnreadableJournals {
  UnreadableJournals(this._files);

  final KeyedFiles _files;
  final Map<String, String?> _texts = {};

  Iterable<String> get ids => _texts.keys;

  bool holds(String id) => _texts.containsKey(id);

  String? textOf(String id) => _texts[id];

  Future<void> restore() async {
    for (final file in await _files.readAside()) {
      _keep(file);
    }
  }

  Future<void> setAside(StoredFile file) async {
    await _files.setAside(file.key);
    _keep(file);
  }

  Future<void> dismiss(String id) async {
    _texts.remove(id);
    await _files.removeAside(id);
  }

  void clear() => _texts.clear();

  void _keep(StoredFile file) {
    final text = file.contents;
    _texts[file.key] = text == null || text.trim().isEmpty ? null : text;
  }
}
