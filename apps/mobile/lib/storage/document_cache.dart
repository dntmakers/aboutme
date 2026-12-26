import 'dart:convert';
import 'dart:io';

import 'keyed_files.dart';

const int cacheMaxBytes = 16 * 1024 * 1024;

class DocumentCache {
  DocumentCache(
    Directory directory, {
    this.maxBytes = cacheMaxBytes,
    this._now = DateTime.now,
  }) : _files = KeyedFiles(directory);

  final int maxBytes;
  final KeyedFiles _files;
  final DateTime Function() _now;
  Future<void> _last = Future.value();

  Future<String?> read(String accountId, String key) async {
    final entry = await _files.read(key);
    if (entry == null) return null;
    final owner = '$accountId\n';
    if (!entry.startsWith(owner)) {
      await remove(key);
      return null;
    }
    await _touch(key);
    return entry.substring(owner.length);
  }

  Future<void> write(String accountId, String key, String contents) =>
      _inOrder(() async {
        final entry = '$accountId\n$contents';
        if (utf8.encode(entry).length > maxBytes) return _files.remove(key);
        await _files.write(key, entry);
        await _touch(key);
        await _trim();
      });

  Future<void> remove(String key) => _inOrder(() => _files.remove(key));

  Future<void> settled() => _last;

  Future<void> clear() async {
    await _inOrder(_files.clear);
    final directory = _files.directory;
    if (directory.existsSync()) {
      throw FileSystemException('the cache is still there', directory.path);
    }
  }

  Future<void> _inOrder(Future<void> Function() action) {
    final next = _last.then((_) async {
      try {
        await action();
      } on FileSystemException {
        return;
      }
    });
    _last = next;
    return next;
  }

  Future<void> _touch(String key) async {
    try {
      await File('${_files.directory.path}/$key.json').setLastModified(_now());
    } on FileSystemException {
      return;
    }
  }

  Future<void> _trim() async {
    final files = <(File, FileStat)>[
      await for (final entity in _files.directory.list())
        if (entity is File) (entity, entity.statSync()),
    ];
    var total = files.fold(0, (sum, file) => sum + file.$2.size);
    files.sort((left, right) => left.$2.modified.compareTo(right.$2.modified));
    for (final (file, stat) in files) {
      if (total <= maxBytes) return;
      await file.delete();
      total -= stat.size;
    }
  }
}
