import 'package:flutter/rendering.dart';
import 'package:material_ui/material_ui.dart';

import '../../document/difference.dart';
import '../../document/rich_text.dart';
import '../../l10n/generated/messages.dart';
import 'buttons.dart';
import 'colors.dart';
import 'page.dart';
import 'rich_text_view.dart';
import 'value_compare.dart';

const double _clippedHeight = 240;

typedef CompareLabels = ({String first, String second});

class MarkedSpan extends TextSpan {
  const MarkedSpan({super.text, super.style});
}

class WordCompare extends StatelessWidget {
  const WordCompare({
    required this.current,
    required this.proposed,
    this.labels,
    this.locale,
    super.key,
  });

  final String current;
  final String proposed;
  final CompareLabels? labels;
  final Locale? locale;

  @override
  Widget build(BuildContext context) {
    final messages = Messages.of(context);
    final difference = compareWords(current, proposed);
    return MarkedPair(
      labels: labels,
      note: difference == null ? messages.proposalsMarksSkipped : null,
      summary: difference == null
          ? null
          : messages.proposalsMarkSummary(difference.added, difference.removed),
      current: _MarkedText(
        parts: difference?.current ?? [TextPart(current)],
        mark: TextStyle(
          color: context.colors.onSurfaceVariant,
          decoration: TextDecoration.lineThrough,
        ),
        locale: locale,
      ),
      proposed: _MarkedText(
        parts: difference?.proposed ?? [TextPart(proposed)],
        mark: TextStyle(
          color: context.colors.onSecondaryContainer,
          backgroundColor: context.colors.secondaryContainer,
          decoration: TextDecoration.underline,
          decorationColor: context.colors.onSurface,
          decorationThickness: 2,
        ),
        locale: locale,
      ),
    );
  }
}

class _MarkedText extends StatelessWidget {
  const _MarkedText({
    required this.parts,
    required this.mark,
    required this.locale,
  });

  final List<TextPart> parts;
  final TextStyle mark;
  final Locale? locale;

  @override
  Widget build(BuildContext context) {
    if (parts.every((part) => part.text.trim().isEmpty)) {
      return MutedText(
        Messages.of(context).proposalsEmpty,
        style: context.text.bodyLarge,
      );
    }
    return Text.rich(
      TextSpan(
        children: [
          for (final part in parts)
            part.isMarked
                ? MarkedSpan(text: part.text, style: mark)
                : TextSpan(text: part.text),
        ],
      ),
      locale: locale,
      style: context.text.bodyLarge,
    );
  }
}

class RichCompare extends StatelessWidget {
  const RichCompare({
    required this.current,
    required this.proposed,
    this.labels,
    this.locale,
    super.key,
  });

  final String current;
  final String proposed;
  final CompareLabels? labels;
  final Locale? locale;

  @override
  Widget build(BuildContext context) {
    final messages = Messages.of(context);
    final before = RichTextDocument.parse(current).blocks;
    final after = RichTextDocument.parse(proposed).blocks;
    final difference = compareBlocks(before, after);
    Widget side(List<RichBlock> blocks, Set<int>? marked, BlockMark mark) =>
        blocks.isEmpty
        ? MutedText(messages.proposalsEmpty, style: context.text.bodyLarge)
        : RichBlocksView(
            blocks,
            locale: locale,
            showsAddresses: true,
            markOf: (index) =>
                marked?.contains(index) ?? false ? mark : BlockMark.none,
          );
    return MarkedPair(
      labels: labels,
      note: difference == null ? messages.proposalsMarksSkipped : null,
      summary: difference == null
          ? null
          : messages.proposalsBlockSummary(
              difference.changed,
              difference.added,
              difference.removed,
            ),
      current: side(before, difference?.removedRows, BlockMark.removed),
      proposed: side(after, difference?.markedRows, BlockMark.changed),
    );
  }
}

class MarkedPair extends StatefulWidget {
  const MarkedPair({
    required this.current,
    required this.proposed,
    this.labels,
    this.summary,
    this.note,
    super.key,
  });

