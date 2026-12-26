import 'package:material_ui/material_ui.dart';

import 'colors.dart';
import 'large_text.dart';

class Choice<T> {
  const Choice(this.value, this.label, {this.name});

  final T value;
  final String label;
  final String? name;
}

class SegmentedPill<T> extends StatelessWidget {
  const SegmentedPill({
    required this.choices,
    required this.selected,
    required this.onSelected,
    this.isExpanded = true,
    super.key,
  });

  final List<Choice<T>> choices;
  final T selected;
  final ValueChanged<T> onSelected;
  final bool isExpanded;

  bool _fits(BuildContext context, double width) {
    if (!isExpanded || !hasLargeText(context)) return true;
    final painter = TextPainter(
      textDirection: Directionality.of(context),
      textScaler: MediaQuery.textScalerOf(context),
    );
    final room = width / choices.length - 32;
    final fits = choices.every((choice) {
      painter
        ..text = TextSpan(text: choice.label, style: context.text.titleSmall)
        ..layout();
      return painter.width <= room;
    });
    painter.dispose();
    return fits;
  }

  @override
  Widget build(BuildContext context) => isExpanded
      ? LayoutBuilder(
          builder: (context, constraints) =>
              _fits(context, constraints.maxWidth)
              ? _row(context)
              : _column(context),
        )
      : _row(context);

  Widget _column(BuildContext context) => DecoratedBox(
    decoration: BoxDecoration(
      color: context.colors.surfaceDim,
      borderRadius: BorderRadius.circular(24),
    ),
    child: Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [for (final choice in choices) _segment(choice)],
    ),
  );

  Widget _segment(Choice<T> choice) => _Segment(
    choice: choice,
    isSelected: choice.value == selected,
    onPressed: () => onSelected(choice.value),
  );

  Widget _row(BuildContext context) => DecoratedBox(
    decoration: ShapeDecoration(
      color: context.colors.surfaceDim,
      shape: const StadiumBorder(),
    ),
    child: Row(
      mainAxisSize: isExpanded ? MainAxisSize.max : MainAxisSize.min,
      children: [
        for (final choice in choices)
          Flexible(
            fit: isExpanded ? FlexFit.tight : FlexFit.loose,
            child: _segment(choice),
          ),
      ],
    ),
  );
}

class _Segment<T> extends StatelessWidget {
  const _Segment({
    required this.choice,
    required this.isSelected,
    required this.onPressed,
  });

  final Choice<T> choice;
  final bool isSelected;
  final VoidCallback onPressed;

  @override
  Widget build(BuildContext context) => Semantics(
    button: true,
    selected: isSelected,
    inMutuallyExclusiveGroup: true,
    label: choice.name ?? choice.label,
    excludeSemantics: true,
    onTap: onPressed,
    child: GestureDetector(
      behavior: HitTestBehavior.opaque,
      onTap: onPressed,
      child: ConstrainedBox(
        constraints: const BoxConstraints(minHeight: 48, minWidth: 48),
        child: Padding(
          padding: const EdgeInsets.all(4),
          child: DecoratedBox(
            decoration: ShapeDecoration(
              color: isSelected
                  ? context.colors.secondary
                  : const Color(0x00000000),
              shape: const StadiumBorder(),
            ),
            child: Padding(
              padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 8),
              child: Center(
                widthFactor: 1,
                heightFactor: 1,
                child: Text(
                  choice.label,
                  textAlign: TextAlign.center,
                  style: context.text.titleSmall?.copyWith(
                    color: isSelected
                        ? context.colors.onSecondary
                        : context.colors.onSurface,
                  ),
                ),
              ),
            ),
          ),
        ),
      ),
    ),
  );
}

class ChoicePills<T> extends StatelessWidget {
  const ChoicePills({
    required this.choices,
    required this.selected,
    required this.onSelected,
    super.key,
  });

  final List<Choice<T>> choices;
  final T selected;
  final ValueChanged<T> onSelected;

  @override
  Widget build(BuildContext context) => Wrap(
    spacing: 8,
    runSpacing: 8,
    children: [
      for (final choice in choices)
        Semantics(
          inMutuallyExclusiveGroup: true,
          checked: choice.value == selected,
          label: choice.name ?? choice.label,
          excludeSemantics: true,
          onTap: () => onSelected(choice.value),
          child: Material(
            color: choice.value == selected
                ? context.colors.secondary
                : context.colors.surface,
            shape: StadiumBorder(
              side: BorderSide(
                color: choice.value == selected
                    ? context.colors.secondary
                    : context.colors.outline,
              ),
            ),
            clipBehavior: Clip.antiAlias,
            child: InkWell(
              onTap: () => onSelected(choice.value),
              child: ConstrainedBox(
                constraints: const BoxConstraints(minHeight: 48, minWidth: 48),
                child: Padding(
                  padding: const EdgeInsets.symmetric(
                    horizontal: 16,
                    vertical: 12,
                  ),
                  child: Center(
                    widthFactor: 1,
                    heightFactor: 1,
                    child: Text(
                      choice.label,
                      style: context.text.labelLarge?.copyWith(
                        color: choice.value == selected
                            ? context.colors.onSecondary
                            : context.colors.onSurface,
                      ),
                    ),
                  ),
                ),
              ),
            ),
          ),
        ),
    ],
  );
}

class RadioRows<T> extends StatelessWidget {
  const RadioRows({
    required this.choices,
    required this.selected,
    required this.onSelected,
    super.key,
  });

  final List<Choice<T>> choices;
  final T selected;
  final ValueChanged<T> onSelected;

  @override
  Widget build(BuildContext context) => Column(
    children: [
      for (final choice in choices)
        Semantics(
          inMutuallyExclusiveGroup: true,
          checked: choice.value == selected,
          label: choice.name ?? choice.label,
          excludeSemantics: true,
          onTap: () => onSelected(choice.value),
          child: InkWell(
            onTap: () => onSelected(choice.value),
            child: ConstrainedBox(
              constraints: const BoxConstraints(minHeight: 48),
              child: Row(
                children: [
                  Icon(
                    choice.value == selected
                        ? Icons.radio_button_checked
                        : Icons.radio_button_unchecked,
                    color: choice.value == selected
                        ? context.colors.primary
                        : context.colors.outline,
                  ),
                  const SizedBox(width: 12),
                  Expanded(
                    child: Text(choice.label, style: context.text.bodyLarge),
                  ),
                ],
              ),
            ),
          ),
        ),
    ],
  );
}
