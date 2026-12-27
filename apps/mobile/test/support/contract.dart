import 'dart:convert';

import 'package:aboutme/api/generated/auth.dart' as auth;
import 'package:aboutme/api/generated/operations.dart';
import 'package:aboutme/api/generated/projects.dart' as projects;
import 'package:aboutme/api/generated/resumes.dart' as resumes;
import 'package:aboutme/api/generated/tracks.dart' as tracks;
import 'package:aboutme/api/transport.dart';

final Map<String, Object? Function(Object? json)> requestShapes = {
  'acceptProjectProposal': (json) =>
      projects.ProjectProposalDecision.fromJson(json).toJson(),
  'acceptResumeProposal': (json) =>
      resumes.ResumeProposalDecision.fromJson(json).toJson(),
  'createProject': (json) =>
      projects.CreateProjectRequest.fromJson(json).toJson(),
  'createResume': (json) => resumes.CreateResumeRequest.fromJson(json).toJson(),
  'createTrackEntry': (json) =>
      tracks.TrackEntryContent.fromJson(json).toJson(),
  'exchangeNativeCode': (json) =>
      auth.NativeCodeRequest.fromJson(json).toJson(),
  'linkResumeProject': (json) =>
      resumes.ProjectLinkRequest.fromJson(json).toJson(),
  'publishResume': (json) =>
      resumes.PublishResumeRequest.fromJson(json).toJson(),
  'reauthNativeSession': (json) =>
      auth.NativeCodeRequest.fromJson(json).toJson(),
  'refreshNativeSession': (json) =>
      auth.NativeRefreshRequest.fromJson(json).toJson(),
  'rejectProjectProposal': (json) =>
      projects.ProjectProposalDecision.fromJson(json).toJson(),
  'rejectResumeProposal': (json) =>
      resumes.ResumeProposalDecision.fromJson(json).toJson(),
  'replaceProject': (json) =>
      projects.ReplaceProjectRequest.fromJson(json).toJson(),
  'replaceTrackEntry': (json) =>
      tracks.TrackEntryContent.fromJson(json).toJson(),
  'updateResumeMetadata': (json) =>
      resumes.UpdateResumeMetadataRequest.fromJson(json).toJson(),
  'updateResumePersonalDetails': (json) =>
      resumes.PersonalDetailsPatch.fromJson(json).toJson(),
  'updateResumePhotoCrop': (json) =>
      resumes.PhotoCropPatch.fromJson(json).toJson(),
  'updateResumeSection': (json) => resumes.SectionPatch.fromJson(json).toJson(),
  'updateResumeStructure': (json) =>
      resumes.UpdateResumeStructureRequest.fromJson(json).toJson(),
  'upsertResumeEntry': (json) => resumes.EntryUpsert.fromJson(json).toJson(),
};

final Map<String, Operation<Object?, Object?>> _operations = {
  for (final operation in generatedOperations) operation.id: operation,
};

const Set<String> _checkedHeaders = {
  'If-Match',
  'If-None-Match',
  'Idempotency-Key',
};

const Map<String, Set<String>> _sentThoughUnlisted = {
  'getResume': {'If-None-Match'},
};

String? requestProblem(
  String id, {
  required Map<String, String> query,
  required Map<String, String> headers,
  required List<int> bytes,
}) {
  final operation = _operations[id]!;
  Set<String> names(ApiParameterLocation location, {bool? required}) => {
    for (final item in operation.parameters)
      if (item.location == location &&
          (required == null || item.required == required))
        item.name,
  };
  final extra = query.keys.toSet().difference(
    names(ApiParameterLocation.query),
  );
  if (extra.isNotEmpty) return '$id takes no query $extra';
  final sent = {
    for (final name in _checkedHeaders)
      if (headers.containsKey(name.toLowerCase())) name,
  };
  final unknown = sent
      .difference(names(ApiParameterLocation.header))
      .difference(_sentThoughUnlisted[id] ?? const {});
  if (unknown.isNotEmpty) return '$id takes no $unknown';
  final missing = names(
    ApiParameterLocation.header,
    required: true,
  ).difference(sent);
  if (missing.isNotEmpty) return '$id needs $missing';
  if (operation.requestMediaType != jsonMediaType) {
    return bytes.isEmpty == (operation.requestMediaType == null)
        ? null
        : '$id has the wrong body';
  }
  try {
    final json = jsonDecode(utf8.decode(bytes));
    final known = jsonDecode(jsonEncode(requestShapes[id]!(json)));
    return jsonEncode(_sorted(known)) == jsonEncode(_sorted(json))
        ? null
        : '$id sends a field the contract lacks';
  } on Object catch (error) {
    return '$id sends a body outside the contract: $error';
  }
}

String? responseProblem(String id, int status, Object? json) {
  final operation = _operations[id]!;
  if (status >= 300) return null;
  if (!operation.successStatuses.contains(status)) {
    return '$id does not answer $status';
  }
  final decode = operation.decodeResponse;
  if (decode == null) return null;
  try {
    decode(jsonDecode(jsonEncode(json)));
    return null;
  } on Object catch (error) {
    return '$id answers outside the contract: $error';
  }
}

Object? _sorted(Object? value) => switch (value) {
  final Map<String, Object?> map => {
    for (final key in map.keys.toList()..sort()) key: _sorted(map[key]),
  },
  final List<Object?> list => [for (final item in list) _sorted(item)],
  _ => value,
};
