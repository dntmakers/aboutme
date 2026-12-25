import 'dart:io';
import 'dart:typed_data';
import 'dart:ui';

import 'package:image_picker/image_picker.dart';
import 'package:pdfx/pdfx.dart';
import 'package:share_plus/share_plus.dart';
import 'package:url_launcher/url_launcher.dart';

class PdfPagePicture {
  const PdfPagePicture({required this.bytes, required this.aspectRatio});

  final Uint8List bytes;
  final double aspectRatio;
}

abstract interface class DeviceServices {
  Future<bool> openInBrowser(Uri address);

  Future<void> shareLink(Uri address, {required String title, Rect? origin});

  Future<void> shareFile(File file, {Rect? origin});

  Future<Uint8List?> pickPhoto();

  Future<List<PdfPagePicture>> readPdf(File file, {required double width});
}

class PlatformDeviceServices implements DeviceServices {
  const PlatformDeviceServices();

  @override
  Future<bool> openInBrowser(Uri address) async {
    if (address.scheme != 'https') return false;
    try {
      return await launchUrl(address, mode: LaunchMode.externalApplication);
    } on Object {
      return false;
    }
  }

  @override
  Future<void> shareLink(
    Uri address, {
    required String title,
    Rect? origin,
  }) async {
    await SharePlus.instance.share(
      ShareParams(uri: address, title: title, sharePositionOrigin: origin),
    );
  }

  @override
  Future<void> shareFile(File file, {Rect? origin}) async {
    await SharePlus.instance.share(
      ShareParams(
        files: [XFile(file.path, mimeType: 'application/pdf')],
        sharePositionOrigin: origin,
      ),
    );
  }

  @override
  Future<Uint8List?> pickPhoto() async {
    final file = await ImagePicker().pickImage(
      source: ImageSource.gallery,
      requestFullMetadata: false,
      maxWidth: 2048,
      maxHeight: 2048,
      imageQuality: 88,
    );
    return file?.readAsBytes();
  }

  @override
  Future<List<PdfPagePicture>> readPdf(
    File file, {
    required double width,
  }) async {
    final document = await PdfDocument.openFile(file.path);
    try {
      return [
        for (var number = 1; number <= document.pagesCount; number += 1)
          await _readPage(document, number, width),
      ];
    } finally {
      await document.close();
    }
  }

  Future<PdfPagePicture> _readPage(
    PdfDocument document,
    int number,
    double width,
  ) async {
    final page = await document.getPage(number);
    try {
      final ratio = page.width / page.height;
      final picture = await page.render(
        width: width,
        height: width / ratio,
        format: PdfPageImageFormat.png,
        backgroundColor: '#FFFFFF',
      );
      if (picture == null) throw const FormatException('the page has no image');
      return PdfPagePicture(bytes: picture.bytes, aspectRatio: ratio);
    } finally {
      await page.close();
    }
  }
}
