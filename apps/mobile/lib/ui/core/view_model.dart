import 'package:flutter/foundation.dart';

import '../../repositories/observable.dart';

abstract class ViewModel extends ChangeNotifier {
  final List<Observable> _sources = [];
  bool _isDisposed = false;

  bool get isDisposed => _isDisposed;

  void watch(Observable source) {
    _sources.add(source);
    source.addListener(onSourceChanged);
  }

  void onSourceChanged() => changed();

  void changed() {
    if (!_isDisposed) notifyListeners();
  }

  @override
  void dispose() {
    _isDisposed = true;
    for (final source in _sources) {
      source.removeListener(onSourceChanged);
    }
    super.dispose();
  }
}
