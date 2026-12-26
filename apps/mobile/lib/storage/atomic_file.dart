import 'dart:io';

File unfinished(File target) => File('${target.path}.tmp');

Future<void> writeAtomically(File target, List<int> bytes) async {
  await target.parent.create(recursive: true);
  final temporary = unfinished(target);
  final output = await temporary.open(mode: FileMode.write);
  try {
    await output.writeFrom(bytes);
    await output.flush();
  } finally {
    await output.close();
  }
  await temporary.rename(target.path);
}

Future<void> removeIfPresent(FileSystemEntity entity) async {
  try {
    await entity.delete(recursive: true);
  } on PathNotFoundException {
    return;
  }
}
