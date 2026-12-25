import '../document/hidden_characters.dart';
import '../document/json.dart';
import '../document/revision.dart';

class ProposalItem {
  const ProposalItem({
    required this.key,
    required this.kind,
    required this.sectionKey,
    required this.sectionType,
    required this.sectionName,
    required this.entryLabel,
    required this.entryId,
    required this.field,
    required this.current,
    required this.proposed,
  });

  factory ProposalItem.fromJson(Json value) {
    final target = asJson(value['target'], 'target');
    final section = target['section'];
    final entry = target['entry'];
    final sectionFields = section == null ? null : asJson(section);
    return ProposalItem(
      key: readString(value, 'key'),
      kind: readString(value, 'kind'),
      sectionKey: sectionFields == null
          ? null
          : readString(sectionFields, 'key'),
      sectionType: sectionFields == null
          ? null
          : readString(sectionFields, 'sectionType'),
      sectionName: sectionFields == null
          ? ''
          : readString(sectionFields, 'displayName'),
      entryId: entry == null ? null : readString(asJson(entry), 'id'),
      entryLabel: entry == null ? '' : readString(asJson(entry), 'label'),
      field: readOptionalString(target, 'field'),
      current: value['current'],
      proposed: value['proposed'],
    );
  }

  final String key;
  final String kind;
  final String? sectionKey;
  final String? sectionType;
  final String sectionName;
  final String? entryId;
  final String entryLabel;
  final String? field;
  final Object? current;
  final Object? proposed;

  bool get hasEntry => entryId != null;
}

class ProposedProject {
  const ProposedProject({
    required this.id,
    required this.entryId,
    required this.slug,
    required this.savedAt,
    required this.content,
  });

  factory ProposedProject.fromJson(Json value) => ProposedProject(
    id: readString(value, 'id'),
    entryId: readString(value, 'entryId'),
    slug: readString(value, 'slug'),
    savedAt: readTime(value, 'updatedAt'),
    content: value,
  );

  final String id;
  final String entryId;
  final String slug;
  final DateTime savedAt;
  final Json content;

  String get name {
    final language = content['defaultLanguage'];
    final text = asJson(content['text'])[language];
    return text == null ? slug : asJson(text)['name'] as String? ?? slug;
  }
}

enum ClaimSourceKind { owner, document, resume, project, unknown }

class ClaimSource {
  const ClaimSource(this.kind, this.note);

  factory ClaimSource.fromJson(Json value) =>
      ClaimSource(switch (value['kind']) {
        'owner_statement' => ClaimSourceKind.owner,
        'owner_document' => ClaimSourceKind.document,
        'resume' => ClaimSourceKind.resume,
        'library_project' => ClaimSourceKind.project,
        _ => ClaimSourceKind.unknown,
      }, withoutHiddenCharacters(readOptionalString(value, 'note') ?? ''));

  final ClaimSourceKind kind;
  final String note;
}

class ProposalClaim {
  const ProposalClaim({
    required this.line,
    required this.numbers,
    required this.source,
  });

  factory ProposalClaim.fromJson(Json value) => ProposalClaim(
    line: withoutHiddenCharacters(readString(value, 'line')),
    numbers: readStrings(value, 'numbers'),
    source: value['source'] == null
        ? null
        : ClaimSource.fromJson(asJson(value['source'])),
  );

  final String line;
  final List<String> numbers;
  final ClaimSource? source;
}

List<ProposalClaim> _claims(Json value) => [
  for (final claim in asList(value['claims'] ?? const <Object?>[], 'claims'))
    ProposalClaim.fromJson(asJson(claim)),
];

class ProposalChange {
  const ProposalChange({
    required this.id,
    required this.sequence,
    required this.updatedAt,
    required this.isStale,
    required this.items,
    required this.projects,
    required this.claims,
  });

