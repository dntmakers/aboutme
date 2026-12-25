import 'dart:convert';

import 'request.dart';

const Duration _longestWait = Duration(hours: 1);

class ApiIssue {
  const ApiIssue({required this.path, required this.code});

  final String path;
  final String code;
}

class ApiFailure {
  const ApiFailure({
    required this.status,
    required this.code,
    this.details = const {},
    this.retryAfter,
  });

  factory ApiFailure.of(ApiResponse response) {
    var code = 'unexpected';
    var details = const <String, Object?>{};
    try {
      final body = jsonDecode(utf8.decode(response.bytes));
      if (body case {'error': final Map<String, Object?> error}) {
        if (error['code'] case final String known) code = known;
        if (error['details'] case final Map<String, Object?> known) {
          details = known;
        }
      }
    } on FormatException {
      code = 'unexpected';
    }
    return ApiFailure(
      status: response.status,
      code: code,
      details: details,
      retryAfter: retryAfterOf(response.headers),
    );
  }

  final int status;
  final String code;
  final Map<String, Object?> details;
  final Duration? retryAfter;

  List<ApiIssue> get issues => [
    if (details['issues'] case final List<Object?> issues)
      for (final issue in issues)
        if (issue case {'path': final String path, 'code': final String code})
          ApiIssue(path: path, code: code),
  ];

  bool get isBusy => status == 429 || status == 503;
}

Duration? retryAfterOf(Map<String, String> headers) {
  final seconds = int.tryParse(headers['retry-after']?.trim() ?? '');
  if (seconds == null || seconds < 0) return null;
  final wait = Duration(seconds: seconds);
  return wait > _longestWait ? _longestWait : wait;
}
