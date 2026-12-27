import 'dart:io';
import 'dart:math';
import 'dart:ui';

import 'package:aboutme/storage/app_storage.dart';
import 'package:aboutme/storage/transient_copies.dart';
import 'package:aboutme/ui/core/device_services.dart';
import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:image_picker/image_picker.dart';

const _picked = '1b4e28ba-2fa1-41d2-883f-0016d3cca427';

void main() {
  late Directory root;

  setUp(() => root = Directory.systemTemp.createTempSync('aboutme-copies'));
  tearDown(() => root.deleteSync(recursive: true));

  File file(String path) => File('${root.path}/$path')
    ..createSync(recursive: true)
    ..writeAsBytesSync([1, 2]);

  test('the PDF goes to the system file picker', () async {
    TestWidgetsFlutterBinding.ensureInitialized();
    const channel = MethodChannel('vn.aboutme.app/platform');
    final messenger =
        TestDefaultBinaryMessengerBinding.instance.defaultBinaryMessenger;
    final calls = <MethodCall>[];
    messenger.setMockMethodCallHandler(channel, (call) async {
      calls.add(call);
      return true;
    });
    addTearDown(() => messenger.setMockMethodCallHandler(channel, null));
    final pdf = file('CV.pdf');
    expect(await const PlatformDeviceServices().saveFile(pdf), isTrue);
    expect(calls.single.method, 'saveFile');
    expect(calls.single.arguments, {'path': pdf.path});
  });

  test('a photo over the limit is made smaller until it fits', () async {
    TestWidgetsFlutterBinding.ensureInitialized();
    final random = Random(7);
    final pixels = Uint8List.fromList([
      for (var at = 0; at < 600 * 400 * 4; at += 1)
        at % 4 == 3 ? 255 : random.nextInt(256),
    ]);
    final buffer = await ImmutableBuffer.fromUint8List(pixels);
    final codec = await ImageDescriptor.raw(
      buffer,
      width: 600,
      height: 400,
      pixelFormat: PixelFormat.rgba8888,
    ).instantiateCodec();
    final image = (await codec.getNextFrame()).image;
    final data = await image.toByteData(format: ImageByteFormat.png);
    final large = data!.buffer.asUint8List();
    const limit = 300 * 1024;
    expect(large.length, greaterThan(limit));
    final fitted = await fitPhoto(large, limit);
    expect(fitted.length, lessThanOrEqualTo(limit));
    final small = await ImageDescriptor.encoded(
      await ImmutableBuffer.fromUint8List(fitted),
    );
    expect(small.width / small.height, closeTo(1.5, 0.02));
    expect(await fitPhoto(fitted, limit), same(fitted));
  });

  test('a picked photo leaves no copy behind', () async {
    file('$_picked/me.jpg');
    file('image_picker_ABC.jpg');
    file('share_plus/CV.pdf');
    file('other.txt');
    final device = PlatformDeviceServices(
      pickImage: () async => XFile(file('scaled_me.jpg').path),
      forgetPicked: () => removePickedCopies([root]),
    );
    expect(await device.pickPhoto(), [1, 2]);
    final left = [
      for (final entity in root.listSync(recursive: true))
        if (entity is File) entity.path.substring(root.path.length + 1),
    ]..sort();
    expect(left, ['other.txt', 'share_plus/CV.pdf']);
  });

  test('a photo that cannot be read leaves no copy either', () async {
    final device = PlatformDeviceServices(
      pickImage: () async {
        file('$_picked/me.jpg');
        return XFile('${root.path}/scaled_missing.jpg');
      },
      forgetPicked: () => removePickedCopies([root]),
    );
    await expectLater(device.pickPhoto(), throwsA(isA<FileSystemException>()));
    expect(root.listSync(), isEmpty);
  });

  test('leaving the account removes shared and picked copies', () async {
    file('caches/share_plus/CV.pdf');
    file('caches/$_picked/me.jpg');
    file('caches/scaled_me.jpg');
    file('caches/other.txt');
    file('tmp/image_picker_ABC.jpg');
    final storage = AppStorage(
      support: Directory('${root.path}/support'),
      temporary: Directory('${root.path}/caches'),
      copies: [Directory('${root.path}/tmp')],
    );
    await storage.removeAccountData();
    final left = [
      for (final entity in root.listSync(recursive: true))
        if (entity is File) entity.path.substring(root.path.length + 1),
    ];
    expect(left, ['caches/other.txt']);
  });
}
