import '../api/operation.dart';
import '../api/request.dart';
import '../api/transport.dart';
import '../document/json.dart';
import 'account_lease.dart';
import 'api_caller.dart';
import 'outcome.dart';

class ViewDay {
  const ViewDay({
    required this.date,
    required this.real,
    required this.bot,
    required this.datacenter,
    required this.anomaly,
    required this.invalid,
    required this.crawler,
  });

  factory ViewDay.fromJson(Json value) => ViewDay(
    date: DateTime.parse('${readString(value, 'date')}T00:00:00Z'),
    real: readInt(value, 'real'),
    bot: readInt(value, 'bot'),
    datacenter: readInt(value, 'datacenter'),
    anomaly: readInt(value, 'anomaly'),
    invalid: readInt(value, 'invalid'),
    crawler: readInt(value, 'crawler'),
  );

  final DateTime date;
  final int real;
  final int bot;
  final int datacenter;
  final int anomaly;
  final int invalid;
  final int crawler;

  int get filtered => bot + datacenter + anomaly + invalid + crawler;
}

class ViewMonth {
  const ViewMonth({
    required this.month,
    required this.real,
    required this.filtered,
  });

  factory ViewMonth.fromJson(Json value) => ViewMonth(
    month: DateTime.parse('${readString(value, 'month')}-01T00:00:00Z'),
    real: readInt(value, 'real'),
    filtered: readInt(value, 'filtered'),
  );

  final DateTime month;
  final int real;
  final int filtered;
}

class LinkPreview {
  const LinkPreview({required this.platform, required this.fetches});

  factory LinkPreview.fromJson(Json value) => LinkPreview(
    platform: readString(value, 'platform'),
    fetches: readInt(value, 'fetches'),
  );

  final String platform;
  final int fetches;
}

class ViewCounts {
  const ViewCounts({
    required this.live,
    required this.today,
    required this.days,
    required this.months,
    required this.previews,
  });

  factory ViewCounts.fromJson(Json value) => ViewCounts(
    live: readBool(value, 'live'),
    today: DateTime.parse('${readString(value, 'today')}T00:00:00Z'),
    days: _items(value['days'], ViewDay.fromJson),
    months: _items(value['months'], ViewMonth.fromJson),
    previews: _items(value['previews'], LinkPreview.fromJson),
  );

  final bool live;
  final DateTime today;
  final List<ViewDay> days;
  final List<ViewMonth> months;
  final List<LinkPreview> previews;

  int realSince(int dayCount) {
    final first = today.subtract(Duration(days: dayCount - 1));
    return days
        .where((day) => !day.date.isBefore(first))
        .fold(0, (sum, day) => sum + day.real);
  }
}

List<T> _items<T>(Object? value, T Function(Json item) read) => [
  for (final item in asList(value)) read(asJson(item)),
];

class ViewsRepository {
  ViewsRepository(ApiTransport transport, AccountScope scope)
    : _caller = ApiCaller(transport, scope);

  final ApiCaller _caller;

  Future<Outcome<ViewCounts>> read(String resumeId) => _caller.data(
    ApiRequest(ApiOperation.getResumeViewCounts, path: {'id': resumeId}),
    ViewCounts.fromJson,
  );
}
