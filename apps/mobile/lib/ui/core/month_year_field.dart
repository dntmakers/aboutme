import 'dart:async';

import 'package:flutter/services.dart';
import 'package:material_ui/material_ui.dart';
import 'package:provider/provider.dart';

import '../../document/dates.dart';
import '../../l10n/generated/messages.dart';
import 'app_state.dart';
import 'buttons.dart';
import 'choices.dart';
import 'colors.dart';
import 'fields.dart';
import 'formats.dart';
import 'held_inputs.dart';
import 'sheets.dart';

class MonthYearField extends StatelessWidget {
  const MonthYearField({
    required this.label,
    required this.value,
    required this.onChanged,
    this.hint,
    this.error,
    this.isMarked = false,
    super.key,
  });

  final String label;
  final YearMonth? value;
  final ValueChanged<YearMonth?>? onChanged;
  final String? hint;
  final String? error;
  final bool isMarked;

  @override
  Widget build(BuildContext context) {
    final onChanged = this.onChanged;
    final shown = Formats.of(context).yearMonth(value);
    return PickerField(
      label: label,
      value: shown.isEmpty ? Messages.of(context).fieldsLevelsUnset : shown,
      icon: Icons.calendar_month_outlined,
      hint: hint,
      error: error,
      isMarked: isMarked,
      onPressed: onChanged == null
          ? null
          : () => unawaited(_choose(context, onChanged)),
    );
  }

  Future<void> _choose(
    BuildContext context,
    ValueChanged<YearMonth?> onChanged,
  ) async {
    final chosen = await showAppSheet<({YearMonth? value})>(
      context,
      title: label,
      builder: (_) => _MonthYearSheet(value: value),
    );
    if (chosen != null) onChanged(chosen.value);
  }
}

class _MonthYearSheet extends StatefulWidget {
  const _MonthYearSheet({required this.value});

  final YearMonth? value;

  @override
  State<_MonthYearSheet> createState() => _MonthYearSheetState();
}

class _MonthYearSheetState extends State<_MonthYearSheet> {
  late final TextEditingController _year = TextEditingController(
    text: '${widget.value?.year ?? DateTime.now().year}',
  );
  late int? _month = widget.value?.month;
  bool _isInvalid = false;

  @override
  void dispose() {
    _year.dispose();
    super.dispose();
  }

  void _save() {
    final year = int.tryParse(_year.text.trim());
    final value = year == null ? null : YearMonth(year, _month);
    if (value == null || !value.isValid) {
      setState(() => _isInvalid = true);
      return;
    }
    Navigator.of(context).pop((value: value));
  }

  @override
  Widget build(BuildContext context) {
    final messages = Messages.of(context);
    final formats = Formats.of(context);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        FieldBlock(
          label: messages.fieldsDatesYear,
          error: _isInvalid ? messages.fieldsDatesInvalidYearMonth : null,
          child: Semantics(
            label: messages.fieldsDatesYear,
            child: TextField(
              controller: _year,
              keyboardType: TextInputType.number,
              textInputAction: TextInputAction.done,
              style: context.text.bodyLarge,
              inputFormatters: [
                FilteringTextInputFormatter.digitsOnly,
                LengthLimitingTextInputFormatter(4),
              ],
            ),
          ),
        ),
        Text(messages.fieldsDatesMonth, style: context.text.labelMedium),
        const SizedBox(height: 6),
        ChoicePills<int?>(
          choices: [
            Choice(null, messages.fieldsLevelsUnset),
            for (var month = 1; month <= 12; month += 1)
              Choice(month, formats.monthName(month)),
          ],
          selected: _month,
          onSelected: (month) => setState(() => _month = month),
        ),
        const SizedBox(height: 16),
        ButtonGroup(
          children: [
            AppButton(label: messages.commonDone, onPressed: _save),
            if (widget.value != null)
              AppButton(
                label: messages.fieldsDatesRemove,
                kind: ButtonKind.outline,
                onPressed: () => Navigator.of(context).pop((value: null)),
              ),
          ],
        ),
      ],
    );
  }
}

class DateRangeField extends StatefulWidget {
  const DateRangeField({
    required this.value,
    required this.onCommit,
    this.isMarked = false,
    this.error,
    this.holdAs,
    super.key,
  });

  final DateRangeDraft value;
  final ValueChanged<DateRangeDraft> onCommit;
  final bool isMarked;
  final String? error;
  final String? holdAs;

  @override
  State<DateRangeField> createState() => _DateRangeFieldState();
}

class _DateRangeFieldState extends State<DateRangeField> {
  late final HeldInputs? _kept = context.read<AppState?>()?.held;
  late DateRangeDraft _draft =
      _kept?.read<DateRangeDraft>(widget.holdAs) ?? widget.value;
  late bool _isHeld = _draft.problem != null;
  late bool _wasLeft = _isHeld;

  @override
  void didUpdateWidget(DateRangeField old) {
    super.didUpdateWidget(old);
    if (!_isHeld) _draft = widget.value;
  }

  void _set(DateRangeDraft draft) {
    setState(() {
      _draft = draft;
      _isHeld = draft.problem != null;
      _wasLeft = false;
    });
    if (draft.problem == null) {
      _kept?.release(widget.holdAs);
      widget.onCommit(draft);
    } else {
      _kept?.hold(widget.holdAs, draft);
    }
  }

  void _leave() {
    final isShown = ModalRoute.isCurrentOf(context) ?? true;
    if (_isHeld && !_wasLeft && isShown) setState(() => _wasLeft = true);
  }

  @override
  Widget build(BuildContext context) {
    final messages = Messages.of(context);
    final problem = _draft.problem;
    final startNote = problem == DateRangeProblem.startMissing
        ? messages.fieldsDatesInvalidStart
        : null;
    final endNote = problem == DateRangeProblem.endMissing
        ? messages.fieldsDatesMissingEnd
        : null;
    return TapRegion(
      onTapOutside: (_) => _leave(),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          MonthYearField(
            label: messages.fieldsDatesStartDate,
            value: _draft.start,
            isMarked: widget.isMarked,
            hint: _wasLeft ? null : startNote,
            error: problem == DateRangeProblem.order
                ? messages.fieldsDatesOrder
                : _wasLeft
                ? startNote
                : null,
            onChanged: (start) => _set(
              DateRangeDraft(
                start: start,
                end: _draft.end,
                present: _draft.present,
              ),
            ),
          ),
          if (!_draft.present)
            MonthYearField(
              label: messages.fieldsDatesEndDate,
              value: _draft.end,
              isMarked: widget.isMarked,
              hint: _wasLeft ? null : endNote,
              error: _wasLeft ? endNote : null,
              onChanged: (end) =>
                  _set(DateRangeDraft(start: _draft.start, end: end)),
            ),
          SwitchRow(
            label: messages.fieldsDatesPresent,
            value: _draft.present,
            onChanged: (present) => _set(
              DateRangeDraft(
                start: _draft.start,
                end: present ? null : _draft.end,
                present: present,
              ),
            ),
          ),
          if (widget.error case final String error) FieldError(error),
          const SizedBox(height: 16),
        ],
      ),
    );
  }
}
