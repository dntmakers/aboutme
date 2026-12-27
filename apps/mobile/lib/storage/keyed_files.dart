import 'dart:convert';
import 'dart:io';

import 'atomic_file.dart';

final RegExp _key = RegExp(r'^[a-z0-9-]{1,64}$');
const String _stored = '.json';
const String _aside = '.unreadable';

class StoredFile {
  const StoredFile({required this.key, required this.contents});

  final String key;
  final String? contents;
}

class KeyedFiles {
  const KeyedFiles(this.directory);

  final Directory directory;

  File _file(String key, [String ending = _stored]) {
    if (!_key.hasMatch(key)) throw ArgumentError('unexpected storage key');
    return File('${directory.path}/$key$ending');
  }

  Future<void> write(String key, String contents) =>
      writeAtomically(_file(key), utf8.encode(contents));

  Future<String?> read(String key) => _read(_file(key));

  static Future<String?> _read(File file) async {
    try {
      return utf8.decode(await file.readAsBytes());
    } on PathNotFoundException {
      return null;
    } on FormatException {
      return null;
    }
  }

  Future<void> remove(String key) => removeIfPresent(_file(key));

  Future<void> setAside(String key) async {
    try {
      await _file(key).rename(_file(key, _aside).path);
    } on PathNotFoundException {
      return;
    }
  }

  Future<void> removeAside(String key) => removeIfPresent(_file(key, _aside));

  Future<List<StoredFile>> readAll() => _readEach(_stored);

  Future<List<StoredFile>> readAside() => _readEach(_aside);

  Future<Set<String>> keys() async => {
    ...await _keysOf(_stored),
    ...await _keysOf(_aside),
  };

  Future<List<StoredFile>> _readEach(String ending) async => [
    for (final key in await _keysOf(ending))
      StoredFile(key: key, contents: await _read(_file(key, ending))),
  ];

  Future<List<String>> _keysOf(String ending) async {
    if (!directory.existsSync()) return const [];
    final keys = <String>[];
    await for (final entity in directory.list()) {
      final name = entity.uri.pathSegments.last;
      if (entity is! File || !name.endsWith(ending)) continue;
      final key = name.substring(0, name.length - ending.length);
      if (_key.hasMatch(key)) keys.add(key);
    }
    return keys..sort();
  }

  Future<void> clear() => removeIfPresent(directory);
}
