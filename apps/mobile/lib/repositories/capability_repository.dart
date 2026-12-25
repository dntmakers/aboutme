import '../api/client_info.dart';
import '../api/operation.dart';
import '../api/request.dart';
import '../api/transport.dart';
import '../document/json.dart';
import 'api_caller.dart';
import 'observable.dart';
import 'outcome.dart';

class Capabilities {
  const Capabilities({
    this.changeReview = false,
    this.agentAccess = false,
    this.signInToView = false,
    this.githubEvidence = false,
    this.tracks = false,
    this.offersApp = false,
    this.minimumBuild,
  });

  factory Capabilities.fromJson(Json value, AppPlatform platform) {
    bool has(String key) => value[key] == true;
    final app = value['nativeApp'];
    int? minimum;
    if (app case {'minimumBuild': final Map<String, Object?> builds}) {
      if (builds[platform.name] case final int build) minimum = build;
    }
    return Capabilities(
      changeReview: has('changeReview'),
      agentAccess: has('agentAccess'),
      signInToView: has('signInToView'),
      githubEvidence: has('githubEvidence'),
      tracks: has('tracks'),
      offersApp: app is Map,
      minimumBuild: minimum,
    );
  }

  final bool changeReview;
  final bool agentAccess;
  final bool signInToView;
  final bool githubEvidence;
  final bool tracks;
  final bool offersApp;
  final int? minimumBuild;
}

class CapabilityRepository extends Observable {
  CapabilityRepository(ApiTransport transport)
    : _caller = ApiCaller.public(transport),
      _info = transport.info;

  final ApiCaller _caller;
  final ClientInfo _info;

  Capabilities _current = const Capabilities();
  bool _isKnown = false;

  Capabilities get current => _current;

  bool get isKnown => _isKnown;

  bool get needsUpdate => (_current.minimumBuild ?? 0) > _info.build;

  Future<Outcome<void>> load() async {
    final outcome = await _caller.data(
      const ApiRequest(ApiOperation.getCapabilities),
      (data) => Capabilities.fromJson(data, _info.platform),
    );
    return outcome.map((capabilities) {
      _current = capabilities;
      _isKnown = true;
      notify();
    });
  }
}
