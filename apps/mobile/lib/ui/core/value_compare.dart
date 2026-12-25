import 'package:material_ui/material_ui.dart';

import '../../l10n/generated/messages.dart';
import 'colors.dart';
import 'page.dart';

class ValueCompare extends StatelessWidget {
  const ValueCompare({
    required this.firstLabel,
    required this.first,
    required this.secondLabel,
    required this.second,
    this.semanticLabel,
    super.key,
  });

  final String firstLabel;
  final Widget first;
  final String secondLabel;
  final Widget second;
  final String? semanticLabel;

  @override
  Widget build(BuildContext context) {
    final panels = [
      ValuePanel(label: firstLabel, child: first),
      ValuePanel(label: secondLabel, isProposed: true, child: second),
    ];
    final isWide = MediaQuery.sizeOf(context).width >= wideLayout;
    return Semantics(
      label: semanticLabel,
      container: true,
      explicitChildNodes: semanticLabel != null,
      child: isWide
          ? Row(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Expanded(child: panels.first),
                const SizedBox(width: 8),
                Expanded(child: panels.last),
              ],
            )
          : Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [panels.first, const SizedBox(height: 8), panels.last],
            ),
    );
  }
}

class ValuePanel extends StatelessWidget {
  const ValuePanel({
    required this.label,
    required this.child,
    this.isProposed = false,
    super.key,
  });

  final String label;
  final Widget child;
  final bool isProposed;

  @override
  Widget build(BuildContext context) => DecoratedBox(
    decoration: BoxDecoration(
      color: isProposed ? context.colors.surface : context.colors.surfaceDim,
      borderRadius: BorderRadius.circular(10),
      border: isProposed ? Border.all(color: context.colors.outline) : null,
    ),
    child: Padding(
      padding: const EdgeInsets.all(12),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          MutedText(label, style: context.text.labelSmall),
          const SizedBox(height: 4),
          child,
        ],
      ),
    ),
  );
}

class ShortRow extends StatelessWidget {
  const ShortRow({required this.current, required this.proposed, super.key});

  final String current;
  final String proposed;

  @override
  Widget build(BuildContext context) {
    final becomes = Messages.of(context).proposalsBecomes;
    return Semantics(
      label: '$current, $becomes $proposed',
      excludeSemantics: true,
      child: Wrap(
        crossAxisAlignment: WrapCrossAlignment.center,
        spacing: 8,
        runSpacing: 4,
        children: [
          MutedText(current, style: context.text.bodyLarge),
          const Icon(Icons.arrow_forward, size: 18),
          Text(
            proposed,
            style: context.text.bodyLarge?.copyWith(
              fontWeight: FontWeight.w600,
              fontVariations: const [FontVariation('wght', 600)],
            ),
          ),
        ],
      ),
    );
  }
}
