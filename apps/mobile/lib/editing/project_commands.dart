import '../document/document_view.dart';
import '../document/json.dart';
import '../document/resume.dart';
import 'commands.dart';
import 'intents.dart';

enum ProjectNotice { linkRefused, refreshChanged, refreshRefused }

const Set<String> projectRefusals = {
  'project_not_found',
  'project_already_linked',
  'entry_not_found',
};

const String staleLimitFailure = 'stale_limit';
const String keyReusedFailure = 'idempotency_key_reused';

bool isProjectCommand(EditCommand command) => switch (command.intent) {
  ProjectLink() || ProjectLinkEntry() || ProjectRefresh() => true,
  _ => false,
};

ProjectNotice refusedNotice(EditCommand command) =>
    command.intent is ProjectRefresh
    ? ProjectNotice.refreshRefused
    : ProjectNotice.linkRefused;

ProjectNotice? refreshNotice(EditCommand command, ResumeSnapshot latest) {
  final intent = command.intent;
  if (intent is! ProjectRefresh || !command.base.target.present) return null;
  final value = command.base.target.value;
  final projectId = value == null ? null : asJson(value)['projectId'];
  return projectId is String &&
          linkedEntry(latest.document, projectId)?.entryId == intent.entryId
      ? ProjectNotice.refreshChanged
      : null;
}
