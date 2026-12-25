import 'package:material_ui/material_ui.dart';

import '../../document/hidden_characters.dart';
import '../../document/rich_text.dart';
import '../../l10n/generated/messages.dart';
import 'colors.dart';

class RichTextView extends StatelessWidget {
  const RichTextView(
    this.source, {
    this.locale,
    this.maxLines,
    this.showsAddresses = false,
    super.key,
  });

  final String source;
  final Locale? locale;
  final int? maxLines;
  final bool showsAddresses;

  @override
  Widget build(BuildContext context) => RichBlocksView(
    RichTextDocument.parse(source).blocks,
    locale: locale,
    maxLines: maxLines,
    showsAddresses: showsAddresses,
  );
}

enum BlockMark { none, changed, removed }

class RichBlocksView extends StatelessWidget {
  const RichBlocksView(
    this.blocks, {
    this.locale,
    this.maxLines,
    this.showsAddresses = false,
    this.markOf,
    super.key,
  });

  final List<RichBlock> blocks;
  final Locale? locale;
  final int? maxLines;
  final bool showsAddresses;
  final BlockMark Function(int index)? markOf;

  @override
  Widget build(BuildContext context) {
    final maxLines = this.maxLines;
    if (maxLines != null) {
      final numbers = _numbers();
      return Text.rich(
        TextSpan(
          children: [
            for (final (index, block) in blocks.indexed) ...[
              if (index > 0) const TextSpan(text: '\n'),
              if (block.kind != RichBlockKind.paragraph)
                TextSpan(text: '${_marker(block, numbers[index])} '),
              ..._spans(context, block),
            ],
          ],
        ),
        locale: locale,
        style: context.text.bodyLarge,
        maxLines: maxLines,
        overflow: TextOverflow.ellipsis,
      );
    }
    final numbers = _numbers();
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        for (final (index, block) in blocks.indexed)
          _Block(
            block: block,
            marker: _marker(block, numbers[index]),
            mark: markOf?.call(index) ?? BlockMark.none,
            spans: _spans(context, block),
            locale: locale,
          ),
      ],
    );
  }

  List<int> _numbers() {
    final counts = <int, int>{};
    return [
      for (final block in blocks)
        () {
          if (block.kind != RichBlockKind.ordered) {
            counts.removeWhere((indent, _) => indent >= block.indent);
            return 0;
          }
          counts.removeWhere((indent, _) => indent > block.indent);
          return counts.update(
            block.indent,
            (count) => count + 1,
            ifAbsent: () => 1,
          );
        }(),
    ];
  }

  static String _marker(RichBlock block, int number) => switch (block.kind) {
    RichBlockKind.paragraph => '',
    RichBlockKind.bullet => '•',
    RichBlockKind.ordered => '$number.',
  };

  List<InlineSpan> _spans(BuildContext context, RichBlock block) => [
    for (final span in block.spans)
      TextSpan(
        text: span.text.replaceAll(lineBreak, '\n'),
        style: _style(context, span.marks),
        children: [
          if (showsAddresses && span.marks.link != null)
            TextSpan(
              text: ' (${withoutHiddenCharacters(span.marks.link!)})',
              style: TextStyle(
                color: context.colors.onSurfaceVariant,
                decoration: TextDecoration.none,
              ),
            ),
        ],
      ),
  ];

  static TextStyle _style(BuildContext context, RichMarks marks) => TextStyle(
    fontWeight: marks.bold ? FontWeight.w700 : null,
    fontVariations: marks.bold ? const [FontVariation('wght', 700)] : null,
    fontStyle: marks.italic ? FontStyle.italic : null,
    color: marks.link == null ? null : context.brand.link,
    decoration: marks.underline || marks.link != null
        ? TextDecoration.underline
        : null,
  );
}

class _Block extends StatelessWidget {
  const _Block({
    required this.block,
    required this.marker,
    required this.mark,
    required this.spans,
    required this.locale,
  });

  final RichBlock block;
  final String marker;
  final BlockMark mark;
  final List<InlineSpan> spans;
  final Locale? locale;

  @override
  Widget build(BuildContext context) {
    final style = context.text.bodyLarge;
    final text = Text.rich(
      TextSpan(children: spans),
      locale: locale,
      style: style,
    );
    final body = marker.isEmpty
        ? text
        : Row(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              SizedBox(
                width: MediaQuery.textScalerOf(context).scale(24),
                child: Text(marker, style: style),
              ),
              Expanded(child: text),
            ],
          );
    return Padding(
      padding: EdgeInsetsDirectional.only(
        start: block.indent * 16.0,
        bottom: block.kind == RichBlockKind.paragraph ? 8 : 4,
      ),
      child: MarkedRow(mark: mark, child: body),
    );
  }
}

const Object markTag = 'mark';

class MarkedRow extends StatelessWidget {
  const MarkedRow({required this.mark, required this.child, super.key});

  final BlockMark mark;
  final Widget child;

  @override
  Widget build(BuildContext context) {
    if (mark == BlockMark.none) return child;
    final messages = Messages.of(context);
    return MetaData(
      metaData: markTag,
      child: MergeSemantics(
        child: Semantics(
          label: mark == BlockMark.removed
              ? messages.proposalsMarkRemoved
              : messages.proposalsMarkChanged,
          child: _edge(context),
        ),
      ),
    );
  }

  Widget _edge(BuildContext context) => Container(
    padding: const EdgeInsetsDirectional.only(start: 9),
    decoration: BoxDecoration(
      border: BorderDirectional(
        start: BorderSide(
          width: 3,
          color: mark == BlockMark.removed
              ? context.colors.outline
              : context.colors.onSurface,
        ),
      ),
    ),
    child: child,
  );
}
