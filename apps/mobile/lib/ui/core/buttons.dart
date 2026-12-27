import 'package:material_ui/material_ui.dart';

import '../../l10n/generated/messages.dart';
import 'colors.dart';
import 'logo.dart';
import 'notices.dart';

enum ButtonKind { primary, seal, outline, destructive, text }

class BlockedReason extends StatelessWidget {
  const BlockedReason(this.text, {super.key});

  final String text;

  @override
  Widget build(BuildContext context) => Padding(
    padding: const EdgeInsets.only(bottom: 8),
    child: Text(
      text,
      style: context.text.bodyMedium?.copyWith(
        color: context.colors.onSurfaceVariant,
      ),
    ),
  );
}

class AppButton extends StatelessWidget {
  const AppButton({
    required this.label,
    required this.onPressed,
    this.kind = ButtonKind.primary,
    this.icon,
    this.disabledReason,
    this.showsReason = true,
    this.isBusy = false,
    this.needsConnection = false,
    this.isOffline = false,
    this.semanticLabel,
    this.focusNode,
    super.key,
  });

  final String label;
  final VoidCallback? onPressed;
  final ButtonKind kind;
  final IconData? icon;
  final String? disabledReason;
  final bool showsReason;
  final bool isBusy;
  final bool needsConnection;
  final bool isOffline;
  final String? semanticLabel;
  final FocusNode? focusNode;

  @override
  Widget build(BuildContext context) {
    final isBlocked = needsConnection && isOffline;
    final action = isBusy || onPressed == null
        ? null
        : isBlocked
        ? () => showNotice(context, Messages.of(context).commonNeedsConnection)
        : onPressed;
    final button = TextButton(
      onPressed: action,
      focusNode: focusNode,
      style: _styleOf(context),
      child: Row(
        mainAxisSize: MainAxisSize.min,
        mainAxisAlignment: MainAxisAlignment.center,
        children: [
          if (kind == ButtonKind.seal) ...[
            LogoMark(size: 18, color: context.brand.onSeal, isSmall: true),
            const SizedBox(width: 8),
          ] else if (icon != null) ...[
            Icon(icon, size: 18),
            const SizedBox(width: 8),
          ],
          Flexible(
            child: Text(
              label,
              textAlign: TextAlign.center,
              semanticsLabel: semanticLabel,
            ),
          ),
        ],
      ),
    );
    if (action != null) return button;
    final reason = isBusy ? null : disabledReason;
    final blocked = Semantics(
      button: true,
      enabled: false,
      label: semanticLabel ?? label,
      hint: reason,
      container: true,
      excludeSemantics: true,
      child: Opacity(opacity: 0.38, child: button),
    );
    if (reason == null || !showsReason) return blocked;
    return Column(
      mainAxisSize: MainAxisSize.min,
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        ExcludeSemantics(child: BlockedReason(reason)),
        blocked,
      ],
    );
  }

  ButtonStyle _styleOf(BuildContext context) {
    final colors = context.colors;
    final brand = context.brand;
    const clear = Color(0x00000000);
    final (
      Color ground,
      Color ink,
      Color pressed,
      Color? edge,
    ) = switch (kind) {
      ButtonKind.primary => (
        colors.primary,
        colors.onPrimary,
        brand.primaryPressed,
        null,
      ),
      ButtonKind.seal => (brand.seal, brand.onSeal, brand.sealPressed, null),
      ButtonKind.outline => (
        clear,
        colors.onSurface,
        brand.pressed,
        colors.onSurface,
      ),
      ButtonKind.destructive => (
        clear,
        colors.error,
        brand.destructivePressed,
        colors.error,
      ),
      ButtonKind.text => (clear, colors.onSurface, brand.pressed, null),
    };
    return ButtonStyle(
      minimumSize: const WidgetStatePropertyAll(Size(48, 48)),
      padding: const WidgetStatePropertyAll(
        EdgeInsets.symmetric(horizontal: 20, vertical: 12),
      ),
      shape: const WidgetStatePropertyAll(StadiumBorder()),
      side: edge == null
          ? null
          : WidgetStatePropertyAll(BorderSide(color: edge, width: 1.5)),
      textStyle: WidgetStatePropertyAll(context.text.labelLarge),
      foregroundColor: WidgetStatePropertyAll(ink),
      iconColor: WidgetStatePropertyAll(ink),
      overlayColor: const WidgetStatePropertyAll(clear),
      animationDuration: MediaQuery.disableAnimationsOf(context)
          ? Duration.zero
          : const Duration(milliseconds: 150),
      backgroundColor: WidgetStateProperty.resolveWith(
        (states) => states.contains(WidgetState.pressed) ? pressed : ground,
      ),
    );
  }
}