  final Widget current;
  final Widget proposed;
  final CompareLabels? labels;
  final String? summary;
  final String? note;

  @override
  State<MarkedPair> createState() => _MarkedPairState();
}

class _MarkedPairState extends State<MarkedPair> {
  final Map<int, ({bool isCut, bool hasMark})> _sides = {};
  bool _isOpen = false;

  void _measured(int side, {required bool isCut, required bool hasMark}) {
    final next = (isCut: isCut, hasMark: hasMark);
    if (_sides[side] == next) return;
    setState(() => _sides[side] = next);
  }

  @override
  Widget build(BuildContext context) {
    final messages = Messages.of(context);
    final isCut = _sides.values.any((side) => side.isCut);
    final hasMark = _sides.values.any((side) => side.hasMark);
    Widget side(int index, Widget child) => ClippedValue(
      isOpen: _isOpen,
      onMeasured: ({required isCut, required hasMark}) =>
          _measured(index, isCut: isCut, hasMark: hasMark),
      child: child,
    );
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        ValueCompare(
          firstLabel: widget.labels?.first ?? messages.proposalsCurrent,
          first: side(0, widget.current),
          secondLabel: widget.labels?.second ?? messages.proposalsProposed,
          second: side(1, widget.proposed),
          semanticLabel: widget.summary,
        ),
        if (isCut)
          Align(
            alignment: AlignmentDirectional.centerStart,
            child: AppButton(
              label: _isOpen
                  ? messages.proposalsShowLess
                  : hasMark
                  ? '${messages.proposalsShowMore} · '
                        '${messages.proposalsMarksBelow}'
                  : messages.proposalsShowMore,
              kind: ButtonKind.text,
              onPressed: () => setState(() => _isOpen = !_isOpen),
            ),
          ),
        if (widget.note case final String note) MutedText(note),
      ],
    );
  }
}

class ClippedValue extends StatefulWidget {
  const ClippedValue({
    required this.child,
    required this.isOpen,
    required this.onMeasured,
    super.key,
  });

  final Widget child;
  final bool isOpen;
  final void Function({required bool isCut, required bool hasMark}) onMeasured;

  @override
  State<ClippedValue> createState() => _ClippedValueState();
}

class _ClippedValueState extends State<ClippedValue> {
  final GlobalKey _content = GlobalKey();

  void _measure() {
    if (!mounted) return;
    final box = _content.currentContext?.findRenderObject();
    if (box is! RenderBox || !box.hasSize) return;
    final isCut = box.size.height > _clippedHeight;
    widget.onMeasured(isCut: isCut, hasMark: isCut && _hasMarkBelow(box, box));
  }

  @override
  Widget build(BuildContext context) {
    WidgetsBinding.instance.addPostFrameCallback((_) => _measure());
    return ConstrainedBox(
      constraints: BoxConstraints(
        maxHeight: widget.isOpen ? double.infinity : _clippedHeight,
      ),
      child: SingleChildScrollView(
        physics: const NeverScrollableScrollPhysics(),
        child: KeyedSubtree(key: _content, child: widget.child),
      ),
    );
  }
}

bool _hasMarkBelow(RenderObject node, RenderBox root) {
  if (node is RenderMetaData && node.metaData == markTag) {
    final bottom = node
        .localToGlobal(Offset(0, node.size.height), ancestor: root)
        .dy;
    if (bottom > _clippedHeight) return true;
  }
  if (node is RenderParagraph) {
    final top = node.localToGlobal(Offset.zero, ancestor: root).dy;
    var from = 0;
    var isBelow = false;
    node.text.visitChildren((span) {
      if (span is! TextSpan) return true;
      final length = span.text?.length ?? 0;
      if (span is MarkedSpan) {
        isBelow = node
            .getBoxesForSelection(
              TextSelection(baseOffset: from, extentOffset: from + length),
            )
            .any((box) => top + box.bottom > _clippedHeight);
      }
      from += length;
      return !isBelow;
    });
    if (isBelow) return true;
  }
  var isFound = false;
  node.visitChildren((child) {
    isFound = isFound || _hasMarkBelow(child, root);
  });
  return isFound;
}
