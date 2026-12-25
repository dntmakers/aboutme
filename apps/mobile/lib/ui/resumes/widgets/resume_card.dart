import 'package:material_ui/material_ui.dart';

import '../../../document/resume.dart';
import '../../../editing/resume_queue.dart';
import '../../../l10n/generated/messages.dart';
import '../../core/buttons.dart';
import '../../core/clamped_text.dart';
import '../../core/colors.dart';
import '../../core/formats.dart';
import '../../core/page.dart';
import '../../core/status.dart';

class ResumeCard extends StatelessWidget {
  const ResumeCard({
    required this.summary,
    required this.saveState,
    required this.holdsRename,
    required this.showsPending,
    required this.onOpen,
    required this.onPending,
    required this.onMore,
    required this.onRetry,
    super.key,
  });

  final ResumeSummary summary;
  final SaveState? saveState;
  final bool holdsRename;
  final bool showsPending;
  final VoidCallback onOpen;
  final VoidCallback onPending;
  final VoidCallback onMore;
  final VoidCallback onRetry;

  @override
  Widget build(BuildContext context) {
    final messages = Messages.of(context);
    final metadata = summary.metadata;
    final pending = metadata.pendingChangeCount;
    final state = saveState;
    return PaperCard(
      minHeight: 112,
      onPressed: onOpen,
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                ClampedText(
                  metadata.title,
                  maxLines: 2,
                  locale: Locale(metadata.lng),
                  style: context.text.titleMedium?.copyWith(
                    color: context.brand.paperInk,
                  ),
                ),
                const SizedBox(height: 4),
                Text(
                  messages.listUpdated(
                    Formats.of(context).relative(metadata.updatedAt),
                  ),
                  style: context.text.bodySmall?.copyWith(
                    color: context.brand.paperMuted,
                  ),
                ),
                const SizedBox(height: 8),
                if (metadata.isPublic)
                  PublicLink(slug: metadata.slug!, onPaper: true)
                else
                  const StateMark(StateMarkKind.draft, onPaper: true),
                if (state != null) ...[
                  const SizedBox(height: 8),
                  StateMark(markOf(state), onPaper: true),
                ],
                if (showsPending && pending > 0) ...[
                  const SizedBox(height: 8),
                  _PaperPill(
                    label: messages.listPending(pending),
                    name: messages.listPendingName(pending, metadata.title),
                    onPressed: onPending,
                  ),
                ],
                if (holdsRename) ...[
                  const SizedBox(height: 8),
                  Text(
                    messages.listRenameHeld,
                    style: context.text.bodyMedium?.copyWith(
                      color: AboutmeStatusColors.paperError,
                    ),
                  ),
                  _PaperPill(
                    label: messages.commonTryAgain,
                    onPressed: onRetry,
                  ),
                ],
              ],
            ),
          ),
          NamedIconButton(
            icon: moreIcon(context),
            name: messages.listMoreActions(metadata.title),
            color: context.brand.paperMuted,
            onPressed: onMore,
          ),
        ],
      ),
    );
  }
}

class _PaperPill extends StatelessWidget {
  const _PaperPill({required this.label, required this.onPressed, this.name});

  final String label;
  final String? name;
  final VoidCallback onPressed;

  @override
  Widget build(BuildContext context) => Semantics(
    button: true,
    label: name ?? label,
    excludeSemantics: true,
    onTap: onPressed,
    child: Material(
      type: MaterialType.transparency,
      child: InkWell(
        customBorder: const StadiumBorder(),
        onTap: onPressed,
        child: ConstrainedBox(
          constraints: const BoxConstraints(minHeight: 48, minWidth: 48),
          child: Center(
            widthFactor: 1,
            heightFactor: 1,
            child: DecoratedBox(
              decoration: ShapeDecoration(
                shape: StadiumBorder(
                  side: BorderSide(color: context.brand.paperInk, width: 1.5),
                ),
              ),
              child: Padding(
                padding: const EdgeInsets.symmetric(
                  horizontal: 14,
                  vertical: 6,
                ),
                child: Text(
                  label,
                  style: context.text.labelLarge?.copyWith(
                    color: context.brand.paperInk,
                  ),
                ),
              ),
            ),
          ),
        ),
      ),
    ),
  );
}
