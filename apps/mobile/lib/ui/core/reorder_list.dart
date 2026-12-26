import 'dart:async';

import 'package:flutter/semantics.dart';
import 'package:material_ui/material_ui.dart';

import '../../l10n/generated/messages.dart';
import 'buttons.dart';
import 'colors.dart';
import 'notices.dart';
import 'page.dart';
import 'sheets.dart';

List<MenuItem> moveItems(
  Messages messages, {
  required int index,
  required int length,
  required ValueChanged<int> onMove,
}) => [
  if (index > 0) ...[
    MenuItem(
      label: messages.controlsMoveUp,
      icon: Icons.arrow_upward,
      onSelected: () => onMove(index - 1),
    ),
    MenuItem(
      label: messages.controlsMoveStart,
      icon: Icons.vertical_align_top,
      onSelected: () => onMove(0),
    ),
  ],
  if (index < length - 1)
    MenuItem(
      label: messages.controlsMoveDown,
      icon: Icons.arrow_downward,
      onSelected: () => onMove(index + 1),
    ),
];

class ReorderRow {
  const ReorderRow({
    required this.id,
    required this.name,
    required this.child,
    this.onPressed,
    this.menu,
    this.minHeight = 56,
  });

  final String id;
  final String name;
  final Widget child;
  final VoidCallback? onPressed;
  final List<MenuItem> Function()? menu;
  final double minHeight;
}

class ReorderList extends StatelessWidget {
  const ReorderList({required this.rows, required this.onMoved, super.key});

  final List<ReorderRow> rows;
  final void Function(int from, int to) onMoved;

  void _move(BuildContext context, int from, int to) {
    if (from == to || to < 0 || to >= rows.length) return;
    onMoved(from, to);
    announce(
      context,
      Messages.of(context).reorderMoved(rows[from].name, to + 1, rows.length),
    );
  }

  @override
  Widget build(BuildContext context) => ReorderableListView.builder(
    shrinkWrap: true,
    physics: const NeverScrollableScrollPhysics(),
    buildDefaultDragHandles: false,
    itemCount: rows.length,
    onReorderItem: (from, to) => _move(context, from, to),
    proxyDecorator: (child, _, _) => DecoratedBox(
      decoration: BoxDecoration(
        color: context.colors.surfaceContainerLow,
        borderRadius: BorderRadius.circular(10),
        boxShadow: context.brand.shadowFloat,
      ),
      child: Material(type: MaterialType.transparency, child: child),
    ),
    itemBuilder: (context, index) {
      final messages = Messages.of(context);
      final row = rows[index];
      return KeyedSubtree(
        key: ValueKey(row.id),
        child: ConstrainedBox(
          constraints: BoxConstraints(minHeight: row.minHeight),
          child: Row(
            children: [
              if (rows.length > 1)
                ExcludeSemantics(
                  child: ReorderableDragStartListener(
                    index: index,
                    child: SizedBox.square(
                      dimension: 48,
                      child: Icon(
                        Icons.drag_indicator,
                        color: context.colors.onSurfaceVariant,
                      ),
                    ),
                  ),
                ),
              Expanded(
                child: MergeSemantics(
                  child: Semantics(
                    button: row.onPressed != null,
                    customSemanticsActions: {
                      if (index > 0)
                        CustomSemanticsAction(
                          label: messages.controlsMoveUp,
                        ): () =>
                            _move(context, index, index - 1),
                      if (index < rows.length - 1)
                        CustomSemanticsAction(
                          label: messages.controlsMoveDown,
                        ): () =>
                            _move(context, index, index + 1),
                    },
                    child: InkWell(
                      onTap: row.onPressed,
                      child: ConstrainedBox(
                        constraints: BoxConstraints(minHeight: row.minHeight),
                        child: Padding(
                          padding: const EdgeInsets.symmetric(vertical: 8),
                          child: Align(
                            alignment: AlignmentDirectional.centerStart,
                            heightFactor: 1,
                            child: row.child,
                          ),
                        ),
                      ),
                    ),
                  ),
                ),
              ),
              if (rows.length > 1 || row.menu != null)
                NamedIconButton(
                  icon: moreIcon(context),
                  name: messages.tracksOptions(row.name),
                  onPressed: () => unawaited(
                    showRowMenu(
                      context,
                      title: row.name,
                      items: [
                        ...moveItems(
                          messages,
                          index: index,
                          length: rows.length,
                          onMove: (to) => _move(context, index, to),
                        ),
                        ...?row.menu?.call(),
                      ],
                    ),
                  ),
                ),
            ],
          ),
        ),
      );
    },
  );
}
