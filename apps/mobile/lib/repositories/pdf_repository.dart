import 'dart:async';
import 'dart:io';

import '../api/operation.dart';
import '../api/request.dart';
import '../api/transport.dart';
import '../storage/pdf_files.dart';
import 'account_lease.dart';
import 'api_caller.dart';
import 'outcome.dart';

class ResumePdf {
  const ResumePdf({required this.file, required this.revision});

  final File file;
  final String revision;
}

class PdfRepository {
  PdfRepository(ApiTransport transport, this._files, this._scope)
    : _caller = ApiCaller(transport, _scope);

  final AccountScope _scope;
  final ApiCaller _caller;
  final PdfFiles _files;
  final Map<String, ResumePdf> _kept = {};
  final Map<String, Future<Outcome<ResumePdf>>> _loading = {};

  ResumePdf? kept(String resumeId) {
    final pdf = _kept[resumeId];
    if (pdf == null || pdf.file.existsSync()) return pdf;
    _kept.remove(resumeId);
    return null;
  }

  Future<Outcome<ResumePdf>> load(String resumeId, String revision) {
    final known = kept(resumeId);
    if (known != null && known.revision == revision) {
      return Future.value(Done(known));
    }
    final running = _loading[resumeId];
    if (running != null) return running;
    late final Future<Outcome<ResumePdf>> loading;
    loading = _load(resumeId, revision).whenComplete(() {
      if (identical(_loading[resumeId], loading)) {
        unawaited(_loading.remove(resumeId));
      }
    });
    return _loading[resumeId] = loading;
  }

  Future<void> forget(String resumeId) async {
    _kept.remove(resumeId);
    unawaited(_loading.remove(resumeId));
    await _files.remove(resumeId);
  }

  void clear() {
    _kept.clear();
    _loading.clear();
  }

  Future<Outcome<ResumePdf>> _load(String resumeId, String revision) async {
    final lease = _scope.current;
    final outcome = (await _caller.call(
      ApiRequest(
        ApiOperation.downloadResumePDF,
        path: {'id': resumeId},
        timeout: documentTimeout,
      ),
      (response) => response,
    )).within(lease);
    switch (outcome) {
      case Failed(:final failure):
        return Failed(failure);
      case Done(:final value):
        try {
          final file = await _files.keep(
            resumeId,
            revision,
            pdfNameOf(value.headers['content-disposition']),
            value.bytes,
          );
          if (!lease.holds || !_loading.containsKey(resumeId)) {
            await _files.remove(resumeId);
            return Failed(
              Failure(
                lease.holds ? FailureKind.notFound : FailureKind.sessionLost,
              ),
            );
          }
          final pdf = ResumePdf(file: file, revision: revision);
          _kept[resumeId] = pdf;
          return Done(pdf);
        } on FileSystemException {
          return const Failed(Failure(FailureKind.unexpected));
        }
    }
  }
}

String pdfNameOf(String? disposition) {
  if (disposition == null) return 'CV.pdf';
  final encoded = RegExp(
    "filename\\*=UTF-8''([^;]+)",
    caseSensitive: false,
  ).firstMatch(disposition)?[1];
  if (encoded != null) {
    try {
      return Uri.decodeComponent(encoded);
    } on ArgumentError {
      return 'CV.pdf';
    }
  }
  return RegExp(
        'filename="([^"]*)"',
        caseSensitive: false,
      ).firstMatch(disposition)?[1] ??
      'CV.pdf';
}
