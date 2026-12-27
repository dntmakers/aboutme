import 'dart:convert';
import 'dart:io';

import 'package:aboutme/document/json.dart';
import 'package:aboutme/document/resume.dart';

const String accountId = '10000000-0000-4000-8000-000000000001';
const String otherAccountId = '10000000-0000-4000-8000-000000000002';
const String publicResumeId = '20000000-0000-4000-8000-000000000001';
const String draftResumeId = '20000000-0000-4000-8000-000000000002';
const String firstProjectId = '30000000-0000-4000-8000-000000000001';
const String firstTrackId = '40000000-0000-4000-8000-000000000001';

const String fixtures = '../../packages/schema/fixtures';

Json readJsonFile(String path) =>
    asJson(jsonDecode(File(path).readAsStringSync()));

Json fullDocument() => readJsonFile('$fixtures/vn-full.json');

Json minimalDocument() => readJsonFile('$fixtures/minimal.json');

Json copyOf(Json value) => asJson(jsonDecode(jsonEncode(value)));

Json resumeJson({
  String id = publicResumeId,
  String title = 'Kỹ sư phần mềm',
  String lng = 'vi',
  bool live = true,
  String? slug = 'minh-chau',
  int revision = 4,
  int pending = 0,
  Json? document,
}) => {
  'id': id,
  'title': title,
  'lng': lng,
  'live': live,
  'slug': slug,
  'downloadEnabled': live,
  'seoGeoEnabled': false,
  'publicTitle': null,
  'faviconEmoji': null,
  'signInToView': false,
  'showcase': null,
  'reviewEnabled': true,
  'feedbackEnabled': true,
  'pendingChangeCount': pending,
  'schemaVersion': resumeSchemaVersion,
  'createdAt': '2026-01-02T03:04:05Z',
  'updatedAt': '2026-02-02T03:04:05Z',
  'revision': '$revision',
  'document': document ?? fullDocument(),
};

AcceptedResume acceptedResume({
  int revision = 4,
  Json? document,
  String id = publicResumeId,
}) => AcceptedResume.fromJson(
  resumeJson(id: id, revision: revision, document: document),
);

Json projectJson({
  String id = firstProjectId,
  String slug = 'so-tay-hoc-tap',
  String name = 'Sổ tay học tập',
  int revision = 2,
  List<String> linked = const [],
  Json? text,
}) => {
  'id': id,
  'slug': slug,
  'revision': '$revision',
  'defaultLanguage': 'vi',
  'technologies': ['Go', 'PostgreSQL'],
  'repositoryUrl': 'https://github.com/example/so-tay',
  'text':
      text ??
      {
        'vi': {
          'name': name,
          'role': 'Người viết chính',
          'summary': 'Ghi lại điều đã học mỗi ngày.',
          'description': '<p>Ứng dụng <strong>nhỏ</strong> cho việc học.</p>',
        },
      },
  'linkedResumeIds': linked,
  'createdAt': '2026-01-05T03:04:05Z',
  'updatedAt': '2026-02-05T03:04:05Z',
};

Json trackJson({
  String id = firstTrackId,
  String date = '2026-02-20',
  String kind = 'learning',
  String title = 'Đọc xong chương chỉ mục',
  String body = 'Dòng một\nDòng hai\n\nĐoạn hai',
  int revision = 1,
  String? projectId,
  String updatedBy = 'owner',
}) => {
  'id': id,
  'revision': '$revision',
  'date': date,
  'kind': kind,
  'title': title,
  'body': body,
  'technologies': ['PostgreSQL', 'SQL'],
  'links': [
    {'url': 'https://example.com/chi-muc', 'label': 'Ghi chú'},
  ],
  'projectId': projectId,
  'createdBy': 'owner',
  'updatedBy': updatedBy,
  'createdAt': '2026-02-20T03:04:05Z',
  'updatedAt': '2026-02-20T03:04:05Z',
};

Json proposalItem({
  String kind = 'headline',
  String? key,
  Json target = const {},
  Object? current = 'Kỹ sư phần mềm và kiến trúc sư hệ thống',
  Object? proposed = 'Kiến trúc sư hệ thống',
}) => {
  'key': key ?? kind,
  'kind': kind,
  'status': 'pending',
  'target': {'section': null, 'entry': null, 'field': null, ...target},
  'current': current,
  'proposed': proposed,
};

Json proposalChange(
  String id, {
  String status = 'pending',
  int sequence = 1,
  Json? item,
  List<Json> claims = const [],
}) => {
  'id': id,
  'sequence': sequence,
  'createdAt': '2026-02-27T03:04:05Z',
  'updatedAt': '2026-02-28T03:04:05Z',
  'status': status,
  'items': [item ?? proposalItem()],
  'projects': <Object?>[],
  'claims': claims,
};

Json proposalClaim(
  String line, {
  List<String> numbers = const [],
  Json? source,
}) => {
  'field': 'description',
  'line': line,
  'reasons': ['achievement'],
  'numbers': numbers,
  'source': source,
};

Json resumeProposal(List<Json> changes) => {
  'id': '70000000-0000-4000-8000-000000000001',
  'assistant': {'name': 'Trợ lý viết', 'connected': true},
  'createdAt': '2026-02-27T03:04:05Z',
  'updatedAt': '2026-02-28T03:04:05Z',
  'expiresAt': DateTime.now()
      .add(const Duration(days: 20))
      .toUtc()
      .toIso8601String(),
  'changes': changes,
};

Json projectProposal({String kind = 'replace', Json? proposed}) => {
  'id': '70000000-0000-4000-8000-000000000002',
  'assistant': {'name': 'Trợ lý viết', 'connected': false},
  'createdAt': '2026-02-27T03:04:05Z',
  'updatedAt': '2026-02-28T03:04:05Z',
  'expiresAt': DateTime.now()
      .add(const Duration(days: 20))
      .toUtc()
      .toIso8601String(),
  'sequence': 1,
  'kind': kind,
  'status': 'pending',
  'proposed': proposed,
  'claims': <Object?>[],
};

const String firstCheckpointId = '80000000-0000-4000-8000-000000000001';

Json checkpoint({String id = firstCheckpointId, Json? document}) => {
  'id': id,
  'startedAt': '2026-02-25T03:04:05Z',
  'cause': 'assistant',
  'actor': {'kind': 'assistant', 'name': 'Trợ lý viết'},
  'title': 'Bản cũ',
  'byteSize': 2048,
  'lng': 'vi',
  'schemaVersion': resumeSchemaVersion,
  'document': document ?? minimalDocument(),
};

Json agentGrant() => {
  'id': '90000000-0000-4000-8000-000000000001',
  'clientKind': 'cimd',
  'clientName': 'Trợ lý viết',
  'clientHost': 'assistant.example.com',
  'scopes': ['resumes:read', 'projects:write'],
  'createdAt': '2026-01-05T03:04:05Z',
  'lastUsedAt': null,
  'connected': true,
};

Json signedInDevice({
  String id = '50000000-0000-4000-8000-000000000001',
  bool isCurrent = true,
  String client = 'native',
  String userAgent = 'aboutme-app/0.1.0 (1; android; Android 15)',
}) => {
  'id': id,
  'createdAt': '2026-02-01T03:04:05Z',
  'lastSeenAt': '2026-02-28T03:04:05Z',
  'ua': userAgent,
  'ip': null,
  'client': client,
  'current': isCurrent,
};
