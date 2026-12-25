import 'dart:convert';
import 'dart:io';

import 'package:aboutme/document/json.dart';
import 'package:flutter_test/flutter_test.dart';

Map<String, Object?> _source(String language) =>
    asJson(jsonDecode(File('lib/l10n/app_$language.arb').readAsStringSync()));

Map<String, String> _messages(String language) => {
  for (final MapEntry(:key, :value) in _source(language).entries)
    if (!key.startsWith('@')) key: value! as String,
};

final RegExp _shown = RegExp(
  r'(?:Text|title|label|tooltip|hintText|semanticsLabel)[(:]\s*(?:const )?'
  r"'([^'$]*\p{L}{2,}[^']*)'",
  unicode: true,
);

void main() {
  test('both languages hold the same messages and values', () {
    final vietnamese = _messages('vi');
    final english = _messages('en');
    final source = {..._source('en'), ..._source('vi')};
    expect(vietnamese.keys.toSet(), english.keys.toSet());
    for (final key in vietnamese.keys) {
      final both = '${vietnamese[key]}${english[key]}';
      expect(vietnamese[key]!.trim(), isNotEmpty, reason: key);
      expect(english[key]!.trim(), isNotEmpty, reason: key);
      final about = source['@$key'];
      final values = about == null ? null : asJson(about)['placeholders'];
      for (final name
          in values == null ? const <String>[] : asJson(values).keys) {
        expect(both, contains('{$name'), reason: key);
      }
    }
  });

  test('screens take their words from the messages', () {
    final found = [
      for (final file in Directory(
        'lib/ui',
      ).listSync(recursive: true).whereType<File>())
        if (file.path.endsWith('.dart'))
          for (final match in _shown.allMatches(file.readAsStringSync()))
            if (!match[1]!.startsWith('aboutme.vn'))
              '${file.path}: ${match[1]}',
    ];
    expect(found, isEmpty);
  });
}
