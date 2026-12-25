import 'dart:convert';

const int _maxFrameLength = 16 * 1024;

class ServerEvent {
  const ServerEvent(this.name, this.data);

  final String name;
  final String data;
}

Stream<ServerEvent> parseServerEvents(Stream<List<int>> bytes) async* {
  var name = 'message';
  var data = <String>[];
  var length = 0;
  final lines = bytes
      .cast<List<int>>()
      .transform(utf8.decoder)
      .transform(const LineSplitter());
  await for (final line in lines) {
    if (line.isEmpty) {
      if (data.isNotEmpty) yield ServerEvent(name, data.join('\n'));
      name = 'message';
      data = [];
      length = 0;
      continue;
    }
    length += line.length;
    if (length > _maxFrameLength) {
      throw const FormatException('event frame is too long');
    }
    if (line.startsWith(':')) continue;
    final colon = line.indexOf(':');
    final field = colon < 0 ? line : line.substring(0, colon);
    var value = colon < 0 ? '' : line.substring(colon + 1);
    if (value.startsWith(' ')) value = value.substring(1);
    if (field == 'event') name = value;
    if (field == 'data') data.add(value);
  }
}
