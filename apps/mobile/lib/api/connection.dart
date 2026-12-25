import 'dart:io';
import 'dart:typed_data';

import 'package:http/http.dart' as http;
import 'package:http/io_client.dart';

const Duration _connectTimeout = Duration(seconds: 15);
const int _darwinLinger = 0x80;
const int _linuxLinger = 13;

http.Client openClient() => IOClient(
  HttpClient()
    ..connectionTimeout = _connectTimeout
    ..connectionFactory = _connect,
);

Future<ConnectionTask<Socket>> _connect(
  Uri address,
  String? proxyHost,
  int? proxyPort,
) async {
  final ConnectionTask<Socket> task;
  if (proxyHost != null) {
    task = await Socket.startConnect(proxyHost, proxyPort!);
  } else if (address.isScheme('https')) {
    task = await SecureSocket.startConnect(address.host, address.port);
  } else {
    task = await Socket.startConnect(address.host, address.port);
  }
  return ConnectionTask.fromSocket(
    task.socket.then(_dropUnsentOnClose),
    task.cancel,
  );
}

// A close otherwise leaves unsent bytes for the system to deliver later: https://man7.org/linux/man-pages/man7/socket.7.html (SO_LINGER)
Socket _dropUnsentOnClose(Socket socket) {
  try {
    socket.setRawOption(
      RawSocketOption(
        RawSocketOption.levelSocket,
        Platform.isIOS || Platform.isMacOS ? _darwinLinger : _linuxLinger,
        Uint8List.sublistView(Int32List.fromList([1, 0])),
      ),
    );
  } on SocketException {
    return socket;
  }
  return socket;
}
