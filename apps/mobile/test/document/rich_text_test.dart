import 'package:aboutme/document/json.dart';
import 'package:aboutme/document/rich_text.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:html/dom.dart' as dom;
import 'package:html/parser.dart' as html;

import '../support/samples.dart';

const _schema = '../../packages/schema';

Iterable<String> _richTexts(Object? value) sync* {
  if (value is Map) {
    for (final child in value.values) {
      yield* _richTexts(child);
    }
  } else if (value is List) {
    for (final child in value) {
      yield* _richTexts(child);
    }
  } else if (value is String && value.startsWith('<')) {
    yield value;
  }
}

RichTextDocument _throughEditor(RichTextDocument document) =>
    RichTextDocument.fromDelta(
      document.toDelta(),
      newTabLinks: document.newTabLinks,
    );

void main() {
  final allowed = readJsonFile(
    '$_schema/validation/sanitizer-allowlist.v1.json',
  );
  final corpus = readJsonFile('$_schema/validation/hostile-corpus.json');

  test('the tags and link schemes are those of the schema', () {
    expect(richTextTags, asList(allowed['tags']).toSet());
    expect(richTextSchemes, asList(allowed['urlSchemes']).toSet());
  });

  group('hostile text', () {
    for (final item in asList(corpus['payloads'])) {
      final fields = asJson(item);
      test('${fields['id']} leaves only allowed markup', () {
        final source = fields['payload']! as String;
        for (final output in [
          RichTextDocument.parse(source).toHtml(),
          _throughEditor(RichTextDocument.parse(source)).toHtml(),
        ]) {
          final elements = html.parseFragment(output).querySelectorAll('*');
          for (final dom.Element element in elements) {
            expect(richTextTags, contains(element.localName));
            if (element.localName == 'a') {
              expect(
                element.attributes.keys.toSet().difference({
                  'href',
                  'rel',
                  'target',
                }),
                isEmpty,
              );
              expect(isRichTextLink(element.attributes['href']!), isTrue);
              expect(element.attributes['rel'], linkRel);
            } else {
              expect(element.attributes, isEmpty);
            }
          }
        }
      });
    }
  });

  group('saved text', () {
    for (final name in ['full', 'vn-full', 'draft-partial']) {
      test('$name survives the editor unchanged', () {
        final texts = _richTexts(readJsonFile('$fixtures/$name.json')).toList();
        for (final source in texts) {
          final document = RichTextDocument.parse(source);
          expect(document.isExact, isTrue, reason: source);
          expect(_throughEditor(document).toHtml(), document.toHtml());
        }
      });
    }

    test('nested lists, line breaks and links survive', () {
      const source =
          '<p>Một<br>hai <strong><em>ba</em></strong></p>'
          '<ul><li>Bốn<ul><li>năm</li></ul></li><li>sáu</li></ul>'
          '<ol><li><a href="https://example.com" '
          'rel="noopener noreferrer" target="_blank">bảy</a></li></ol>';
      final document = RichTextDocument.parse(source);
      expect(document.blocks, hasLength(5));
      expect(document.blocks[2].indent, 1);
      expect(_throughEditor(document).toHtml(), document.toHtml());
      expect(document.newTabLinks, {'https://example.com'});
    });

    test('text with other markup says it is not exact', () {
      expect(RichTextDocument.parse('<h1>Tên</h1>').isExact, isFalse);
      expect(RichTextDocument.parse('<h1>Tên</h1>').plainText, 'Tên');
    });

    test('an empty editor writes nothing', () {
      expect(
        RichTextDocument.fromDelta([
          {'insert': '\n'},
        ]).toHtml(),
        '',
      );
    });
  });
}
