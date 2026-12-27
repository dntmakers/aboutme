import 'dart:io';

import 'package:aboutme/api/generated/operations.dart';
import 'package:aboutme/api/operation.dart';
import 'package:aboutme/app/operations.dart';
import 'package:aboutme/editing/attempt.dart';
import 'package:flutter_test/flutter_test.dart';

import '../support/contract.dart';

const Set<String> notUsed = {'headResumePDF', 'listResumeViewCounts'};

void main() {
  final offered = {for (final item in generatedOperations) item.id};
  final named = RegExp(r'\bApiOperation\.(\w+)');
  final sent = {
    for (final operation in MutationOperation.values) operation.name,
    for (final file in Directory('lib').listSync(recursive: true))
      if (file is File && file.path.endsWith('.dart'))
        for (final match in named.allMatches(file.readAsStringSync()))
          if (match[1] != 'values') match[1]!,
  };

  test('every operation the app names comes from the generated client', () {
    for (final operation in ApiOperation.values) {
      expect(
        shippingOperations.offers(operation),
        isTrue,
        reason: '$operation',
      );
    }
    expect(sent.difference(offered), isEmpty);
    expect(sent, {for (final operation in ApiOperation.values) operation.name});
  });

  test('the app sends every generated operation but these', () {
    expect(offered.difference(sent), notUsed);
  });

  test('no operation is described by hand', () {
    final shapes = [
      for (final file in Directory('lib').listSync(recursive: true))
        if (file is File &&
            file.path.endsWith('.dart') &&
            file.readAsStringSync().contains('OperationShape('))
          file.path,
    ]..sort();
    expect(shapes, ['lib/api/operation.dart', 'lib/app/operations.dart']);
  });

  test('every JSON request has a shape to check it against', () {
    expect(requestShapes.keys.toSet(), {
      for (final operation in generatedOperations)
        if (operation.requestMediaType == 'application/json') operation.id,
    });
  });
}
