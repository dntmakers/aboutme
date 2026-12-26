import 'dart:convert';
import 'dart:io';

import 'atomic_file.dart';
import 'document_cache.dart';
import 'keyed_files.dart';
import 'transient_copies.dart';

class AppStorage {
  AppStorage({
    required Directory support,
    required Directory temporary,
    List<Directory> copies = const [],
  }) : _copies = [temporary, ...copies],
       _root = Directory('${support.path}/aboutme'),
       documents = Directory('${temporary.path}/aboutme'),
       journals = KeyedFiles(Directory('${support.path}/aboutme/journals')),
       projectJournals = KeyedFiles(
         Directory('${support.path}/aboutme/project-journals'),
       ),
       trackDrafts = KeyedFiles(
         Directory('${support.path}/aboutme/track-drafts'),
       ),
       cache = DocumentCache(Directory('${support.path}/aboutme/cache'));

  final Directory _root;
  final List<Directory> _copies;
  final Directory documents;
  final KeyedFiles journals;
  final KeyedFiles projectJournals;
  final KeyedFiles trackDrafts;
  final DocumentCache cache;

  File get _installed => File('${_root.path}/installed');

  File get _account => File('${_root.path}/account');

  File get _signedOut => File('${_root.path}/signed-out');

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

  Future<void> clearAccount() async {
    await removeIfPresent(_account);
    await removeIfPresent(unfinished(_account));
  }

  Future<String?> readDeparture() async {
    if (!_signedOut.existsSync()) return null;
    try {
      return await _signedOut.readAsString();
    } on FileSystemException {
      return '';
    }
  }

  Future<void> writeDeparture(String departure) =>
      writeAtomically(_signedOut, utf8.encode(departure));

  Future<void> clearDeparture() => removeIfPresent(_signedOut);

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

  Future<void> clearDocuments() async {
    await removeIfPresent(documents);
    await removeTransientCopies(_copies);
  }

  Future<void> removeAccountData() async {
    FileSystemException? problem;
    for (final remove in [
      journals.clear,
      projectJournals.clear,
      trackDrafts.clear,
      cache.clear,
      clearDocuments,
    ]) {
      try {
        await remove();
      } on FileSystemException catch (error) {
        problem = error;
      }
    }
    if (problem != null) throw problem;
  }
}
