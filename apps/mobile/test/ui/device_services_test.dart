import 'dart:io';

import 'package:aboutme/storage/app_storage.dart';
import 'package:aboutme/storage/transient_copies.dart';
import 'package:aboutme/ui/core/device_services.dart';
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
