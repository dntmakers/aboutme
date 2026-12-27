import 'json.dart';
import 'revision.dart';

const int resumeSchemaVersion = 6;

class UnknownDocumentVersion implements Exception {
  const UnknownDocumentVersion(this.version);

  final Object? version;
}

Json parseDocument(Object? value) {
  final document = asJson(value, 'resume document');
  final version = document['schemaVersion'];
  if (version != resumeSchemaVersion) throw UnknownDocumentVersion(version);
  asJson(document['personalDetails'], 'personal details');
  final content = asJson(document['content'], 'content');
  for (final section in content.values) {
    final fields = asJson(section, 'section');
    readString(fields, 'sectionType');
    for (final entry in asList(fields['entries'], 'entries')) {
      readString(asJson(entry, 'entry'), 'id');
    }
  }
  final customization = asJson(document['customization'], 'customization');
  final layout = asJson(customization['layout'], 'layout');
  final placement = asJson(layout['sections'], 'placement');
  readStrings(placement, 'main');
  readStrings(placement, 'sidebar');
  return document;
}

class ShowcaseState {
  const ShowcaseState({required this.state, required this.role});

  factory ShowcaseState.fromJson(Json value) => ShowcaseState(
    state: readString(value, 'state'),
    role: readOptionalString(value, 'role'),
  );

  final String state;
  final String? role;

  Json toJson() => {'state': state, 'role': role};
}

class ResumeMetadata {
  const ResumeMetadata({
    required this.id,
    required this.title,
    required this.lng,
    required this.live,
    required this.slug,
    required this.downloadEnabled,
    required this.seoGeoEnabled,
    required this.publicTitle,
    required this.faviconEmoji,
    required this.signInToView,
    required this.showcase,
    required this.reviewEnabled,
    required this.pendingChangeCount,
    required this.schemaVersion,
    required this.createdAt,
    required this.updatedAt,
  });

  factory ResumeMetadata.fromJson(Json value) {
    final version = value['schemaVersion'];
    if (version != resumeSchemaVersion) throw UnknownDocumentVersion(version);
    final showcase = value['showcase'];
    final pending = value['pendingChangeCount'];
    return ResumeMetadata(
      id: readString(value, 'id'),
      title: readString(value, 'title'),
      lng: readString(value, 'lng'),
      live: readBool(value, 'live'),
      slug: readOptionalString(value, 'slug'),
      downloadEnabled: readBool(value, 'downloadEnabled'),
      seoGeoEnabled: readBool(value, 'seoGeoEnabled'),
      publicTitle: readOptionalString(value, 'publicTitle'),
      faviconEmoji: readOptionalString(value, 'faviconEmoji'),
      signInToView: readBool(value, 'signInToView', fallback: false),
      showcase: showcase == null
          ? null
          : ShowcaseState.fromJson(asJson(showcase, 'showcase')),
      reviewEnabled: value['reviewEnabled'] is bool
          ? value['reviewEnabled'] as bool
          : null,
      pendingChangeCount: pending is int ? pending : 0,
      schemaVersion: version as int,
      createdAt: readTime(value, 'createdAt'),
      updatedAt: readTime(value, 'updatedAt'),
    );
  }

  final String id;
  final String title;
  final String lng;
  final bool live;
  final String? slug;
  final bool downloadEnabled;
  final bool seoGeoEnabled;
  final String? publicTitle;
  final String? faviconEmoji;
  final bool signInToView;
  final ShowcaseState? showcase;
  final bool? reviewEnabled;
  final int pendingChangeCount;
  final int schemaVersion;
  final DateTime createdAt;
  final DateTime updatedAt;

  bool get isPublic => live && slug != null;

  ResumeMetadata copyWith({String? title, String? lng}) => ResumeMetadata(
    id: id,
    title: title ?? this.title,
    lng: lng ?? this.lng,
    live: live,
    slug: slug,
    downloadEnabled: downloadEnabled,
    seoGeoEnabled: seoGeoEnabled,
    publicTitle: publicTitle,
    faviconEmoji: faviconEmoji,
    signInToView: signInToView,
    showcase: showcase,
    reviewEnabled: reviewEnabled,
    pendingChangeCount: pendingChangeCount,
    schemaVersion: schemaVersion,
    createdAt: createdAt,
    updatedAt: updatedAt,
  );

  Json toJson() => {
    'id': id,
    'title': title,
    'lng': lng,
    'live': live,
    'slug': slug,
    'downloadEnabled': downloadEnabled,
    'seoGeoEnabled': seoGeoEnabled,
    'publicTitle': publicTitle,
    'faviconEmoji': faviconEmoji,
    'signInToView': signInToView,
    'showcase': showcase?.toJson(),
    if (reviewEnabled != null) 'reviewEnabled': reviewEnabled,
    'pendingChangeCount': pendingChangeCount,
    'schemaVersion': schemaVersion,
    'createdAt': createdAt.toIso8601String(),
    'updatedAt': updatedAt.toIso8601String(),
  };
}

class ResumeSummary {
  const ResumeSummary({required this.metadata, required this.revision});

  factory ResumeSummary.fromJson(Json value) => ResumeSummary(
    metadata: ResumeMetadata.fromJson(value),
    revision: parseRevision(value['revision']),
  );

  final ResumeMetadata metadata;
  final String revision;

  String get id => metadata.id;

  Json toJson() => {...metadata.toJson(), 'revision': revision};
}

class ResumeSnapshot {
  const ResumeSnapshot({required this.document, required this.metadata});

  final Json document;
  final ResumeMetadata metadata;

  ResumeSnapshot copyWith({Json? document, ResumeMetadata? metadata}) =>
      ResumeSnapshot(
        document: document ?? this.document,
        metadata: metadata ?? this.metadata,
      );
}

class AcceptedResume extends ResumeSnapshot {
  const AcceptedResume({
    required super.document,
    required super.metadata,
    required this.revision,
  });

  factory AcceptedResume.fromJson(Json value) => AcceptedResume(
    document: parseDocument(value['document']),
    metadata: ResumeMetadata.fromJson(value),
    revision: parseRevision(value['revision']),
  );

  final String revision;

  ResumeSummary get summary =>
      ResumeSummary(metadata: metadata, revision: revision);

  Json toJson() => {
    ...metadata.toJson(),
    'revision': revision,
    'document': document,
  };
}
