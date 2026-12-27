import 'dart:io';

import 'atomic_file.dart';

final RegExp _shared = RegExp(r'^share_plus$');
final RegExp _picked = RegExp(
  r'^(image_picker.*|scaled_.*|[0-9a-f]{8}(-[0-9a-f]{4}){3}-[0-9a-f]{12})$',
);

Future<void> removePickedCopies(Iterable<Directory> places) =>
    _remove(places, [_picked]);

Future<void> removeTransientCopies(Iterable<Directory> places) =>
    _remove(places, [_shared, _picked]);

Future<void> _remove(Iterable<Directory> places, List<RegExp> names) async {
  for (final place in places) {
    if (!place.existsSync()) continue;
    await for (final entity in place.list(followLinks: false)) {
      final name = entity.path.split('/').last;
      if (names.any((pattern) => pattern.hasMatch(name))) {
        await removeIfPresent(entity);
      }
    }
  }
}
