enum ApiOperation {
  getCapabilities,
  exchangeNativeCode,
  refreshNativeSession,
  reauthNativeSession,
  getMe,
  deleteAccount,
  postAuthLogout,
  getSessions,
  deleteSessions,
  deleteSession,
  listAgentGrants,
  revokeAgentGrant,
  listResumes,
  createResume,
  getResume,
  updateResumeMetadata,
  deleteResume,
  publishResume,
  upsertResumeEntry,
  deleteResumeEntry,
  updateResumeSection,
  updateResumeStructure,
  updateResumePersonalDetails,
  downloadResumePDF,
  uploadResumePhoto,
  getResumePhoto,
  updateResumePhotoCrop,
  deleteResumePhoto,
  linkResumeProject,
  refreshResumeProjectEntry,
  listResumeCheckpoints,
  getResumeCheckpoint,
  restoreResumeCheckpoint,
  deleteResumeCheckpoint,
  clearResumeCheckpoints,
  listProjects,
  createProject,
  getProject,
  replaceProject,
  deleteProject,
  getOwnerEvents,
  listResumeViewCounts,
  getResumeViewCounts,
  listResumeProposals,
  acceptResumeProposal,
  rejectResumeProposal,
  listProjectProposals,
  acceptProjectProposal,
  rejectProjectProposal,
  listTrackEntries,
  createTrackEntry,
  getTrackEntry,
  replaceTrackEntry,
  deleteTrackEntry,
}

class OperationShape {
  const OperationShape({
    required this.id,
    required this.method,
    required this.path,
    required this.needsSession,
    required this.successStatuses,
    this.requestMediaType,
    this.check,
  });

  final String id;
  final String method;
  final String path;
  final bool needsSession;
  final List<int> successStatuses;
  final String? requestMediaType;
  final Object? Function(Object? body)? check;

  String resolve(Map<String, String> values) => path.replaceAllMapped(
    RegExp(r'\{([^}]+)\}'),
    (match) => Uri.encodeComponent(
      values[match[1]] ?? (throw ArgumentError('$id needs ${match[1]}')),
    ),
  );
}

class OperationTable {
  const OperationTable(this._shapes);

  factory OperationTable.merged(Iterable<OperationTable> tables) =>
      OperationTable({for (final table in tables) ...table._shapes});

  final Map<String, OperationShape> _shapes;

  bool offers(ApiOperation operation) => _shapes.containsKey(operation.name);

  OperationShape shape(ApiOperation operation) =>
      _shapes[operation.name] ?? (throw UnwiredOperation(operation));
}

class UnwiredOperation implements Exception {
  const UnwiredOperation(this.operation);

  final ApiOperation operation;

  @override
  String toString() =>
      'UnwiredOperation: the API client has no ${operation.name}';
}
