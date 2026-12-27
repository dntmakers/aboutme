import 'dart:async';

import 'package:go_router/go_router.dart';
import 'package:material_ui/material_ui.dart';
import 'package:provider/provider.dart';

import '../../../l10n/generated/messages.dart';
import '../../../repositories/track_draft.dart';
import '../../core/buttons.dart';
import '../../core/clamped_text.dart';
import '../../core/colors.dart';
import '../../core/formats.dart';
import '../../core/notices.dart';
import '../../core/page.dart';
import '../../core/sheets.dart';
import '../tracks_view_model.dart';

class TrackDraftList extends StatelessWidget {
  const TrackDraftList({required this.drafts, super.key});

  final List<TrackDraft> drafts;

  @override
  Widget build(BuildContext context) => Padding(
    padding: const EdgeInsets.only(bottom: 16),
    child: Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        GroupTitle(Messages.of(context).tracksOnDevice),
        Material(
          color: context.colors.surface,
          clipBehavior: Clip.antiAlias,
          shape: RoundedRectangleBorder(
            borderRadius: BorderRadius.circular(10),
            side: BorderSide(color: context.colors.outlineVariant),
          ),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              for (final (index, draft) in drafts.indexed) ...[
                if (index > 0) const Divider(height: 1),
                _DraftRow(key: ValueKey(draft.id), draft: draft),
              ],
            ],
          ),
        ),
      ],
    ),
  );
}

class _DraftRow extends StatelessWidget {
  const _DraftRow({required this.draft, super.key});

  final TrackDraft draft;

  void _open(BuildContext context) {
    if (draft.isUncertainCreate) {
      showNotice(context, Messages.of(context).tracksQueuedSaved);
      return;
    }
    context.go('/tracks/${draft.id}');
  }

  Future<void> _discard(BuildContext context) {
    final messages = Messages.of(context);
    final model = context.read<TracksViewModel>();
    return showConfirm(
      context,
      title: messages.trackDiscardTitle,
      paragraphs: const [],
      action: messages.trackDraftDiscard,
      cancel: messages.trackKeepEditing,
      kind: ButtonKind.destructive,
      needsConnection: false,
      onConfirm: () async {
        await model.discard(draft);
        return const ActionDone();
      },
    );
  }

  @override
  Widget build(BuildContext context) {
    final messages = Messages.of(context);
    final title = draft.content.title.trim();
    final name = title.isEmpty ? messages.tracksUntitled : title;
    final needsReview = draft.problem != null;
    return Row(
      children: [
        Expanded(
          child: MergeSemantics(
            child: InkWell(
              onTap: () => _open(context),
              child: Padding(
                padding: const EdgeInsets.fromLTRB(16, 12, 0, 12),
                child: Row(
                  children: [
                    Icon(
                      needsReview
                          ? Icons.error_outline
                          : draft.isQueued
                          ? Icons.schedule
                          : Icons.edit_outlined,
                      size: 20,
                      color: needsReview ? context.colors.error : null,
                    ),
                    const SizedBox(width: 12),
                    Expanded(
                      child: Column(
                        crossAxisAlignment: CrossAxisAlignment.start,
                        children: [
                          ClampedText(name, style: context.text.titleMedium),
                          MutedText(
                            [
                              if (needsReview)
                                messages.tracksNeedsReview
                              else if (draft.isQueued)
                                messages.tracksQueued
                              else
                                messages.tracksDraft,
                              Formats.of(context).trackDay(draft.content.date),
                            ].join(' · '),
                            style: context.text.bodySmall,
                          ),
                        ],
                      ),
                    ),
                  ],
                ),
              ),
            ),
          ),
        ),
        NamedIconButton(
          icon: Icons.delete_outline,
          name: '${messages.trackDraftDiscard}: $name',
          onPressed: () => unawaited(_discard(context)),
        ),
      ],
    );
  }
}
