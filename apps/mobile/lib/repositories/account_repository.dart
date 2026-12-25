import 'dart:async';

import '../api/operation.dart';
import '../api/request.dart';
import '../api/transport.dart';
import '../document/hidden_characters.dart';
import '../document/json.dart';
import 'account_lease.dart';
import 'api_caller.dart';
import 'observable.dart';
import 'outcome.dart';

class AccountProfile {
  const AccountProfile({
    required this.id,
    required this.name,
    required this.email,
  });

  factory AccountProfile.fromJson(Json value) => AccountProfile(
    id: readString(value, 'id'),
    name: readOptionalString(value, 'name') ?? '',
    email: readOptionalString(value, 'email') ?? '',
  );

  final String id;
  final String name;
  final String email;
}

class SignedInDevice {
  const SignedInDevice({
    required this.id,
    required this.lastSeenAt,
    required this.userAgent,
    required this.isApp,
    required this.isCurrent,
  });

  factory SignedInDevice.fromJson(Json value) => SignedInDevice(
    id: readString(value, 'id'),
    lastSeenAt: readTime(value, 'lastSeenAt'),
    userAgent: readOptionalString(value, 'ua') ?? '',
    isApp: value['client'] == 'native',
    isCurrent: readBool(value, 'current'),
  );

  final String id;
  final DateTime lastSeenAt;
  final String userAgent;
  final bool isApp;
  final bool isCurrent;
}

class ConnectedAgent {
  const ConnectedAgent({
    required this.id,
    required this.name,
    required this.host,
    required this.scopes,
    required this.createdAt,
    required this.lastUsedAt,
    required this.isConnected,
  });

  factory ConnectedAgent.fromJson(Json value) => ConnectedAgent(
    id: readString(value, 'id'),
    name: withoutHiddenCharacters(readString(value, 'clientName')),
    host: switch (readOptionalString(value, 'clientHost')) {
      final String host => withoutHiddenCharacters(host),
      null => null,
    },
    scopes: readStrings(value, 'scopes'),
    createdAt: readTime(value, 'createdAt'),
    lastUsedAt: readOptionalTime(value, 'lastUsedAt'),
    isConnected: readBool(value, 'connected'),
  );

  final String id;
  final String name;
  final String? host;
  final List<String> scopes;
  final DateTime createdAt;
  final DateTime? lastUsedAt;
  final bool isConnected;
}

class AccountRepository extends Observable {
  AccountRepository(ApiTransport transport, this._scope)
    : _caller = ApiCaller(transport, _scope);

  final AccountScope _scope;
  final ApiCaller _caller;
  AccountProfile? _profile;

  AccountProfile? get profile => _profile;

  Future<Outcome<void>> loadProfile() async {
    final lease = _scope.current;
    final outcome = (await _caller.data(
      const ApiRequest(ApiOperation.getMe),
      (data) => AccountProfile.fromJson(asJson(data['user'], 'user')),
    )).within(lease);
    return outcome.map((profile) {
      _profile = profile;
      notify();
    });
  }

  Future<Outcome<List<SignedInDevice>>> devices() => _caller.list(
    const ApiRequest(ApiOperation.getSessions),
    SignedInDevice.fromJson,
  );

  Future<Outcome<void>> endDevice(String sessionId) => _caller.done(
    ApiRequest(
      ApiOperation.deleteSession,
      path: {'id': sessionId},
      timeout: writeTimeout,
    ),
  );

  Future<Outcome<void>> endAllDevices() => _caller.done(
    const ApiRequest(ApiOperation.deleteSessions, timeout: writeTimeout),
  );

  Future<Outcome<List<ConnectedAgent>>> agents() => _caller.data(
    const ApiRequest(ApiOperation.listAgentGrants),
    (data) => [
      for (final grant in asList(data['grants'], 'grants'))
        ConnectedAgent.fromJson(asJson(grant)),
    ],
  );

  Future<Outcome<void>> revokeAgent(String grantId) => _caller.done(
    ApiRequest(
      ApiOperation.revokeAgentGrant,
      path: {'grantId': grantId},
      timeout: writeTimeout,
    ),
  );

  Future<Outcome<void>> deleteAccount() => _caller.done(
    const ApiRequest(ApiOperation.deleteAccount, timeout: writeTimeout),
  );

  void clear() {
    _profile = null;
    notify();
  }
}
