import 'dart:async';

import '../api/transport.dart';
import 'observable.dart';

class ConnectionRepository extends Observable {
  ConnectionRepository(ApiTransport transport) {
    _subscription = transport.reached.listen(_changed);
  }

  late final StreamSubscription<bool> _subscription;
  bool _isOffline = false;

  bool get isOffline => _isOffline;

  void _changed(bool reached) {
    if (_isOffline == !reached) return;
    _isOffline = !reached;
    notify();
  }

  Future<void> close() => _subscription.cancel();
}
