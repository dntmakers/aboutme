import 'dart:convert';

import 'package:html/dom.dart' as dom;
import 'package:html/parser.dart' as html;

import 'json.dart';

const String lineBreak = '\u2028';

const Set<String> richTextTags = {
  'p',
  'br',
  'strong',
  'em',
  'u',
  'ol',
  'ul',
  'li',
  'a',
};
const Set<String> richTextSchemes = {'https', 'mailto', 'tel'};
const String linkRel = 'noopener noreferrer';

const Set<String> _dropWithContent = {
  'script',
  'style',
  'iframe',
  'object',
  'embed',
  'svg',
  'math',
  'template',
  'noscript',
  'title',
  'textarea',
  'select',
  'form',
};

final RegExp _scheme = RegExp('^([a-z][a-z0-9+.-]*):');
final RegExp _control = RegExp(r'[\u0000-\u0020\u007f]');
final RegExp _whitespace = RegExp(r'[\t\n\f\r ]+');

bool isRichTextLink(String href) {
  final scheme = _scheme.firstMatch(href)?.group(1);
  return scheme != null &&
      richTextSchemes.contains(scheme) &&
      !_control.hasMatch(href);
}

class RichMarks {
  const RichMarks({
    this.bold = false,
    this.italic = false,
    this.underline = false,
    this.link,
    this.newTab = false,
  });

  final bool bold;
  final bool italic;
  final bool underline;
  final String? link;
  final bool newTab;

  RichMarks copyWith({
    bool? bold,
    bool? italic,
    bool? underline,
    String? link,
    bool? newTab,
  }) => RichMarks(
    bold: bold ?? this.bold,
    italic: italic ?? this.italic,
    underline: underline ?? this.underline,
    link: link ?? this.link,
    newTab: newTab ?? this.newTab,
  );

  @override
  bool operator ==(Object other) =>
      other is RichMarks &&
      other.bold == bold &&
      other.italic == italic &&
      other.underline == underline &&
      other.link == link &&
      other.newTab == newTab;

  @override
  int get hashCode => Object.hash(bold, italic, underline, link, newTab);
}

class RichSpan {
  const RichSpan(this.text, [this.marks = const RichMarks()]);

  final String text;
  final RichMarks marks;
}

enum RichBlockKind { paragraph, bullet, ordered }

class RichBlock {
  const RichBlock(this.kind, this.spans, {this.indent = 0});

  final RichBlockKind kind;
  final List<RichSpan> spans;
  final int indent;

  bool get isEmpty => spans.every((span) => span.text.isEmpty);

  String get text => [for (final span in spans) span.text].join();
}

class RichTextDocument {
  const RichTextDocument(this.blocks, {this.isExact = true});

  factory RichTextDocument.parse(String source) {
    final reader = _HtmlReader();
    final nodes = reader.read(source);
    final document = RichTextDocument(_flatten(nodes));
    return RichTextDocument(
      document.blocks,
      isExact: reader.isClean && document.toHtml() == _canonical(nodes),
    );
  }

  factory RichTextDocument.fromDelta(
    List<Object?> operations, {
    Set<String> newTabLinks = const {},
  }) {
    final blocks = <RichBlock>[];
    var spans = <RichSpan>[];
    for (final operation in operations) {
      final fields = asJson(operation, 'operation');
      final insert = fields['insert'];
      if (insert is! String) continue;
      final attributes = fields['attributes'] == null
          ? const <String, Object?>{}
          : asJson(fields['attributes']);
      final lines = insert.split('\n');
      for (final (index, line) in lines.indexed) {
        if (line.isNotEmpty) {
          spans.add(RichSpan(line, _marksOf(attributes, newTabLinks)));
        }
        if (index == lines.length - 1) continue;
        blocks.add(_blockOf(attributes, spans));
        spans = [];
      }
    }
    if (spans.isNotEmpty) {
      blocks.add(RichBlock(RichBlockKind.paragraph, _joined(spans)));
    }
    return RichTextDocument(_withoutTail(blocks));
  }

  final List<RichBlock> blocks;
  final bool isExact;

  bool get isEmpty => blocks.every((block) => block.isEmpty);

  Set<String> get newTabLinks => {
    for (final block in blocks)
      for (final span in block.spans)
        if (span.marks.newTab) ?span.marks.link,
  };

  String get plainText =>
      [for (final block in blocks) block.text.replaceAll(lineBreak, '\n')]
          .join('\n');

  String toHtml() => _canonical(_nested(blocks));

