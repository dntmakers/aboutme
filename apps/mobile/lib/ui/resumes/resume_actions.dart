import 'dart:async';

import 'package:material_ui/material_ui.dart';

import '../../document/fields.dart';
import '../../document/resume.dart';
import '../../l10n/generated/messages.dart';
import '../../repositories/outcome.dart';
import '../core/buttons.dart';
import '../core/colors.dart';
import '../core/failure_text.dart';
import '../core/notices.dart';
import '../core/sheets.dart';

const String deleteWord = 'DELETE';

Future<bool> confirmDeleteResume(
  BuildContext context,
  ResumeSummary summary,
  Future<Outcome<void>> Function() delete,
) {
  final messages = Messages.of(context);
  final metadata = summary.metadata;
  return showConfirm(
    context,
    title: messages.listDeleteTitle,
    paragraphs: [
      messages.listDeleteDescription(metadata.title),
      if (metadata.isPublic)
        messages.listDeletePublic('aboutme.vn/${metadata.slug}'),
    ],
    action: messages.listDeleteTitle,
    kind: ButtonKind.destructive,
    typedWord: deleteWord,
    typedLabel: messages.listDeleteInput,
    onConfirm: () async => switch (await delete()) {
      Done() => const ActionDone(),
      Failed(failure: Failure(kind: FailureKind.changed)) => ActionFailed(
        messages.listResumeChanged,
      ),
      Failed(:final failure) => ActionFailed(failureText(messages, failure)),
    },
  );
}

Future<String?> askResumeTitle(BuildContext context, String title) =>
    showDialog<String>(
      context: context,
      barrierColor: context.brand.overlay,
      builder: (context) => _RenameDialog(title: title),
    );

class _RenameDialog extends StatefulWidget {
  const _RenameDialog({required this.title});

  final String title;

  @override
  State<_RenameDialog> createState() => _RenameDialogState();
}

class _RenameDialogState extends State<_RenameDialog> {
  late final TextEditingController _title = TextEditingController(
    text: widget.title,
  );

  @override
  void dispose() {
    _title.dispose();
    super.dispose();
  }

  String? _problem(Messages messages) {
    final title = _title.text.trim();
    if (title.isEmpty) return messages.createTitleRequired;
    return codePoints(title) > maxTitleLength
        ? messages.editorIssueLimit
        : null;
  }

  @override
  Widget build(BuildContext context) {
    final messages = Messages.of(context);
    final problem = _problem(messages);
    void save() => Navigator.of(context).pop(_title.text.trim());
    return DialogFrame(
      title: messages.listRenameTitle,
      children: [
        Text(messages.listRenameDescription, style: context.text.bodyMedium),
        const SizedBox(height: 12),
        Text(messages.listRenameFieldLabel, style: context.text.labelMedium),
        const SizedBox(height: 6),
        Semantics(
          label: messages.listRenameFieldLabel,
          child: TextField(
            controller: _title,
            autofocus: true,
            style: context.text.bodyLarge,
            textCapitalization: TextCapitalization.sentences,
            textInputAction: TextInputAction.done,
            onChanged: (_) => setState(() {}),
            onSubmitted: problem == null ? (_) => save() : null,
          ),
        ),
        if (problem != null) ...[
          const SizedBox(height: 6),
          StatusBanner(title: problem, kind: BannerKind.error),
        ],
        const SizedBox(height: 16),
        ButtonGroup(
          children: [
            AppButton(
              label: messages.listRenameAction,
              onPressed: problem == null ? save : null,
            ),
            AppButton(
              label: messages.commonCancel,
              kind: ButtonKind.outline,
              onPressed: () => Navigator.of(context).pop(),
            ),
          ],
        ),
      ],
    );
  }
}
