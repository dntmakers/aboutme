import 'package:flutter/services.dart';
import 'package:material_ui/material_ui.dart';

import '../../l10n/generated/messages.dart';
import 'colors.dart';

class FieldBlock extends StatelessWidget {
  const FieldBlock({
    required this.label,
    required this.child,
    this.hint,
    this.error,
    super.key,
  });

  final String label;
  final Widget child;
  final String? hint;
  final String? error;

  @override
  Widget build(BuildContext context) => Padding(
    padding: const EdgeInsets.only(bottom: 16),
    child: Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        ExcludeSemantics(child: Text(label, style: context.text.labelMedium)),
        const SizedBox(height: 6),
        child,
        if (hint case final String hint) ...[
          const SizedBox(height: 6),
          Text(
            hint,
            style: context.text.bodyMedium?.copyWith(
              color: context.colors.onSurfaceVariant,
            ),
          ),
        ],
        if (error case final String error) FieldError(error),
      ],
    ),
  );
}

class FieldError extends StatelessWidget {
  const FieldError(this.message, {super.key});

  final String message;

  @override
  Widget build(BuildContext context) => Semantics(
    liveRegion: true,
    child: Padding(
      padding: const EdgeInsets.only(top: 6),
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Icon(Icons.error_outline, size: 18, color: context.colors.error),
          const SizedBox(width: 6),
          Expanded(
            child: Text(
              message,
              style: context.text.bodyMedium?.copyWith(
                color: context.colors.error,
              ),
            ),
          ),
        ],
      ),
    ),
  );
}

class CommitField extends StatefulWidget {
  const CommitField({
    required this.label,
    required this.value,
    required this.onCommit,
    this.onChanged,
    this.hint,
    this.placeholder,
    this.error,
    this.maxLength,
    this.keyboardType,
    this.isRequired = false,
    this.isLast = false,
    this.isEnabled = true,
    this.isMarked = false,
    this.maxLines = 1,
    this.minLines,
    this.prefix,
    this.formatters = const [],
    this.capitalization = TextCapitalization.none,
    this.focusNode,
    super.key,
  });

  final String label;
  final String value;
  final ValueChanged<String> onCommit;
  final ValueChanged<String>? onChanged;
  final String? hint;
  final String? placeholder;
  final String? error;
  final int? maxLength;
  final TextInputType? keyboardType;
  final bool isRequired;
  final bool isLast;
  final bool isEnabled;
  final bool isMarked;
  final int? maxLines;
  final int? minLines;
  final String? prefix;
  final List<TextInputFormatter> formatters;
  final TextCapitalization capitalization;
  final FocusNode? focusNode;

  @override
  State<CommitField> createState() => _CommitFieldState();
}

class _CommitFieldState extends State<CommitField> {
  late final TextEditingController _text = TextEditingController(
    text: widget.value,
  );
  FocusNode? _own;
  late String _committed = widget.value;
  late final AppLifecycleListener _lifecycle;

  FocusNode get _focus => widget.focusNode ?? (_own ??= FocusNode());

  @override
  void initState() {
    super.initState();
    _focus.addListener(_focusChanged);
    _lifecycle = AppLifecycleListener(onInactive: _commit);
  }

  @override
  void didUpdateWidget(CommitField old) {
    super.didUpdateWidget(old);
    if (!_focus.hasFocus && widget.value != _text.text) {
      _text.text = widget.value;
    }
    if (!_focus.hasFocus) _committed = widget.value;
  }

  void _focusChanged() {
    if (_focus.hasFocus) {
      _committed = widget.value;
    } else {
      _commit();
    }
  }

  void _commit() {
    final value = _text.text;
    if (value == _committed) return;
    _committed = value;
    widget.onCommit(value);
  }

  @override
  void deactivate() {
    _commit();
    super.deactivate();
  }

