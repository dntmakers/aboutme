import 'json.dart';

class YearMonth implements Comparable<YearMonth> {
  const YearMonth(this.year, [this.month]);

  factory YearMonth.fromJson(Json value) =>
      YearMonth(readInt(value, 'y'), value['m'] as int?);

  final int year;
  final int? month;

  bool get isValid =>
      year >= 1900 &&
      year <= 2100 &&
      (month == null || (month! >= 1 && month! <= 12));

  Json toJson() => {'y': year, if (month != null) 'm': month};

  @override
  int compareTo(YearMonth other) {
    if (year != other.year) return year.compareTo(other.year);
    if (month == null || other.month == null) return 0;
    return month!.compareTo(other.month!);
  }

  @override
  bool operator ==(Object other) =>
      other is YearMonth && other.year == year && other.month == month;

  @override
  int get hashCode => Object.hash(year, month);
}

enum DateRangeProblem { startMissing, endMissing, order }

class DateRangeDraft {
  const DateRangeDraft({this.start, this.end, this.present = false});

  factory DateRangeDraft.fromJson(Object? value) {
    if (value == null) return const DateRangeDraft();
    final range = asJson(value, 'date range');
    final end = range['end'];
    return DateRangeDraft(
      start: YearMonth.fromJson(asJson(range['start'], 'start')),
      end: end == null ? null : YearMonth.fromJson(asJson(end, 'end')),
      present: readBool(range, 'present'),
    );
  }

  final YearMonth? start;
  final YearMonth? end;
  final bool present;

  bool get isEmpty => start == null && end == null && !present;

  DateRangeProblem? get problem {
    if (isEmpty) return null;
    if (start == null || !start!.isValid) return DateRangeProblem.startMissing;
    if (present) return null;
    if (end == null || !end!.isValid) return DateRangeProblem.endMissing;
    return start!.compareTo(end!) > 0 ? DateRangeProblem.order : null;
  }

  Json toJson() => {
    'start': start!.toJson(),
    'end': present ? null : end!.toJson(),
    'present': present,
  };
}
