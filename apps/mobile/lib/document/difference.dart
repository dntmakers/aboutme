import 'rich_text.dart';

const int maxMarkedWords = 800;
const int maxMarkedBlocks = 200;

class TextPart {
  const TextPart(this.text, {this.isMarked = false});

  final String text;
  final bool isMarked;
}

class WordDifference {
  const WordDifference({
    required this.current,
    required this.proposed,
    required this.added,
    required this.removed,
  });

  final List<TextPart> current;
  final List<TextPart> proposed;
  final int added;
  final int removed;
}

class BlockDifference {
  const BlockDifference({
    required this.removedRows,
    required this.markedRows,
    required this.changed,
    required this.added,
    required this.removed,
  });

  final Set<int> removedRows;
  final Set<int> markedRows;
  final int changed;
  final int added;
  final int removed;
}

final RegExp _word = RegExp(r'\S+');

WordDifference? compareWords(String current, String proposed) {
  final before = _word.allMatches(current).toList();
  final after = _word.allMatches(proposed).toList();
  if (before.length + after.length > maxMarkedWords) return null;
  final kept = _common(
    [for (final word in before) word[0]!],
    [for (final word in after) word[0]!],
  );
  final keptBefore = {for (final (index, _) in kept) index};
  final keptAfter = {for (final (_, index) in kept) index};
  return WordDifference(
    current: _parts(current, before, keptBefore),
    proposed: _parts(proposed, after, keptAfter),
    added: after.length - kept.length,
    removed: before.length - kept.length,
  );
}

BlockDifference? compareBlocks(List<RichBlock> current, List<RichBlock> next) {
  if (current.length + next.length > maxMarkedBlocks) return null;
  return compareRows(
    [for (final block in current) _signature(block)],
    [for (final block in next) _signature(block)],
  );
}

BlockDifference compareRows(List<String> current, List<String> next) {
  final kept = [..._common(current, next), (current.length, next.length)];
  final removedRows = <int>{};
  final markedRows = <int>{};
  var changed = 0;
  var added = 0;
  var removed = 0;
  var before = 0;
  var after = 0;
  for (final (keptBefore, keptAfter) in kept) {
    final gone = keptBefore - before;
    final fresh = keptAfter - after;
    final pairs = gone < fresh ? gone : fresh;
    changed += pairs;
    added += fresh - pairs;
    removed += gone - pairs;
    for (var index = after; index < keptAfter; index += 1) {
      markedRows.add(index);
    }
    for (var index = before + pairs; index < keptBefore; index += 1) {
      removedRows.add(index);
    }
    before = keptBefore + 1;
    after = keptAfter + 1;
  }
  return BlockDifference(
    removedRows: removedRows,
    markedRows: markedRows,
    changed: changed,
    added: added,
    removed: removed,
  );
}

String _signature(RichBlock block) => [
  block.kind.name,
  block.indent,
  for (final RichSpan(:text, :marks) in block.spans)
    '${marks.bold}${marks.italic}${marks.underline}${marks.link}\u0000$text',
].join('\u0001');

List<TextPart> _parts(String text, List<RegExpMatch> words, Set<int> kept) {
  final parts = <TextPart>[];
  var from = 0;
  void add(int to, {required bool isMarked}) {
    if (to > from) {
      parts.add(TextPart(text.substring(from, to), isMarked: isMarked));
    }
    from = to;
  }

  for (var index = 0; index < words.length; index += 1) {
    if (kept.contains(index)) continue;
    var last = index;
    while (last + 1 < words.length && !kept.contains(last + 1)) {
      last += 1;
    }
    add(words[index].start, isMarked: false);
    add(words[last].end, isMarked: true);
    index = last;
  }
  add(text.length, isMarked: false);
  return parts;
}

List<(int, int)> _common(List<String> one, List<String> other) {
  final lengths = List.generate(
    one.length + 1,
    (_) => List.filled(other.length + 1, 0),
  );
  for (var row = one.length - 1; row >= 0; row -= 1) {
    for (var column = other.length - 1; column >= 0; column -= 1) {
      final skipRow = lengths[row + 1][column];
      final skipColumn = lengths[row][column + 1];
      lengths[row][column] = one[row] == other[column]
          ? lengths[row + 1][column + 1] + 1
          : skipRow >= skipColumn
          ? skipRow
          : skipColumn;
    }
  }
  final pairs = <(int, int)>[];
  var row = 0;
  var column = 0;
  while (row < one.length && column < other.length) {
    if (one[row] == other[column]) {
      pairs.add((row, column));
      row += 1;
      column += 1;
    } else if (lengths[row + 1][column] >= lengths[row][column + 1]) {
      row += 1;
    } else {
      column += 1;
    }
  }
  return pairs;
}
