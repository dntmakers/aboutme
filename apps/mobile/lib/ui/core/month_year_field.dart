import 'dart:async';

import 'package:flutter/services.dart';
import 'package:material_ui/material_ui.dart';

import '../../document/dates.dart';
import '../../l10n/generated/messages.dart';
import 'buttons.dart';
import 'choices.dart';
import 'colors.dart';
import 'fields.dart';
import 'formats.dart';
import 'sheets.dart';

class MonthYearField extends StatelessWidget {
  const MonthYearField({
    required this.label,
    required this.value,
    required this.onChanged,
    this.error,
    this.isMarked = false,
    super.key,
  });

  final String label;
  final YearMonth? value;
  final ValueChanged<YearMonth?>? onChanged;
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
    super.key,
  });

  final DateRangeDraft value;
  final ValueChanged<DateRangeDraft> onCommit;
  final bool isMarked;
  final String? error;

  @override
  State<DateRangeField> createState() => _DateRangeFieldState();
}

class _DateRangeFieldState extends State<DateRangeField> {
  late DateRangeDraft _draft = widget.value;
  bool _isHeld = false;

  @override
  void didUpdateWidget(DateRangeField old) {
    super.didUpdateWidget(old);
    if (!_isHeld) _draft = widget.value;
  }

  void _set(DateRangeDraft draft) {
    setState(() {
      _draft = draft;
      _isHeld = draft.problem != null;
    });
    if (draft.problem == null) widget.onCommit(draft);
  }

  @override
  Widget build(BuildContext context) {
    final messages = Messages.of(context);
    final problem = _draft.problem;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        MonthYearField(
          label: messages.fieldsDatesStartDate,
          value: _draft.start,
          isMarked: widget.isMarked,
          error: switch (problem) {
            DateRangeProblem.startMissing => messages.fieldsDatesInvalidStart,
            DateRangeProblem.order => messages.fieldsDatesOrder,
            _ => null,
          },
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
            error: problem == DateRangeProblem.endMissing
                ? messages.fieldsDatesMissingEnd
                : null,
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
    );
  }
}
