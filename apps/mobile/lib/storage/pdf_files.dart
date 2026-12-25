import 'dart:io';

import 'atomic_file.dart';

class PdfFiles {
  const PdfFiles(this._directory);

  final Directory _directory;

  Future<File> keep(
    String resumeId,
    String revision,
    String fileName,
    List<int> bytes,
  ) async {
    final folder = Directory('${_directory.path}/$resumeId');
    final file = File('${folder.path}/$revision/${safePdfName(fileName)}');
    await writeAtomically(file, bytes);
    await for (final entity in folder.list()) {
      if (entity.uri.pathSegments.where((part) => part.isNotEmpty).last !=
          revision) {
        await removeIfPresent(entity);
      }
    }
    return file;
  }

  Future<void> remove(String resumeId) =>
      removeIfPresent(Directory('${_directory.path}/$resumeId'));
}

String safePdfName(String name) {
  final cleaned = name
      .replaceAll(RegExp(r'[\u0000-\u001f\u007f/\\:*?"<>|]'), '')
      .trim();
  final stem =
      (cleaned.toLowerCase().endsWith('.pdf')
              ? cleaned.substring(0, cleaned.length - 4)
              : cleaned)
          .replaceAll(RegExp(r'^\.+'), '')
          .trim();
  if (stem.isEmpty) return 'CV.pdf';
  return '${stem.length > 80 ? stem.substring(0, 80) : stem}.pdf';
}
