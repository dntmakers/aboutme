import 'package:flutter/services.dart';
import 'package:material_ui/material_ui.dart';
import 'package:provider/provider.dart';

import '../../document/fields.dart';
import '../../l10n/generated/messages.dart';
import 'app_state.dart';
import 'colors.dart';
import 'held_inputs.dart';
import 'large_text.dart';

void focusField(FocusNode field) {
  WidgetsBinding.instance
    ..addPostFrameCallback((_) {
      if (field.context != null) field.requestFocus();
    })
    ..ensureVisualUpdate();
}

class FieldBlock extends StatelessWidget {
  const FieldBlock({
    required this.label,
    required this.child,
    this.above,
    this.hint,
    this.error,
    super.key,
  });

  final String label;
  final Widget child;
  final String? above;
  final String? hint;
  final String? error;

  @override
  Widget build(BuildContext context) => Padding(
    padding: const EdgeInsets.only(bottom: 16),
    child: Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        ExcludeSemantics(child: Text(label, style: context.text.labelMedium)),
        if (above case final String above)
          Text(
            above,
            style: context.text.bodyLarge?.copyWith(
              color: context.colors.onSurfaceVariant,
            ),
          ),
        const SizedBox(height: 6),
        KeyedSubtree(key: const ValueKey('control'), child: child),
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
    this.onCommit,
    this.onChanged,
    this.check,
    this.normalize,
    this.holdAs,
    this.isCorrected = true,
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
  final bool Function(String value)? onCommit;
  final ValueChanged<String>? onChanged;
  final String? Function(String value)? check;
  final String Function(String value)? normalize;
  final String? holdAs;
  final bool isCorrected;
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
  late final HeldInputs? _held = context.read<AppState?>()?.held;
  late final TextEditingController _text = TextEditingController(
    text: _held?.read<String>(widget.holdAs) ?? widget.value,
  );
  FocusNode? _own;
  late String _committed = widget.value;
  late final AppLifecycleListener _lifecycle;
  bool _isRefused = false;
  bool _isFull = false;
  bool _isLeaving = false;

  FocusNode get _focus => widget.focusNode ?? (_own ??= FocusNode());

  bool get _isTooLong {
    final limit = widget.maxLength;
    return limit != null && codePoints(_text.text.trim()) > limit;
  }

  @override
  void initState() {
    super.initState();
    _isRefused = _text.text != widget.value;
    _focus.addListener(_focusChanged);
    _lifecycle = AppLifecycleListener(onInactive: _commit);
  }

  @override
  void didUpdateWidget(CommitField old) {
    super.didUpdateWidget(old);
    if (_focus.hasFocus) return;
    final isReplaced =
        widget.onCommit == null &&
        widget.value != old.value &&
        widget.value != _value;
    if (_isRefused && !isReplaced) return;
    _isRefused = false;
    if (widget.value != _text.text) _text.text = widget.value;
    _committed = widget.value;
  }

  void _focusChanged() {
    if (_focus.hasFocus) {
      if (!_isRefused) _committed = widget.value;
    } else {
      _commit();
    }
  }

  String get _value => widget.normalize?.call(_text.text) ?? _text.text;

  void _commit() {
    final value = _value;
    if (value == _committed && !_isRefused) {
      _held?.release(widget.holdAs);
      return _show(value);
    }
    final isValid = !_isTooLong && widget.check?.call(value) == null;
    final isTaken = isValid && (widget.onCommit?.call(value) ?? true);
    _isFull = isValid && !isTaken;
    _isRefused = !isTaken;
    if (isTaken) {
      _committed = value;
      _held?.release(widget.holdAs);
      if (widget.onCommit == null && value != _text.text) {
        widget.onChanged?.call(value);
      }
      _show(value);
    } else {
      _held?.hold(widget.holdAs, _text.text);
    }
    if (!_isLeaving) setState(() {});
  }

  void _show(String value) {
    if (_isLeaving || _focus.hasFocus || value == _text.text) return;
    _text.text = value;
  }

  void _typed(String value) {
    setState(() {
      if (widget.check?.call(_value) == null) _isRefused = false;
      _isFull = false;
    });
    widget.onChanged?.call(value);
  }

  String? _problem(Messages messages) {
    final limit = widget.maxLength;
    if (limit != null && _isTooLong) {
      return messages.projectsErrorsTooLong(limit);
    }
    if (_isFull) return messages.resumeJournalFull;
    return _isRefused ? widget.check?.call(_value) : null;
  }

  @override
  void deactivate() {
    _isLeaving = true;
    _commit();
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
    _focus.removeListener(_focusChanged);
    _own?.dispose();
    _text.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final messages = Messages.of(context);
    final error = _problem(messages) ?? widget.error;
    final hasEdge = error != null || widget.isMarked;
    final edge = OutlineInputBorder(
      borderRadius: BorderRadius.circular(10),
      borderSide: BorderSide(color: context.colors.error, width: 2),
    );
    final isLong = widget.maxLines != 1;
    final prefix = widget.prefix;
    final isPrefixAbove = prefix != null && hasLargeText(context);
    return FieldBlock(
      label: widget.label,
      above: isPrefixAbove ? prefix : null,
      hint: widget.hint,
      error: error,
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
          autocorrect:
              widget.isCorrected && widget.keyboardType != TextInputType.url,
          inputFormatters: widget.formatters,
          style: context.text.bodyLarge,
          scrollPadding: const EdgeInsets.all(48),
          onChanged: _typed,
          onSubmitted: isLong ? null : (_) => _commit(),
          decoration: InputDecoration(
            hintText: widget.placeholder,
            prefixIcon: prefix == null || isPrefixAbove
                ? null
                : _Prefix(text: prefix),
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
