// ignore_for_file: avoid_relative_lib_imports

import 'dart:convert';
import 'dart:io';

import 'package:flutter_test/flutter_test.dart';

import '../../lib/api/generated/contract_examples.dart';
import '../../lib/api/generated/resume_document.dart';

Object? _wire(Object? value) => jsonDecode(jsonEncode(value));

void main() {
  group('contract examples', () {
    for (final example in contractExamples) {
      test('${example.name} decodes and encodes to equal JSON', () {
        final json = _wire(example.json);
        expect(_wire(example.roundTrip(json)), json);
      });
    }
  });

  group('schema fixtures', () {
    final fixtures = Directory('../../packages/schema/fixtures')
        .listSync()
        .whereType<File>()
        .where((file) => file.path.endsWith('.json'))
        .where((file) => !file.uri.pathSegments.last.startsWith('invalid-'))
        .toList();

    test('are present', () => expect(fixtures, isNotEmpty));

    for (final file in fixtures) {
      final name = file.uri.pathSegments.last;
      test('$name decodes and encodes to equal JSON', () {
        final json = jsonDecode(file.readAsStringSync());
        expect(_wire(ResumeDocument.fromJson(json).toJson()), json);
      });
    }
  });

  test('a document keeps fields and enum values it does not know', () {
    final json = jsonDecode(
      File('../../packages/schema/fixtures/full.json').readAsStringSync(),
    ) as Map<String, dynamic>;
    json['later'] = {'kept': true};
    final customization = json['customization'] as Map<String, dynamic>;
    customization['pageFormat'] = 'a5';
    customization['later'] = 1;

    final document = ResumeDocument.fromJson(json);

    expect(document.customization.pageFormat, CustomizationPageFormat.unknown);
    expect(_wire(document.toJson()), json);
  });
}
