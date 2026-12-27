import 'package:aboutme/api/client_info.dart';
import 'package:aboutme/api/operation.dart';
import 'package:aboutme/api/request.dart';
import 'package:aboutme/api/transport.dart';
import 'package:aboutme/session/native_auth.dart';
import 'package:aboutme/session/session_manager.dart';

import 'fake_server.dart';
import 'memory.dart';
import 'operations.dart';

class TestSession {
  final FakeServer server = FakeServer();
  final MemoryVault vault = MemoryVault();
  final MemoryMarker marker = MemoryMarker();
  late final FakeBrowser browser = FakeBrowser(server);
  late final ApiTransport transport = ApiTransport(
    endpoint: ServerEndpoint('https://aboutme.vn'),
    info: const ClientInfo(
      version: '0.1.0',
      build: 1,
      platform: AppPlatform.android,
      systemVersion: 'Android 15',
    ),
    operations: testOperations,
    schemaVersion: 6,
    client: server,
  );
  DateTime now = DateTime.now();
  late SessionManager manager = newManager();

  SessionManager newManager() => SessionManager(
    vault: vault,
    marker: marker,
    auth: NativeAuth(
      transport: transport,
      browser: browser,
      redirect: Uri.parse('https://aboutme.vn/oauth/native/callback'),
      now: () => now,
    ),
    transport: transport,
    now: () => now,
  );

  Future<void> signIn() => manager.signIn(language: 'vi');

  void expire() => now = now.add(const Duration(minutes: 15));

  Future<int> statusOf([ApiOperation operation = ApiOperation.getMe]) async =>
      (await transport.send(ApiRequest(operation))).status;
}
