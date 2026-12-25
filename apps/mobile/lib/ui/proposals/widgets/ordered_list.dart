import 'package:material_ui/material_ui.dart';

import '../../../document/difference.dart';
import '../../../l10n/generated/messages.dart';
import '../../core/colors.dart';
import '../../core/marked_values.dart';
import '../../core/page.dart';
import '../../core/rich_text_view.dart';

class ListRow {
  const ListRow(this.text, {this.note, this.mark = BlockMark.none});

  final String text;
  final String? note;
  final BlockMark mark;
}

class NumberedRows extends StatelessWidget {
  const NumberedRows(this.rows, {super.key});

  final List<ListRow> rows;

  @override
  Widget build(BuildContext context) {
    if (rows.isEmpty) {
      return MutedText(
        Messages.of(context).proposalsEmpty,
        style: context.text.bodyLarge,
      );
    }
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        for (final (index, row) in rows.indexed)
          Padding(
            padding: const EdgeInsets.only(bottom: 4),
            child: MarkedRow(
              mark: row.mark,
              child: Text.rich(
                TextSpan(
                  text: '${index + 1}. ${row.text}',
                  children: [
                    if (row.note case final String note)
                      TextSpan(
                        text: ' · $note',
                        style: TextStyle(
                          color: context.colors.onSurfaceVariant,
                        ),
                      ),
                  ],
                ),
                style: context.text.bodyLarge,
              ),
            ),
          ),
      ],
    );
  }
}

class RowsCompare extends StatelessWidget {
  const RowsCompare({required this.current, required this.proposed, super.key});

  final List<String> current;
  final List<String> proposed;

  @override
  Widget build(BuildContext context) {
    final messages = Messages.of(context);
    final difference = compareRows(current, proposed);
    final keptOrChanged = {
      for (var index = 0; index < current.length; index += 1)
        if (proposed.contains(current[index])) index,
    };
    Widget rows(List<String> values, BlockMark Function(int index) markOf) =>
        values.isEmpty
        ? MutedText(messages.proposalsEmpty, style: context.text.bodyLarge)
        : Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              for (final (index, value) in values.indexed)
                Padding(
                  padding: const EdgeInsets.only(bottom: 6),
                  child: MarkedRow(
                    mark: markOf(index),
                    child: Text(
                      value,
                      style: markOf(index) == BlockMark.removed
                          ? context.text.bodyLarge?.copyWith(
                              color: context.colors.onSurfaceVariant,
                              decoration: TextDecoration.lineThrough,
                            )
                          : context.text.bodyLarge,
                    ),
                  ),
                ),
            ],
          );
    return MarkedPair(
      summary: messages.proposalsBlockSummary(
        difference.changed,
        difference.added,
        difference.removed,
      ),
      current: rows(
        current,
        (index) =>
            keptOrChanged.contains(index) ? BlockMark.none : BlockMark.removed,
      ),
      proposed: rows(
        proposed,
        (index) => difference.markedRows.contains(index)
            ? BlockMark.changed
            : BlockMark.none,
      ),
    );
  }
}
