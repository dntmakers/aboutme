enum AppPlatform { ios, android }

class ClientInfo {
  const ClientInfo({
    required this.version,
    required this.build,
    required this.platform,
    required this.systemVersion,
  });

  final String version;
  final int build;
  final AppPlatform platform;
  final String systemVersion;

  String get userAgent =>
      'aboutme-app/$version ($build; ${platform.name}; $systemVersion)';
}

class ServerEndpoint {
  ServerEndpoint(String origin) : origin = Uri.parse(origin) {
    final uri = this.origin;
    final isLoopback = uri.host == 'localhost' || uri.host == '127.0.0.1';
    final isPlain = uri.path.isEmpty && !uri.hasQuery && uri.userInfo.isEmpty;
    if (!isPlain || (uri.scheme != 'https' && !isLoopback)) {
      throw ArgumentError('the server origin must be a plain https origin');
    }
  }

  final Uri origin;

  Uri api(String path, [Map<String, String> query = const {}]) =>
      origin.replace(
        path: '/api/v1$path',
        queryParameters: query.isEmpty ? null : query,
      );

  Uri web(String path) => origin.resolve(path);

  String publicLink(String slug) => '${origin.host}/$slug';
}
