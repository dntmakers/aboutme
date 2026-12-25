import 'dart:convert';
import 'dart:io';

import 'atomic_file.dart';
import 'document_cache.dart';
import 'keyed_files.dart';

class AppStorage {
  AppStorage({required Directory support, required Directory temporary})
    : _root = Directory('${support.path}/aboutme'),
      documents = Directory('${temporary.path}/aboutme'),
      journals = KeyedFiles(Directory('${support.path}/aboutme/journals')),
      projectJournals = KeyedFiles(
        Directory('${support.path}/aboutme/project-journals'),
      ),
      cache = DocumentCache(Directory('${support.path}/aboutme/cache'));

  final Directory _root;
  final Directory documents;
  final KeyedFiles journals;
  final KeyedFiles projectJournals;
  final DocumentCache cache;

  File get _installed => File('${_root.path}/installed');

  File get _account => File('${_root.path}/account');

  File get _settings => File('${_root.path}/settings.json');

  Future<bool> isFirstStart() async => !_installed.existsSync();

  Future<void> markInstalled() =>
      writeAtomically(_installed, const <int>[0x31]);

  Future<String?> readAccount() async {
    try {
      final account = (await _account.readAsString()).trim();
      return account.isEmpty ? null : account;
    } on FileSystemException {
      return null;
    }
  }

  Future<void> writeAccount(String accountId) =>
      writeAtomically(_account, utf8.encode(accountId));

  Future<void> clearAccount() => removeIfPresent(_account);

  Future<Map<String, Object?>> readSettings() async {
    try {
      final value = jsonDecode(await _settings.readAsString());
      return value is Map<String, Object?> ? value : const {};
    } on Object {
      return const {};
    }
  }

  Future<void> writeSettings(Map<String, Object?> settings) =>
      writeAtomically(_settings, utf8.encode(jsonEncode(settings)));

  Future<void> clearDocuments() => removeIfPresent(documents);

  Future<void> removeAccountData() async {
    await journals.clear();
    await projectJournals.clear();
    await cache.clear();
    await clearDocuments();
  }
}
