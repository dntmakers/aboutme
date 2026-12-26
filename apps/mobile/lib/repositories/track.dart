import 'dart:convert';

import '../document/json.dart';
import '../document/revision.dart';

const int maxTrackEntries = 1000;
const int maxTrackTitleLength = 120;
const int maxTrackBodyBytes = 8192;
const int maxTrackTechnologies = 10;
const int maxTrackTechnologyLength = 40;
const int maxTrackLinks = 5;
const int maxTrackLinkLength = 1024;
const int maxTrackLinkLabelLength = 80;
const int maxTrackSearchLength = 80;

enum TrackKind { learning, work, project, achievement, note }

class TrackLink {
  const TrackLink({required this.url, this.label = ''});

  factory TrackLink.fromJson(Json value) => TrackLink(
    url: readString(value, 'url'),
    label: readOptionalString(value, 'label') ?? '',
  );

  final String url;
  final String label;

  Json toJson() => {'url': url, if (label.isNotEmpty) 'label': label};
}

class TrackContent {
  const TrackContent({
    required this.date,
    required this.kind,
    required this.title,
    this.body = '',
    this.technologies = const [],
    this.links = const [],
    this.projectId,
  });

  factory TrackContent.fromJson(Json value) => TrackContent(
    date: readString(value, 'date'),
    kind: TrackKind.values.asNameMap()[value['kind']] ?? TrackKind.note,
    title: readString(value, 'title'),
    body: readOptionalString(value, 'body') ?? '',
    technologies: readStrings(value, 'technologies'),
    links: [
      for (final link in asList(value['links'], 'links'))
        TrackLink.fromJson(asJson(link)),
    ],
    projectId: readOptionalString(value, 'projectId'),
  );

  final String date;
  final TrackKind kind;
  final String title;
  final String body;
  final List<String> technologies;
  final List<TrackLink> links;
  final String? projectId;

  TrackContent linkedTo(String? projectId) => TrackContent(
    date: date,
    kind: kind,
    title: title,
    body: body,
    technologies: technologies,
    links: links,
    projectId: projectId,
  );

  Json toJson() => {
    'date': date,
    'kind': kind.name,
    'title': title,
    if (body.isNotEmpty) 'body': body,
    if (technologies.isNotEmpty) 'technologies': technologies,
    if (links.isNotEmpty) 'links': [for (final link in links) link.toJson()],
    'projectId': ?projectId,
  };
}

bool sameTrack(TrackContent one, TrackContent other) =>
    jsonEncode(one.toJson()) == jsonEncode(other.toJson());

class TrackEntry {
  const TrackEntry({
    required this.id,
    required this.revision,
    required this.content,
    required this.isFromAssistant,
    required this.updatedAt,
  });

  factory TrackEntry.fromJson(Json value) => TrackEntry(
    id: readString(value, 'id'),
    revision: parseRevision(value['revision']),
    content: TrackContent.fromJson(value),
    isFromAssistant: value['updatedBy'] == 'agent',
    updatedAt: readTime(value, 'updatedAt'),
  );

  final String id;
  final String revision;
  final TrackContent content;
  final bool isFromAssistant;
  final DateTime updatedAt;
}

class TrackFilter {
  const TrackFilter({
    this.search = '',
    this.kind,
    this.technology,
    this.projectId,
  });

  final String search;
  final TrackKind? kind;
  final String? technology;
  final String? projectId;

  int get active =>
      [kind, technology, projectId].where((value) => value != null).length;

  bool get isEmpty => search.isEmpty && active == 0;

  Map<String, String> get query => {
    if (search.isNotEmpty) 'q': search,
    if (kind case final TrackKind kind) 'kind': kind.name,
    'technology': ?technology,
    'projectId': ?projectId,
  };
}

class TrackPage {
  const TrackPage({
    required this.entries,
    required this.next,
    required this.total,
    required this.technologies,
  });

  factory TrackPage.fromJson(Json data) => TrackPage(
    entries: [
      for (final entry in asList(data['entries'], 'entries'))
        TrackEntry.fromJson(asJson(entry)),
    ],
    next: readOptionalString(data, 'nextCursor'),
    total: readInt(data, 'total'),
    technologies: readStrings(data, 'technologies'),
  );

  final List<TrackEntry> entries;
  final String? next;
  final int total;
  final List<String> technologies;
}
