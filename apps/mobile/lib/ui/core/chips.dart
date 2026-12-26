import 'package:material_ui/material_ui.dart';

import 'buttons.dart';
import 'colors.dart';
import 'fields.dart';

({List<String> values, bool isFull, bool isTooLong}) addChips(
  List<String> values,
  String source, {
  required int maxCount,
  required int maxLength,
}) {
  final added = [...values];
  var isFull = false;
  var isTooLong = false;
  for (final part in source.split(',')) {
    final value = part.trim();
    if (value.isEmpty ||
        added.any((item) => item.toLowerCase() == value.toLowerCase())) {
      continue;
    }
    if (value.runes.length > maxLength) {
      isTooLong = true;
    } else if (added.length >= maxCount) {
      isFull = true;
    } else {
      added.add(value);
    }
  }
  return (values: added, isFull: isFull, isTooLong: isTooLong);
}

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
    this.onTyped,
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
  final ValueChanged<String>? onTyped;
  final String? hint;
  final List<String> suggestions;

  @override
  State<ChipInput> createState() => _ChipInputState();
}

class _ChipInputState extends State<ChipInput> {
  final TextEditingController _text = TextEditingController();
  final FocusNode _focus = FocusNode();
  late final AppLifecycleListener _lifecycle;
  String? _error;
  bool _isLeaving = false;

  @override
  void initState() {
    super.initState();
    _focus.addListener(_focusChanged);
    _lifecycle = AppLifecycleListener(
      onInactive: () {
        if (widget.onTyped == null) _addTyped();
      },
    );
  }

  void _addTyped() {
    if (_text.text.trim().isNotEmpty) _add(_text.text);
  }

  void _focusChanged() {
    if (!_focus.hasFocus) _addTyped();
  }

  @override
  void deactivate() {
    _isLeaving = true;
    _addTyped();
    super.deactivate();
  }

  @override
  void activate() {
    super.activate();
    _isLeaving = false;
  }

  @override
  void dispose() {
    _lifecycle.dispose();
    _focus
      ..removeListener(_focusChanged)
      ..dispose();
    _text.dispose();
    super.dispose();
  }

  void _add(String source) {
    final added = addChips(
      widget.values,
      source,
      maxCount: widget.maxCount,
      maxLength: widget.maxLength,
    );
    final error = added.isTooLong
        ? widget.tooLongMessage
        : added.isFull
        ? widget.fullMessage
        : null;
    if (!_isLeaving) {
      setState(() => _error = error);
      if (error == null) _text.clear();
    }
    widget.onTyped?.call(error == null ? '' : source);
    if (added.values.length != widget.values.length) {
      widget.onChanged(added.values);
    }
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
              focusNode: _focus,
              style: context.text.bodyLarge,
              textInputAction: TextInputAction.done,
              onSubmitted: _add,
              onEditingComplete: () {},
              onChanged: (value) {
                if (value.contains(',')) return _add(value);
                setState(() => _error = null);
                widget.onTyped?.call(value);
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
