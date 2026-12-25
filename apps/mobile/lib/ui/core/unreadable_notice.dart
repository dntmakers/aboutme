import 'dart:async';

import 'package:material_ui/material_ui.dart';

import '../../l10n/generated/messages.dart';
import 'notices.dart';
import 'sheets.dart';

class UnreadableNotice extends StatelessWidget {
  const UnreadableNotice({
    required this.title,
    required this.text,
    required this.onClose,
    super.key,
  });

  final String title;
  final String? text;
  final Future<void> Function() onClose;

  @override
  Widget build(BuildContext context) {
    final messages = Messages.of(context);
    final text = this.text;
    return Padding(
      padding: const EdgeInsets.only(bottom: 16),
      child: StatusBanner(
        title: title,
        body: text == null ? null : messages.unreadableKept,
        kind: BannerKind.error,
        otherAction: text == null ? null : messages.resumeGoneCopy,
        onOtherAction: text == null
            ? null
            : () => unawaited(copyText(context, text)),
        action: messages.commonClose,
        onAction: () => unawaited(onClose()),
      ),
    );
  }
}
