import 'dart:convert';
import 'dart:io';

import 'package:aboutme/document/public_page.dart';
import 'package:flutter_test/flutter_test.dart';

const _cases =
    '../server/internal/publicpage/testdata/default-title-cases.json';

void main() {
  final cases = jsonDecode(File(_cases).readAsStringSync()) as List<Object?>;

  test('the shared cases are read', () => expect(cases, isNotEmpty));

  for (final value in cases) {
    final row = value! as Map<String, Object?>;
    test('default page title: ${row['name']}', () {
      expect(
        defaultPublicTitle(
          row['fullName'] as String? ?? '',
          row['lng'] as String? ?? '',
        ),
        row['title'],
      );
    });
  }
}
