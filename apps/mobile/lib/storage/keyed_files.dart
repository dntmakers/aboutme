import 'dart:convert';
import 'dart:io';

import 'atomic_file.dart';

final RegExp _key = RegExp(r'^[a-z0-9-]{1,64}$');

class StoredFile {
  const StoredFile({required this.key, required this.contents});

  final String key;
  final String? contents;
}

class KeyedFiles {
  const KeyedFiles(this.directory);

  final Directory directory;

  File _file(String key) {
    if (!_key.hasMatch(key)) throw ArgumentError('unexpected storage key');
    return File('${directory.path}/$key.json');
  }

  Future<void> write(String key, String contents) =>
      writeAtomically(_file(key), utf8.encode(contents));

  Future<String?> read(String key) async {
    try {
      return await _file(key).readAsString();
    } on PathNotFoundException {
      return null;
    } on FormatException {
      return null;
    }
  }

  Future<void> remove(String key) => removeIfPresent(_file(key));

  Future<void> setAside(String key) async {
    try {
      await _file(key).rename('${directory.path}/$key.unreadable');
    } on PathNotFoundException {
      return;
    }
  }

  Future<List<StoredFile>> readAll() async {
    if (!directory.existsSync()) return const [];
    final files = <StoredFile>[];
    await for (final entity in directory.list()) {
      final name = entity.uri.pathSegments.last;
      if (entity is! File || !name.endsWith('.json')) continue;
      final key = name.substring(0, name.length - '.json'.length);
      if (!_key.hasMatch(key)) continue;
      files.add(StoredFile(key: key, contents: await read(key)));
    }
    files.sort((left, right) => left.key.compareTo(right.key));
    return files;
  }

  Future<void> clear() => removeIfPresent(directory);
}
