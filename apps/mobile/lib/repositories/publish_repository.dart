import 'dart:convert';

import '../api/operation.dart';
import '../api/request.dart';
import '../document/json.dart';
import '../document/resume.dart';
import '../document/revision.dart';
import 'outcome.dart';
import 'resume_repository.dart';

const List<String> showcaseRoles = [
  'backend',
  'frontend',
  'mobile',
  'devops',
  'data-ai',
  'qa',
  'fresher',
  'brse',
  'security',
  'other',
];

final RegExp _slug = RegExp(r'^[a-z0-9]+(-[a-z0-9]+)*$');

bool isPublicSlug(String value) =>
    value.length >= 4 && value.length <= 30 && _slug.hasMatch(value);

class PublishSettings {
  const PublishSettings({
    required this.slug,
    required this.live,
    required this.downloadEnabled,
    required this.seoGeoEnabled,
    required this.signInToView,
    required this.showcaseEnabled,
    required this.showcaseRole,
    required this.reviewEnabled,
    required this.publicTitle,
    required this.faviconEmoji,
  });

  factory PublishSettings.of(ResumeMetadata metadata) => PublishSettings(
    slug: metadata.slug ?? '',
    live: metadata.live,
    downloadEnabled: metadata.downloadEnabled,
    seoGeoEnabled: metadata.seoGeoEnabled,
    signInToView: metadata.signInToView,
    showcaseEnabled: metadata.showcase != null,
    showcaseRole: metadata.showcase?.role,
    reviewEnabled: metadata.reviewEnabled ?? true,
    publicTitle: metadata.publicTitle ?? '',
    faviconEmoji: metadata.faviconEmoji ?? '',
  );

  final String slug;
  final bool live;
  final bool downloadEnabled;
  final bool seoGeoEnabled;
  final bool signInToView;
  final bool showcaseEnabled;
  final String? showcaseRole;
  final bool reviewEnabled;
  final String publicTitle;
  final String faviconEmoji;

  PublishSettings copyWith({
    String? slug,
    bool? live,
    bool? downloadEnabled,
    bool? seoGeoEnabled,
    bool? signInToView,
    bool? showcaseEnabled,
    String? showcaseRole,
    bool clearRole = false,
    bool? reviewEnabled,
    String? publicTitle,
    String? faviconEmoji,
  }) => PublishSettings(
    slug: slug ?? this.slug,
    live: live ?? this.live,
    downloadEnabled: downloadEnabled ?? this.downloadEnabled,
    seoGeoEnabled: seoGeoEnabled ?? this.seoGeoEnabled,
    signInToView: signInToView ?? this.signInToView,
    showcaseEnabled: showcaseEnabled ?? this.showcaseEnabled,
    showcaseRole: clearRole ? null : showcaseRole ?? this.showcaseRole,
    reviewEnabled: reviewEnabled ?? this.reviewEnabled,
    publicTitle: publicTitle ?? this.publicTitle,
    faviconEmoji: faviconEmoji ?? this.faviconEmoji,
  );

  bool get offersDownload => live && downloadEnabled;

  bool get isFindable => live && !signInToView && seoGeoEnabled;

  bool get isInShowcase => live && !signInToView && showcaseEnabled;

  bool isSameAs(PublishSettings other) =>
      fingerprint.join('\n') == other.fingerprint.join('\n');

  List<Object?> get fingerprint => [
    slug.trim(),
    live,
    offersDownload,
    isFindable,
    signInToView,
    isInShowcase,
    if (isInShowcase) showcaseRole ?? '',
    reviewEnabled,
    publicTitle.trim(),
    faviconEmoji.trim(),
  ];

  Json body(ResumeMetadata stored) {
    final before = PublishSettings.of(stored);
    final address = slug.trim();
    final title = publicTitle.trim();
    final icon = faviconEmoji.trim();
    return {
      if (address.isNotEmpty && address != before.slug) 'slug': address,
      'live': live,
      'downloadEnabled': offersDownload,
      'seoGeoEnabled': isFindable,
      if (title != before.publicTitle) 'publicTitle': title,
      if (icon != before.faviconEmoji) 'faviconEmoji': icon,
      if (signInToView != before.signInToView) 'signInToView': signInToView,
      if (isInShowcase != before.showcaseEnabled)
        'showcaseEnabled': isInShowcase,
      if (isInShowcase && showcaseRole != before.showcaseRole)
        'showcaseRole': showcaseRole ?? '',
      if (reviewEnabled != before.reviewEnabled) 'reviewEnabled': reviewEnabled,
    };
  }
}

class PublishRepository {
  const PublishRepository(this._resumes);

  final ResumeRepository _resumes;

  Future<Outcome<AcceptedResume>> publish(
    String resumeId,
    PublishSettings settings, {
    bool isResend = false,
  }) => _resumes.changeDirectly(
    resumeId,
    name: 'publish',
    intent: jsonEncode(settings.fingerprint),
    isResend: isResend,
    build: (accepted, key) => ApiRequest.json(
      ApiOperation.publishResume,
      path: {'id': resumeId},
      body: settings.body(accepted.metadata),
      ifMatch: revisionTag(accepted.revision),
      idempotencyKey: key,
    ),
  );
}