  @override
  void dispose() {
    _lifecycle.dispose();
    _focus.removeListener(_focusChanged);
    _own?.dispose();
    _text.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final messages = Messages.of(context);
    final hasEdge = widget.error != null || widget.isMarked;
    final edge = OutlineInputBorder(
      borderRadius: BorderRadius.circular(10),
      borderSide: BorderSide(color: context.colors.error, width: 2),
    );
    final isLong = widget.maxLines != 1;
    return FieldBlock(
      label: widget.label,
      hint: widget.hint,
      error: widget.error,
      child: Semantics(
        label: widget.isRequired
            ? '${widget.label}, ${messages.commonRequired}'
            : widget.label,
        child: TextField(
          controller: _text,
          focusNode: _focus,
          enabled: widget.isEnabled,
          keyboardType:
              widget.keyboardType ?? (isLong ? TextInputType.multiline : null),
          textInputAction: isLong
              ? TextInputAction.newline
              : widget.isLast
              ? TextInputAction.done
              : TextInputAction.next,
          textCapitalization: widget.capitalization,
          maxLines: widget.maxLines,
          minLines: widget.minLines,
          autocorrect: widget.keyboardType != TextInputType.url,
          inputFormatters: widget.formatters,
          style: context.text.bodyLarge,
          scrollPadding: const EdgeInsets.all(48),
          onChanged: widget.onChanged,
          onSubmitted: isLong ? null : (_) => _commit(),
          decoration: InputDecoration(
            hintText: widget.placeholder,
            prefixIcon: widget.prefix == null
                ? null
                : _Prefix(text: widget.prefix!),
            enabledBorder: hasEdge ? edge : null,
            focusedBorder: hasEdge ? edge : null,
          ),
        ),
      ),
    );
  }
}

class _Prefix extends StatelessWidget {
  const _Prefix({required this.text});

  final String text;

  @override
  Widget build(BuildContext context) => Padding(
    padding: const EdgeInsets.all(1),
    child: DecoratedBox(
      decoration: BoxDecoration(
        color: context.colors.surfaceDim,
        borderRadius: const BorderRadius.horizontal(left: Radius.circular(9)),
      ),
      child: Padding(
        padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 11),
        child: Text(
          text,
          style: context.text.bodyLarge?.copyWith(
            color: context.colors.onSurfaceVariant,
          ),
        ),
      ),
    ),
  );
}

class PickerField extends StatelessWidget {
  const PickerField({
    required this.label,
    required this.value,
    required this.onPressed,
    this.hint,
    this.error,
    this.icon = Icons.expand_more,
    this.isMarked = false,
    super.key,
  });

  final String label;
  final String value;
  final VoidCallback? onPressed;
  final String? hint;
  final String? error;
  final IconData icon;
  final bool isMarked;

  @override
  Widget build(BuildContext context) {
    final hasEdge = error != null || isMarked;
    return FieldBlock(
      label: label,
      hint: hint,
      error: error,
      child: Semantics(
        button: true,
        label: label,
        value: value,
        excludeSemantics: true,
        onTap: onPressed,
        child: Material(
          color: context.colors.surface,
          shape: RoundedRectangleBorder(
            borderRadius: BorderRadius.circular(10),
            side: BorderSide(
              color: hasEdge ? context.colors.error : context.colors.outline,
              width: hasEdge ? 2 : 1,
            ),
          ),
          clipBehavior: Clip.antiAlias,
          child: InkWell(
            onTap: onPressed,
            child: ConstrainedBox(
              constraints: const BoxConstraints(minHeight: 48),
              child: Padding(
                padding: const EdgeInsets.symmetric(
                  horizontal: 12,
                  vertical: 10,
                ),
                child: Row(
                  children: [
                    Expanded(child: Text(value, style: context.text.bodyLarge)),
                    Icon(icon),
                  ],
                ),
              ),
            ),
          ),
        ),
      ),
    );
  }
}

class SwitchRow extends StatelessWidget {
  const SwitchRow({
    required this.label,
    required this.value,
    required this.onChanged,
    this.help,
    this.error,
    super.key,
  });

  final String label;
  final String? help;
  final String? error;
  final bool value;
  final ValueChanged<bool>? onChanged;

  @override
  Widget build(BuildContext context) {
    final onChanged = this.onChanged;
    return MergeSemantics(
      child: InkWell(
        onTap: onChanged == null ? null : () => onChanged(!value),
        child: ConstrainedBox(
          constraints: const BoxConstraints(minHeight: 56),
          child: Padding(
            padding: const EdgeInsets.symmetric(vertical: 8),
            child: Row(
              children: [
                Expanded(
                  child: Opacity(
                    opacity: onChanged == null ? 0.6 : 1,
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      mainAxisSize: MainAxisSize.min,
                      children: [
                        Text(label, style: context.text.titleMedium),
                        if (help case final String help)
                          Text(
                            help,
                            style: context.text.bodyMedium?.copyWith(
                              color: context.colors.onSurfaceVariant,
                            ),
                          ),
                        if (error case final String error) FieldError(error),
                      ],
                    ),
                  ),
                ),
                const SizedBox(width: 12),
                Switch(value: value, onChanged: onChanged),
              ],
            ),
          ),
        ),
      ),
    );
  }
}
