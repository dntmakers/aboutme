import '../../l10n/generated/messages.dart';
import 'app_state.dart';

List<String> unsentWarnings(Messages messages, KeptWork kept) => [
  if (kept.resumes > 0) messages.signOutUnsent(kept.resumes),
  if (kept.projects > 0) messages.signOutUnsentProjects(kept.projects),
];
