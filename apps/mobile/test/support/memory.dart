import 'dart:async';
import 'dart:io';
import 'dart:typed_data';
import 'dart:ui';

import 'package:aboutme/editing/journal.dart';
import 'package:aboutme/session/session_manager.dart';
import 'package:aboutme/session/system_browser.dart';
import 'package:aboutme/session/token_vault.dart';
import 'package:aboutme/session/tokens.dart';
import 'package:aboutme/ui/core/device_services.dart';

import 'fake_resumes.dart';
import 'fake_server.dart';

class MemoryVault implements TokenVault {
  SessionTokens? tokens;
  int writes = 0;
  Completer<void>? hold;
  int failures = 0;
  bool isStuck = false;

  @override
  Future<SessionTokens?> read() async => tokens;

  @override
  Future<void> write(SessionTokens next) async {
    await hold?.future;
    if (failures > 0) {
      failures -= 1;
      throw StateError('the keystore is busy');
    }
    tokens = next;
    writes += 1;
  }

  @override
  Future<void> clear() async {
    if (isStuck) throw StateError('the keystore keeps its entry');
    tokens = null;
  }
}

class MemoryMarker implements AccountMarker {
  String? account;
  Departure departure = Departure.none;

  @override
  Future<Departure> readDeparture() async => departure;

  @override
  Future<void> writeDeparture(Departure next) async => departure = next;

  @override
  Future<String?> read() async => account;

  @override
  Future<void> write(String accountId) async => account = accountId;

  @override
  Future<void> clear() async => account = null;
}

class MemoryJournal implements JournalStore {
  final Map<String, String> files = {};
  final List<String> written = [];
  bool isFull = false;

  @override
  Future<void> write(String resumeId, String contents) async {
    if (isFull) throw const FileSystemException('no space left on device');
    files[resumeId] = contents;
    written.add(contents);
  }

  @override
  Future<void> remove(String resumeId) async => files.remove(resumeId);
}

class FakeBrowser implements SystemBrowser {
  FakeBrowser(this._server);

  final FakeServer _server;
  final List<Uri> opened = [];
  Object? problem;
  Uri Function(Uri address, Uri answer)? rewrite;

  @override
  Future<Uri> authorize(Uri address, {required Uri callback}) async {
    opened.add(address);
    final failure = problem;
    if (failure != null) throw failure;
    final query = address.queryParameters;
    final answer = Uri.parse(query['redirect_uri']!).replace(
      queryParameters: {
        'code': _server.account.grantCode(address),
        'state': query['state'],
        'iss': address.origin,
      },
    );
    return rewrite?.call(address, answer) ?? answer;
  }
}

class FakeDevice implements DeviceServices {
  final List<Uri> opened = [];
  final List<Uri> sharedLinks = [];
  final List<File> sharedFiles = [];
  final List<File> savedFiles = [];
  bool savesFiles = true;
  Completer<void>? saving;
  Uint8List? photo;
  int pages = 2;

  @override
  Future<bool> openInBrowser(Uri address) async {
    opened.add(address);
    return true;
  }

  @override
  Future<bool> saveFile(File file) async {
    await saving?.future;
    if (savesFiles) savedFiles.add(file);
    return savesFiles;
  }

  @override
  Future<Uint8List?> pickPhoto() async => photo;

  @override
  Future<List<PdfPagePicture>> readPdf(
    File file, {
    required double width,
  }) async => [
    for (var page = 0; page < pages; page += 1)
      PdfPagePicture(
        bytes: Uint8List.fromList(tinyPng),
        aspectRatio: 210 / 297,
      ),
  ];

  @override
  Future<void> shareFile(File file, {Rect? origin}) async =>
      sharedFiles.add(file);

  @override
  Future<void> shareLink(
    Uri address, {
    required String title,
    Rect? origin,
  }) async => sharedLinks.add(address);
}
