import 'package:material_ui/material_ui.dart';
import 'package:provider/provider.dart';

import '../../l10n/generated/messages.dart';
import '../../repositories/history_repository.dart';
import '../../repositories/outcome.dart';
import '../../repositories/resume_repository.dart';
import '../core/failure_text.dart';
import '../core/formats.dart';
import '../core/sheets.dart';
import '../resume/resume_view_model.dart';

Future<bool> confirmRestore(
  BuildContext context,
  ResumeViewModel resume,
  CheckpointContent version,
) {
  final messages = Messages.of(context);
  final formats = Formats.of(context);
  final history = context.read<HistoryRepository>();
  final time = formats.time(version.summary.startedAt);
  final metadata = resume.savedMetadata;
  return showConfirm(
    context,
    title: messages.historyRestoreTitle(time),
    paragraphs: [
      if (resume.isPublic)
        messages.historyRestorePublic(resume.publicLink)
      else
        messages.historyRestorePrivate,
      messages.historyRestoreWhat(time),
      if (version.summary.title != metadata.title)
        messages.historyRestoreNewTitle(version.summary.title),
      if (version.lng != metadata.lng)
        messages.historyRestoreNewLanguage(formats.languageName(version.lng)),
      messages.historyRestoreKept,
      messages.historyRestoreUndoNote,
    ],
    action: messages.historyRestore,
    busyLabel: messages.historyRestoring,
    onConfirm: () async {
      final outcome = await history.restore(
        resume.resumeId,
        version.summary.id,
      );
      switch (outcome) {
        case Done():
          return const ActionDone();
        case Failed(:final failure):
          return _failed(messages, failure);
      }
    },
  );
}

ActionResult _failed(Messages messages, Failure failure) {
  if (failure.code == unsentChangesCode) {
    return ActionFailed(messages.versionRestoreBlocked);
  }
  if (failure.isUncertain) {
    return ActionFailed(
      messages.historyRestoreNetwork,
      nextAction: messages.commonTryAgain,
    );
  }
  return switch (failure.kind) {
    FailureKind.reauthRequired => const ActionNeedsReauth(),
    FailureKind.changed => ActionFailed(messages.historyRestoreChanged),
    FailureKind.notFound => ActionFailed(
      messages.historyVersionGone,
      isFinal: true,
    ),
    FailureKind.busy => ActionFailed(messages.historyRestoreBusy),
    FailureKind.refused when failure.code == 'document_invalid' => ActionFailed(
      messages.historyRestoreInvalid,
      isFinal: true,
    ),
    _ => ActionFailed(
      failureText(messages, failure, fallback: messages.historyRestoreFailed),
    ),
  };
}
