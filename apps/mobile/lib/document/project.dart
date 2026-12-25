import 'json.dart';
import 'revision.dart';

const int maxProjects = 30;
const int maxProjectLanguages = 4;
const int maxTechnologies = 20;
const int maxTechnologyLength = 40;
const int maxProjectNameLength = 120;
const int maxProjectRoleLength = 120;
const int maxProjectSummaryLength = 300;
const int maxProjectOutcomeLength = 600;

final RegExp _slug = RegExp(r'^[a-z0-9]+(-[a-z0-9]+)*$');

bool isProjectSlug(String value) =>
    value.length >= 2 && value.length <= 40 && _slug.hasMatch(value);

const List<String> _contentKeys = [
  'dates',
  'repositoryUrl',
  'demoUrl',
  'technologies',
  'defaultLanguage',
  'text',
];

class LibraryProject {
  LibraryProject(this.json)
    : id = readString(json, 'id'),
      slug = readString(json, 'slug'),
      revision = parseRevision(json['revision']),
      defaultLanguage = readString(json, 'defaultLanguage'),
      text = {
        for (final MapEntry(:key, :value) in asJson(json['text']).entries)
          key: asJson(value),
      },
      linkedResumeIds = readStrings(json, 'linkedResumeIds'),
      createdAt = readTime(json, 'createdAt'),
      updatedAt = readTime(json, 'updatedAt');

  final Json json;
  final String id;
  final String slug;
  final String revision;
  final String defaultLanguage;
  final Map<String, Json> text;
  final List<String> linkedResumeIds;
  final DateTime createdAt;
  final DateTime updatedAt;

  Json? get dates =>
      json['dates'] == null ? null : asJson(json['dates'], 'dates');

  String get repositoryUrl => json['repositoryUrl'] as String? ?? '';

  String get demoUrl => json['demoUrl'] as String? ?? '';

  List<String> get technologies => json['technologies'] == null
      ? const []
      : readStrings(json, 'technologies');

  List<Json>? get evidence => json['evidence'] == null
      ? null
      : [for (final item in asList(json['evidence'])) asJson(item)];

  int get pendingProposalCount => json['pendingProposalCount'] as int? ?? 0;

  Json get content => {
    for (final key in _contentKeys)
      if (json.containsKey(key)) key: json[key],
  };

  String textOf(String language, String field) =>
      text[language]?[field] as String? ?? '';

  String get name => textOf(defaultLanguage, 'name');

  LibraryProject withContent(Json content) =>
      LibraryProject({...json, ...content});
}
