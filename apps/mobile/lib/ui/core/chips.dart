import 'package:material_ui/material_ui.dart';

import 'buttons.dart';
import 'colors.dart';
import 'fields.dart';

class ChipInput extends StatefulWidget {
  const ChipInput({
    required this.label,
    required this.values,
    required this.onChanged,
    required this.removeName,
    required this.maxCount,
    required this.maxLength,
    required this.fullMessage,
    required this.tooLongMessage,
    this.hint,
    this.suggestions = const [],
    super.key,
  });

  final String label;
  final List<String> values;
  final ValueChanged<List<String>> onChanged;
  final String Function(String value) removeName;
  final int maxCount;
  final int maxLength;
  final String fullMessage;
  final String tooLongMessage;
  final String? hint;
  final List<String> suggestions;

  @override
  State<ChipInput> createState() => _ChipInputState();
}

class _ChipInputState extends State<ChipInput> {
  final TextEditingController _text = TextEditingController();
  String? _error;

  @override
  void dispose() {
    _text.dispose();
    super.dispose();
  }

  void _add(String source) {
    var values = [...widget.values];
    String? error;
    for (final part in source.split(',')) {
      final value = part.trim();
      if (value.isEmpty ||
          values.any((item) => item.toLowerCase() == value.toLowerCase())) {
        continue;
      }
      if (value.runes.length > widget.maxLength) {
        error = widget.tooLongMessage;
      } else if (values.length >= widget.maxCount) {
        error = widget.fullMessage;
      } else {
        values = [...values, value];
      }
    }
    setState(() => _error = error);
    if (error == null) _text.clear();
    if (values.length != widget.values.length) widget.onChanged(values);
  }

  @override
  Widget build(BuildContext context) {
    final typed = _text.text.trim().toLowerCase();
    final offered = typed.isEmpty
        ? const <String>[]
        : [
            for (final item in widget.suggestions)
              if (item.toLowerCase().startsWith(typed) &&
                  !widget.values.contains(item))
                item,
          ].take(4).toList();
    return FieldBlock(
      label: widget.label,
      hint: widget.hint,
      error: _error,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          if (widget.values.isNotEmpty)
            Padding(
              padding: const EdgeInsets.only(bottom: 8),
              child: Wrap(
                spacing: 8,
                runSpacing: 8,
                children: [
                  for (final value in widget.values)
                    RemovableChip(
                      label: value,
                      removeName: widget.removeName(value),
                      onRemoved: () => widget.onChanged([
                        for (final item in widget.values)
                          if (item != value) item,
                      ]),
                    ),
                ],
              ),
            ),
          Semantics(
            label: widget.label,
            child: TextField(
              controller: _text,
              style: context.text.bodyLarge,
              textInputAction: TextInputAction.done,
              onSubmitted: _add,
              onEditingComplete: () {},
              onChanged: (value) {
                if (value.contains(',')) {
                  _add(value);
                } else {
                  setState(() => _error = null);
                }
              },
            ),
          ),
          if (offered.isNotEmpty)
            Wrap(
              spacing: 8,
              children: [
                for (final item in offered)
                  AppButton(
                    label: item,
                    kind: ButtonKind.text,
                    onPressed: () => _add(item),
                  ),
              ],
            ),
        ],
      ),
    );
  }
}

class RemovableChip extends StatelessWidget {
  const RemovableChip({
    required this.label,
    required this.removeName,
    required this.onRemoved,
    super.key,
  });

  final String label;
  final String removeName;
  final VoidCallback onRemoved;

  @override
  Widget build(BuildContext context) => DecoratedBox(
    decoration: ShapeDecoration(
      color: context.colors.surfaceDim,
      shape: const StadiumBorder(),
    ),
    child: Padding(
      padding: const EdgeInsetsDirectional.only(start: 14),
      child: Row(
        mainAxisSize: MainAxisSize.min,
        children: [
          Flexible(child: Text(label, style: context.text.labelMedium)),
          NamedIconButton(
            icon: Icons.close,
            name: removeName,
            onPressed: onRemoved,
          ),
        ],
      ),
    ),
  );
}

class Tag extends StatelessWidget {
  const Tag(this.label, {this.icon, super.key});

  final String label;
  final IconData? icon;

  @override
  Widget build(BuildContext context) => DecoratedBox(
    decoration: ShapeDecoration(
      color: context.colors.surfaceDim,
      shape: const StadiumBorder(),
    ),
    child: Padding(
      padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 3),
      child: Row(
        mainAxisSize: MainAxisSize.min,
        children: [
          if (icon != null) ...[Icon(icon, size: 14), const SizedBox(width: 4)],
          Flexible(child: Text(label, style: context.text.labelSmall)),
        ],
      ),
    ),
  );
}