  List<Json> toDelta() {
    final operations = <Json>[];
    for (final block in blocks) {
      for (final span in block.spans) {
        final attributes = {
          if (span.marks.bold) 'bold': true,
          if (span.marks.italic) 'italic': true,
          if (span.marks.underline) 'underline': true,
          'link': ?span.marks.link,
        };
        operations.add({
          'insert': span.text,
          if (attributes.isNotEmpty) 'attributes': attributes,
        });
      }
      final attributes = {
        if (block.kind != RichBlockKind.paragraph) 'list': block.kind.name,
        if (block.indent > 0) 'indent': block.indent,
      };
      operations.add({
        'insert': '\n',
        if (attributes.isNotEmpty) 'attributes': attributes,
      });
    }
    if (operations.isEmpty) operations.add({'insert': '\n'});
    return operations;
  }
}

String? richTextValue(RichTextDocument document) =>
    document.isEmpty ? null : document.toHtml();

int richTextBytes(String source) => utf8.encode(source).length;

RichMarks _marksOf(Json attributes, Set<String> newTabLinks) {
  final href = attributes['link'];
  final link = href is String && isRichTextLink(href) ? href : null;
  return RichMarks(
    bold: attributes['bold'] == true,
    italic: attributes['italic'] == true,
    underline: attributes['underline'] == true,
    link: link,
    newTab: newTabLinks.contains(link),
  );
}

RichBlock _blockOf(Json attributes, List<RichSpan> spans) {
  final kind = switch (attributes['list']) {
    'bullet' => RichBlockKind.bullet,
    'ordered' => RichBlockKind.ordered,
    _ => RichBlockKind.paragraph,
  };
  final indent = attributes['indent'];
  return RichBlock(
    kind,
    _joined(spans),
    indent: kind != RichBlockKind.paragraph && indent is int ? indent : 0,
  );
}

List<RichSpan> _joined(List<RichSpan> spans) {
  final joined = <RichSpan>[];
  for (final span in spans) {
    if (span.text.isEmpty) continue;
    if (joined.isNotEmpty && joined.last.marks == span.marks) {
      joined.last = RichSpan(joined.last.text + span.text, span.marks);
    } else {
      joined.add(span);
    }
  }
  return joined;
}

List<RichBlock> _withoutTail(List<RichBlock> blocks) {
  var end = blocks.length;
  while (end > 0 &&
      blocks[end - 1].kind == RichBlockKind.paragraph &&
      blocks[end - 1].isEmpty) {
    end -= 1;
  }
  return blocks.sublist(0, end);
}

sealed class _Node {
  const _Node();
}

class _Paragraph extends _Node {
  const _Paragraph(this.spans);

  final List<RichSpan> spans;
}

class _ListNode extends _Node {
  const _ListNode(this.ordered, this.items);

  final bool ordered;
  final List<List<_Node>> items;
}

class _HtmlReader {
  bool isClean = true;

  List<_Node> read(String source) {
    final nodes = _blocks(html.parseFragment(source).nodes);
    while (nodes.isNotEmpty) {
      final last = nodes.last;
      if (last is! _Paragraph || last.spans.isNotEmpty) break;
      nodes.removeLast();
    }
    return nodes;
  }

  List<_Node> _blocks(List<dom.Node> source) {
    final nodes = <_Node>[];
    var loose = <RichSpan>[];
    void closeLoose() {
      final spans = _trimmed(loose);
      if (spans.isNotEmpty) nodes.add(_Paragraph(spans));
      loose = [];
    }

    for (final node in source) {
      if (node is dom.Element && node.localName == 'p') {
        closeLoose();
        nodes.add(_Paragraph(_trimmed(_inline(node.nodes, const RichMarks()))));
      } else if (node is dom.Element &&
          (node.localName == 'ul' || node.localName == 'ol')) {
        closeLoose();
        final items = <List<_Node>>[];
        for (final child in node.nodes) {
          if (child is dom.Element && child.localName == 'li') {
            final content = _blocks(child.nodes);
            items.add([
              if (content.firstOrNull is! _Paragraph) const _Paragraph([]),
              ...content,
            ]);
          } else if (child is dom.Element ||
              (child.text ?? '').trim().isNotEmpty) {
            isClean = false;
          }
        }
        if (items.isNotEmpty) {
          nodes.add(_ListNode(node.localName == 'ol', items));
        }
      } else {
        loose.addAll(_inline([node], const RichMarks()));
      }
    }
    closeLoose();
    return nodes;
  }

  List<RichSpan> _inline(List<dom.Node> source, RichMarks marks) {
    final spans = <RichSpan>[];
    for (final node in source) {
      if (node is dom.Text) {
        if (node.data.contains(lineBreak)) isClean = false;
        final text = node.data.contains(RegExp(r'[\t\n\f\r]'))
            ? node.data.replaceAll(_whitespace, ' ')
            : node.data;
        spans.add(RichSpan(text, marks));
      } else if (node is dom.Element) {
        spans.addAll(_element(node, marks));
      } else {
        isClean = false;
      }
    }
    return spans;
  }