  factory ProposalChange.fromJson(Json value) => ProposalChange(
    id: readString(value, 'id'),
    sequence: readInt(value, 'sequence'),
    updatedAt: readTime(value, 'updatedAt'),
    isStale: value['status'] != 'pending',
    items: [
      for (final item in asList(value['items'], 'items'))
        ProposalItem.fromJson(asJson(item)),
    ],
    projects: [
      for (final project in asList(value['projects'], 'projects'))
        ProposedProject.fromJson(asJson(project)),
    ],
    claims: _claims(value),
  );

  final String id;
  final int sequence;
  final DateTime updatedAt;
  final bool isStale;
  final List<ProposalItem> items;
  final List<ProposedProject> projects;
  final List<ProposalClaim> claims;

  bool get isUnsourced => claims.any((claim) => claim.source == null);
}

class ProposalSource {
  const ProposalSource({
    required this.name,
    required this.isConnected,
    required this.expiresAt,
  });

  factory ProposalSource.fromJson(Json value) {
    final assistant = asJson(value['assistant'], 'assistant');
    return ProposalSource(
      name: withoutHiddenCharacters(readString(assistant, 'name')).trim(),
      isConnected: readBool(assistant, 'connected'),
      expiresAt: readTime(value, 'expiresAt'),
    );
  }

  final String name;
  final bool isConnected;
  final DateTime expiresAt;
}

class ResumeProposal {
  const ResumeProposal({
    required this.id,
    required this.source,
    required this.changes,
  });

  factory ResumeProposal.fromJson(Json value) => ResumeProposal(
    id: readString(value, 'id'),
    source: ProposalSource.fromJson(value),
    changes: [
      for (final change in asList(value['changes'], 'changes'))
        ProposalChange.fromJson(asJson(change)),
    ],
  );

  final String id;
  final ProposalSource source;
  final List<ProposalChange> changes;

  Iterable<ProposalChange> get open => changes.where((item) => !item.isStale);
}

class ResumeProposals {
  const ResumeProposals({required this.revision, required this.proposals});

  factory ResumeProposals.fromJson(Json value) => ResumeProposals(
    revision: parseRevision(value['revision']),
    proposals: [
      for (final proposal in asList(value['proposals'], 'proposals'))
        ResumeProposal.fromJson(asJson(proposal)),
    ],
  );

  final String revision;
  final List<ResumeProposal> proposals;
}

class ProjectProposal {
  const ProjectProposal({
    required this.id,
    required this.source,
    required this.sequence,
    required this.updatedAt,
    required this.isDeletion,
    required this.isStale,
    required this.proposed,
    required this.claims,
  });

  factory ProjectProposal.fromJson(Json value) => ProjectProposal(
    id: readString(value, 'id'),
    source: ProposalSource.fromJson(value),
    sequence: readInt(value, 'sequence'),
    updatedAt: readTime(value, 'updatedAt'),
    isDeletion: value['kind'] == 'delete',
    isStale: value['status'] != 'pending',
    proposed: value['proposed'] == null ? null : asJson(value['proposed']),
    claims: _claims(value),
  );

  final String id;
  final ProposalSource source;
  final int sequence;
  final DateTime updatedAt;
  final bool isDeletion;
  final bool isStale;
  final Json? proposed;
  final List<ProposalClaim> claims;
}

class ProjectProposals {
  const ProjectProposals({
    required this.revision,
    required this.current,
    required this.publishedResumeIds,
    required this.proposals,
  });

  factory ProjectProposals.fromJson(Json value) => ProjectProposals(
    revision: parseRevision(value['revision']),
    current: asJson(value['current'], 'current'),
    publishedResumeIds: readStrings(value, 'publishedResumeIds'),
    proposals: [
      for (final proposal in asList(value['proposals'], 'proposals'))
        ProjectProposal.fromJson(asJson(proposal)),
    ],
  );

  final String revision;
  final Json current;
  final List<String> publishedResumeIds;
  final List<ProjectProposal> proposals;
}
