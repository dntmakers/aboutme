import 'dart:io';

Future<void> diskTurn(Directory root) async {
  final probe = File('${root.path}-probe');
  await probe.writeAsString('1', flush: true);
  await probe.delete();
}
