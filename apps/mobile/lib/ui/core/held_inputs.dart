class HeldInputs {
  final Map<String, Object> _values = {};

  T? read<T extends Object>(String? key) => switch (_values[key]) {
    final T value => value,
    _ => null,
  };

  void hold(String? key, Object value) {
    if (key != null) _values[key] = value;
  }

  void release(String? key) => _values.remove(key);

  void clear() => _values.clear();
}
