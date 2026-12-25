import 'dart:async';

const int _speed = 500;

Future<T> hurried<T>(Future<T> Function() body) => runZoned(
  body,
  zoneSpecification: ZoneSpecification(
    createTimer: (self, parent, zone, duration, action) =>
        parent.createTimer(zone, duration ~/ _speed, action),
  ),
);
