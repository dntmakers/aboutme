part of 'resume_queue.dart';

class _JournalWriter {
  _JournalWriter({
    required this.store,
    required this.record,
    required this.accountId,
    required this.onDisk,
    required this.onChange,
  });

  final JournalStore store;
  final ResumeRecord record;
  final String accountId;
  final void Function() onChange;
  bool onDisk;
  bool failed = false;
  int _wanted = 0;
  int _stored = 0;
  Future<void>? _writer;
  bool _isClosing = false;
  bool _isClosed = false;

  bool get isBehind => _stored < _wanted;

  void request() {
    if (_isClosing) return;
    _wanted += 1;
    _writer ??= _write();
  }

  Future<bool> settled() async {
    while (isBehind && !_isClosed) {
      await (_writer ??= _write());
      if (failed) return false;
    }
    return !isBehind;
  }

  Future<void> close() async {
    _isClosing = true;
    await settled();
    _isClosed = true;
  }

  Future<void> _write() async {
    await null;
    try {
      while (isBehind) {
        final version = _wanted;
        if (record.hasWork) {
          await store.write(
            record.accepted.metadata.id,
            StoredJournal.encode(accountId, record),
          );
          onDisk = true;
        } else if (onDisk) {
          await store.remove(record.accepted.metadata.id);
          onDisk = false;
        }
        _stored = version;
        failed = false;
      }
    } on Object {
      failed = true;
    } finally {
      _writer = null;
      onChange();
    }
  }
}
