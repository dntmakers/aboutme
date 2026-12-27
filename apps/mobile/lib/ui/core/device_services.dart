import 'dart:io';
import 'dart:ui' as ui;

import 'package:flutter/services.dart';
import 'package:image_picker/image_picker.dart';
import 'package:pdfx/pdfx.dart';
import 'package:share_plus/share_plus.dart';
import 'package:url_launcher/url_launcher.dart';

import '../../repositories/photo_repository.dart';

const double _shrinkBy = 0.8;
const int _smallestSide = 200;

Future<Uint8List> fitPhoto(Uint8List bytes, int limit) async {
  if (bytes.length <= limit) return bytes;
  try {
    final buffer = await ui.ImmutableBuffer.fromUint8List(bytes);
    final source = await ui.ImageDescriptor.encoded(buffer);
    try {
      var width = source.width;
      while (width > _smallestSide) {
        final codec = await source.instantiateCodec(targetWidth: width);
        final image = (await codec.getNextFrame()).image;
        final data = await image.toByteData(format: ui.ImageByteFormat.png);
        image.dispose();
        codec.dispose();
        if (data != null && data.lengthInBytes <= limit) {
          return data.buffer.asUint8List();
        }
        width = (width * _shrinkBy).floor();
      }
      return bytes;
    } finally {
      source.dispose();
      buffer.dispose();
    }
  } on Object {
    return bytes;
  }
}

class PdfPagePicture {
  const PdfPagePicture({required this.bytes, required this.aspectRatio});

  final Uint8List bytes;
  final double aspectRatio;
}

abstract interface class DeviceServices {
  Future<bool> openInBrowser(Uri address);

  Future<void> shareLink(Uri address, {required String title, Rect? origin});

  Future<void> shareFile(File file, {Rect? origin});

  Future<bool> saveFile(File file);

  Future<Uint8List?> pickPhoto();

  Future<List<PdfPagePicture>> readPdf(File file, {required double width});
}

class PlatformDeviceServices implements DeviceServices {
  const PlatformDeviceServices({
    this._pickImage = _fromGallery,
    this._forgetPicked = _keepAll,
  });

  static const MethodChannel _channel = MethodChannel(
    'vn.aboutme.app/platform',
  );

  final Future<XFile?> Function() _pickImage;
  final Future<void> Function() _forgetPicked;

  static Future<void> _keepAll() async {}

  static Future<XFile?> _fromGallery() => ImagePicker().pickImage(
    source: ImageSource.gallery,
    requestFullMetadata: false,
    maxWidth: 1600,
    maxHeight: 1600,
    imageQuality: 85,
  );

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
  Future<bool> saveFile(File file) async =>
      await _channel.invokeMethod<bool>('saveFile', {'path': file.path}) ??
      false;

  @override
  Future<Uint8List?> pickPhoto() async {
    XFile? file;
    try {
      file = await _pickImage();
      final bytes = await file?.readAsBytes();
      return bytes == null ? null : await fitPhoto(bytes, maxPhotoBytes);
    } finally {
      if (file != null && File(file.path).existsSync()) {
        await File(file.path).delete();
      }
      await _forgetPicked();
    }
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
