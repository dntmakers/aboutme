import 'dart:io';
import 'dart:typed_data';

import 'package:flutter_test/flutter_test.dart';

const String _bases = 'aăâbcdđeêghiklmnoôơpqrstuưvxy';
const String _vowels = 'aăâeêioôơuưy';

const Map<String, String> _composed = {
  'a': 'àáãảạ',
  'ă': 'ằắẵẳặ',
  'â': 'ầấẫẩậ',
  'e': 'èéẽẻẹ',
  'ê': 'ềếễểệ',
  'i': 'ìíĩỉị',
  'o': 'òóõỏọ',
  'ô': 'ồốỗổộ',
  'ơ': 'ờớỡởợ',
  'u': 'ùúũủụ',
  'ư': 'ừứữửự',
  'y': 'ỳýỹỷỵ',
};

Set<int> _covered(File font) {
  final data = ByteData.sublistView(font.readAsBytesSync());
  var cmap = 0;
  for (var table = 0; table < data.getUint16(4); table += 1) {
    final at = 12 + table * 16;
    if (data.getUint32(at) == 0x636d6170) cmap = data.getUint32(at + 8);
  }
  final covered = <int>{};
  for (var index = 0; index < data.getUint16(cmap + 2); index += 1) {
    final at = cmap + data.getUint32(cmap + 8 + index * 8);
    if (data.getUint16(at) == 12) {
      for (var group = 0; group < data.getUint32(at + 12); group += 1) {
        final start = at + 16 + group * 12;
        for (
          var code = data.getUint32(start);
          code <= data.getUint32(start + 4);
          code += 1
        ) {
          covered.add(code);
        }
      }
    } else if (data.getUint16(at) == 4) {
      final segments = data.getUint16(at + 6);
      for (var segment = 0; segment < segments; segment += 2) {
        final end = data.getUint16(at + 14 + segment);
        final start = data.getUint16(at + 16 + segments + segment);
        for (var code = start; code <= end && code != 0xffff; code += 1) {
          covered.add(code);
        }
      }
    }
  }
  return covered;
}

void main() {
  test('both fonts hold every Vietnamese letter', () {
    expect(_composed.keys.join(), _vowels);
    expect(_composed.values.every((tones) => tones.length == 5), isTrue);
    final letters = {
      ..._bases.runes,
      ..._bases.toUpperCase().runes,
      for (final tones in _composed.values) ...[
        ...tones.runes,
        ...tones.toUpperCase().runes,
      ],
    };
    for (final name in const ['PlusJakartaSans', 'BeVietnamPro']) {
      final covered = _covered(File('assets/fonts/$name-Variable.ttf'));
      expect(
        [
          for (final letter in letters)
            if (!covered.contains(letter)) String.fromCharCode(letter),
        ],
        isEmpty,
        reason: name,
      );
    }
  });
}
