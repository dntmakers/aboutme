import 'package:intl/intl.dart';
import 'package:material_ui/material_ui.dart';

import '../../document/dates.dart';
import '../../l10n/generated/messages.dart';

const List<String> _vietnameseDays = ['T2', 'T3', 'T4', 'T5', 'T6', 'T7', 'CN'];

class Formats {
  Formats(this.messages) : _isVietnamese = messages.localeName == 'vi';

  factory Formats.of(BuildContext context) => Formats(Messages.of(context));

  final Messages messages;
  final bool _isVietnamese;

  String _date(String vietnamese, String english, DateTime value) => DateFormat(
    _isVietnamese ? vietnamese : english,
    messages.localeName,
  ).format(value);

  String number(int value) =>
      NumberFormat.decimalPattern(messages.localeName).format(value);

  String time(DateTime instant, {DateTime? now}) {
    final local = instant.toLocal();
    final isThisYear = local.year == (now ?? DateTime.now()).toLocal().year;
    return isThisYear
        ? _date("HH:mm, d 'thg' M", 'MMM d, h:mm a', local)
        : _date("HH:mm, d 'thg' M, y", 'MMM d, y, h:mm a', local);
  }

  String relative(DateTime instant, {DateTime? now}) {
    final passed = (now ?? DateTime.now()).difference(instant);
    if (passed.inMinutes < 1) return messages.listRelativeTimeJustNow;
    if (passed.inHours < 1) {
      return messages.listRelativeTimeMinutes(passed.inMinutes);
    }
    if (passed.inDays < 1) {
      return messages.listRelativeTimeHours(passed.inHours);
    }
    if (passed.inDays < 7) return messages.listRelativeTimeDays(passed.inDays);
    final day = instant.toLocal();
    return messages.listRelativeTimeDate(
      '${day.day}',
      _isVietnamese ? '${day.month}' : DateFormat('MMM', 'en').format(day),
      '${day.year}',
    );
  }

  String day(DateTime date) => _date("d 'thg' M", 'MMM d', date);

  String fullDay(DateTime date) => _date("d 'thg' M, y", 'MMM d, y', date);

  String month(DateTime month) => _date("'tháng' M 'năm' y", 'MMM y', month);

  String yearMonth(YearMonth? value) {
    if (value == null) return '';
    final number = value.month;
    if (number == null) return '${value.year}';
    return month(DateTime.utc(value.year, number));
  }

  String monthName(int number) =>
      _date("'Tháng' M", 'MMMM', DateTime.utc(2000, number));

  String trackMonth(String date) =>
      _date("'Tháng' M, y", 'MMMM y', DateTime.parse('${date}T00:00:00Z'));

  String trackDay(String date) {
    final day = DateTime.parse('${date}T00:00:00Z');
    return _isVietnamese
        ? '${DateFormat('dd/MM').format(day)} · '
              '${_vietnameseDays[day.weekday - 1]}'
        : DateFormat("MMM d '·' EEE", 'en').format(day);
  }

  String trackDate(String date) {
    final day = DateTime.parse('${date}T00:00:00Z');
    return _date('dd/MM/y', 'MMM d, y', day);
  }

  String languageName(String tag) => switch (tag) {
    'vi' => 'Tiếng Việt',
    'en' => 'English',
    _ => tag,
  };
}