  List<RichSpan> _element(dom.Element element, RichMarks marks) {
    final name = element.localName;
    switch (name) {
      case 'br':
        return [RichSpan(lineBreak, marks)];
      case 'strong':
        return _inline(element.nodes, marks.copyWith(bold: true));
      case 'em':
        return _inline(element.nodes, marks.copyWith(italic: true));
      case 'u':
        return _inline(element.nodes, marks.copyWith(underline: true));
      case 'a':
        final href = element.attributes['href'];
        if (href == null || !isRichTextLink(href)) {
          isClean = false;
          return _inline(element.nodes, marks);
        }
        return _inline(
          element.nodes,
          marks.copyWith(
            link: href,
            newTab: element.attributes['target'] == '_blank',
          ),
        );
      default:
        isClean = false;
        return _dropWithContent.contains(name)
            ? const []
            : _inline(element.nodes, marks);
    }
  }
}

List<RichSpan> _trimmed(List<RichSpan> source) {
  final spans = _joined(source);
  if (spans.isEmpty) return spans;
  spans.first = RichSpan(
    spans.first.text.replaceFirst(RegExp('^ +'), ''),
    spans.first.marks,
  );
  spans.last = RichSpan(
    spans.last.text.replaceFirst(RegExp(r' +$'), ''),
    spans.last.marks,
  );
  return _joined(spans);
}

List<RichBlock> _flatten(List<_Node> nodes, [int indent = 0]) {
  final blocks = <RichBlock>[];
  for (final node in nodes) {
    switch (node) {
      case _Paragraph(:final spans):
        blocks.add(RichBlock(RichBlockKind.paragraph, spans));
      case _ListNode(:final ordered, :final items):
        final kind = ordered ? RichBlockKind.ordered : RichBlockKind.bullet;
        for (final item in items) {
          final first = item.first as _Paragraph;
          blocks
            ..add(RichBlock(kind, first.spans, indent: indent))
            ..addAll(_flatten(item.sublist(1), indent + 1));
        }
    }
  }
  return blocks;
}

List<_Node> _nested(List<RichBlock> blocks) {
  final nodes = <_Node>[];
  var index = 0;
  while (index < blocks.length) {
    final block = blocks[index];
    if (block.kind == RichBlockKind.paragraph) {
      nodes.add(_Paragraph(block.spans));
      index += 1;
      continue;
    }
    var end = index;
    while (end < blocks.length && blocks[end].kind != RichBlockKind.paragraph) {
      end += 1;
    }
    nodes.addAll(_lists(blocks.sublist(index, end)));
    index = end;
  }
  return nodes;
}

List<_Node> _lists(List<RichBlock> run) {
  final nodes = <_Node>[];
  var index = 0;
  while (index < run.length) {
    final kind = run[index].kind;
    final level = run[index].indent;
    final items = <List<_Node>>[];
    while (index < run.length && run[index].kind == kind) {
      final spans = run[index].spans;
      var end = index + 1;
      while (end < run.length && run[end].indent > level) {
        end += 1;
      }
      items.add([_Paragraph(spans), ..._lists(run.sublist(index + 1, end))]);
      index = end;
    }
    nodes.add(_ListNode(kind == RichBlockKind.ordered, items));
  }
  return nodes;
}

String _escape(String value) => value
    .replaceAll('&', '&amp;')
    .replaceAll('<', '&lt;')
    .replaceAll('>', '&gt;')
    .replaceAll('"', '&quot;');

String _spanHtml(RichSpan span) {
  var content = _escape(span.text).replaceAll(lineBreak, '<br>');
  final marks = span.marks;
  if (marks.bold) content = '<strong>$content</strong>';
  if (marks.italic) content = '<em>$content</em>';
  if (marks.underline) content = '<u>$content</u>';
  final link = marks.link;
  if (link == null) return content;
  final target = marks.newTab ? ' target="_blank"' : '';
  return '<a href="${_escape(link)}" rel="$linkRel"$target>$content</a>';
}

String _canonical(List<_Node> nodes) {
  final output = StringBuffer();
  for (final node in nodes) {
    switch (node) {
      case _Paragraph(:final spans):
        output
          ..write('<p>')
          ..writeAll(spans.map(_spanHtml))
          ..write('</p>');
      case _ListNode(:final ordered, :final items):
        final tag = ordered ? 'ol' : 'ul';
        output.write('<$tag>');
        for (final item in items) {
          output.write('<li>${_canonical(item)}</li>');
        }
        output.write('</$tag>');
    }
  }
  return output.toString();
}
