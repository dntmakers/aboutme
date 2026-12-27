import 'dart:io';

import 'package:aboutme/storage/app_storage.dart';
import 'package:aboutme/storage/atomic_file.dart';
import 'package:aboutme/storage/document_cache.dart';
import 'package:aboutme/storage/keyed_files.dart';
import 'package:aboutme/storage/pdf_files.dart';
import 'package:flutter_test/flutter_test.dart';

void main() {
  late Directory root;

  setUp(() => root = Directory.systemTemp.createTempSync('aboutme-storage'));

  tearDown(() => root.deleteSync(recursive: true));

  test('a write replaces the file and leaves no part behind', () async {
    final file = File('${root.path}/a/b.json');
    await writeAtomically(file, [1, 2, 3]);
    await writeAtomically(file, [4]);
    expect(file.readAsBytesSync(), [4]);
    expect(file.parent.listSync(), hasLength(1));
  });

  test('keys cannot leave their directory', () async {
    final files = KeyedFiles(root);
    for (final key in ['../a', 'A', '', 'a/b']) {
      expect(() => files.write(key, 'x'), throwsArgumentError);
    }
  });

  test('a file set aside is kept until it is removed', () async {
    final files = KeyedFiles(root);
    await files.write('a', 'x');
    await files.setAside('a');
    expect(await files.readAll(), isEmpty);
    expect((await files.readAside()).single.contents, 'x');
    expect(await files.keys(), {'a'});
    await files.removeAside('a');
    expect(root.listSync(), isEmpty);
  });

  test('the cache drops the oldest document first', () async {
    var now = DateTime(2026);
    final cache = DocumentCache(root, maxBytes: 14, now: () => now);
    for (final key in ['a', 'b']) {
      now = now.add(const Duration(minutes: 1));
      await cache.write('1', key, 'xxxx');
    }
    now = now.add(const Duration(minutes: 1));
    expect(await cache.read('1', 'a'), 'xxxx');
    now = now.add(const Duration(minutes: 1));
    await cache.write('1', 'c', 'xxxx');
    expect(await cache.read('1', 'b'), isNull);
    expect(await cache.read('1', 'a'), 'xxxx');
    await cache.write('1', 'd', 'x' * 13);
    expect(await cache.read('1', 'd'), isNull);
  });

  test('the cache gives an entry only to its account', () async {
    final cache = DocumentCache(root);
    await cache.write('1', 'a', 'x');
    expect(await cache.read('12', 'a'), isNull);
    expect(root.listSync(), isEmpty);
    await cache.write('1', 'a', 'x');
    expect(await cache.read('1', 'a'), 'x');
  });

  test('a PDF keeps one version and a safe name', () async {
    final files = PdfFiles(root);
    await files.keep('id', '4', 'CV Châu.pdf', [1]);
    final file = await files.keep('id', '5', '../../CV: Châu.pdf', [2]);
    expect(file.path, endsWith('id/5/CV Châu.pdf'));
    expect(Directory('${root.path}/id').listSync(), hasLength(1));
    expect(safePdfName('\u0000/.pdf'), 'CV.pdf');
  });

  test('signing out removes everything of the account', () async {
    final storage = AppStorage(
      support: Directory('${root.path}/support'),
      temporary: Directory('${root.path}/temporary'),
    );
    expect(await storage.isFirstStart(), isTrue);
    await storage.markInstalled();
    await storage.writeSettings({'theme': 'dark'});
    await storage.journals.write('a', 'x');
    await storage.projectJournals.write('b', 'x');
    await storage.cache.write('1', 'c', 'x');
    await PdfFiles(storage.documents).keep('d', '1', 'a.pdf', [1]);
    await storage.removeAccountData();
    final left = [
      for (final entity in root.listSync(recursive: true))
        if (entity is File) entity.uri.pathSegments.last,
    ]..sort();
    expect(left, ['installed', 'settings.json']);
    expect(await storage.isFirstStart(), isFalse);
  });
}