class NamedIconButton extends StatelessWidget {
  const NamedIconButton({
    required this.icon,
    required this.name,
    required this.onPressed,
    this.focusNode,
    this.color,
    this.isSelected = false,
    super.key,
  });

  final IconData icon;
  final String name;
  final VoidCallback? onPressed;
  final FocusNode? focusNode;
  final Color? color;
  final bool isSelected;

  @override
  Widget build(BuildContext context) => Semantics(
    selected: isSelected ? true : null,
    child: IconButton(
      onPressed: onPressed,
      focusNode: focusNode,
      tooltip: name,
      icon: Icon(icon),
      style: ButtonStyle(
        minimumSize: const WidgetStatePropertyAll(Size(48, 48)),
        foregroundColor: WidgetStateProperty.resolveWith(
          (states) => states.contains(WidgetState.disabled)
              ? context.colors.onSurfaceVariant.withValues(alpha: 0.38)
              : isSelected
              ? context.colors.onSecondary
              : color ?? context.colors.onSurfaceVariant,
        ),
        backgroundColor: WidgetStatePropertyAll(
          isSelected ? context.colors.secondary : const Color(0x00000000),
        ),
        shape: const WidgetStatePropertyAll(StadiumBorder()),
      ),
    ),
  );
}

class ButtonGroup extends StatelessWidget {
  const ButtonGroup({required this.children, super.key});

  final List<Widget> children;

  @override
  Widget build(BuildContext context) => Column(
    crossAxisAlignment: CrossAxisAlignment.stretch,
    children: [
      for (final (index, child) in children.indexed) ...[
        if (index > 0) const SizedBox(height: 8),
        child,
      ],
    ],
  );
}

class WebLinkRow extends StatelessWidget {
  const WebLinkRow({
    required this.title,
    required this.onPressed,
    this.note,
    super.key,
  });

  final String title;
  final String? note;
  final VoidCallback onPressed;

  @override
  Widget build(BuildContext context) => MergeSemantics(
    child: Semantics(
      hint: Messages.of(context).commonOpensBrowser,
      child: AppRow(
        title: title,
        lines: [?note],
        trailing: const Icon(Icons.open_in_new, size: 24),
        onPressed: onPressed,
      ),
    ),
  );
}

class AppRow extends StatelessWidget {
  const AppRow({
    required this.title,
    this.lines = const [],
    this.icon,
    this.trailing,
    this.onPressed,
    this.isDestructive = false,
    super.key,
  });

  final String title;
  final List<String> lines;
  final IconData? icon;
  final Widget? trailing;
  final VoidCallback? onPressed;
  final bool isDestructive;

  @override
  Widget build(BuildContext context) {
    final ink = isDestructive ? context.colors.error : context.colors.onSurface;
    return Semantics(
      button: onPressed != null,
      child: InkWell(
        onTap: onPressed,
        child: ConstrainedBox(
          constraints: const BoxConstraints(minHeight: 56),
          child: Padding(
            padding: const EdgeInsets.symmetric(vertical: 8, horizontal: 4),
            child: Row(
              children: [
                if (icon != null) ...[
                  Icon(icon, color: isDestructive ? ink : null),
                  const SizedBox(width: 12),
                ],
                Expanded(
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    mainAxisAlignment: MainAxisAlignment.center,
                    mainAxisSize: MainAxisSize.min,
                    children: [
                      Text(
                        title,
                        style: context.text.titleMedium?.copyWith(color: ink),
                      ),
                      for (final line in lines)
                        Text(
                          line,
                          style: context.text.bodyMedium?.copyWith(
                            color: context.colors.onSurfaceVariant,
                          ),
                        ),
                    ],
                  ),
                ),
                if (trailing != null) ...[const SizedBox(width: 8), trailing!],
              ],
            ),
          ),
        ),
      ),
    );
  }
}
