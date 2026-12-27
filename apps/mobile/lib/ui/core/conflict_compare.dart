import 'dart:async';

import 'package:material_ui/material_ui.dart';

import '../../document/rich_text.dart';
import '../../l10n/generated/messages.dart';
import 'buttons.dart';
import 'marked_values.dart';
import 'sheets.dart';

class ConflictCompare extends StatelessWidget {
  const ConflictCompare({
    required this.latest,
    required this.yours,
    this.isRich = false,
    super.key,
  });

  final String latest;
  final String yours;
  final bool isRich;

  @override
  Widget build(BuildContext context) {
    final messages = Messages.of(context);
    final labels = (
      first: messages.conflictLatest,
      second: messages.conflictYours,
    );
    final copied = isRich ? RichTextDocument.parse(yours).plainText : yours;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        SelectionArea(
          child: isRich
              ? RichCompare(labels: labels, current: latest, proposed: yours)
              : WordCompare(labels: labels, current: latest, proposed: yours),
        ),
        if (copied.trim().isNotEmpty)
          Align(
            alignment: AlignmentDirectional.centerStart,
            child: AppButton(
              label: messages.conflictCopyYours,
              icon: Icons.copy,
              kind: ButtonKind.text,
              onPressed: () => unawaited(
                copyText(context, copied, message: messages.conflictCopied),
              ),
            ),
          ),
      ],
    );
  }
}
