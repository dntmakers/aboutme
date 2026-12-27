import 'dart:async';

import 'package:go_router/go_router.dart';
import 'package:material_ui/material_ui.dart';
import 'package:provider/provider.dart';

import '../../../l10n/generated/messages.dart';
import '../../../repositories/track.dart';
import '../../core/app_state.dart';
import '../../core/buttons.dart';
import '../../core/chips.dart';
import '../../core/clamped_text.dart';
import '../../core/colors.dart';
import '../../core/formats.dart';
import '../../core/notices.dart';
import '../../core/page.dart';
import '../../projects/project_linking.dart';
import '../../projects/projects_screen.dart';
import '../track_labels.dart';
import '../tracks_view_model.dart';

const int _linksShown = 2;

class TrackList extends StatefulWidget {
  const TrackList({required this.entries, required this.onMenu, super.key});

  final List<TrackEntry> entries;
  final ValueChanged<TrackEntry> onMenu;

  @override
  State<TrackList> createState() => _TrackListState();
}

class _TrackListState extends State<TrackList> {
  final FocusNode _firstNew = FocusNode();
  String? _firstNewId;

  @override
  void dispose() {
    _firstNew.dispose();
    super.dispose();
  }

  Future<void> _more(TracksViewModel model) async {
    final first = await model.more();
    if (!mounted || first == null) return;
    setState(() => _firstNewId = first);
    WidgetsBinding.instance.addPostFrameCallback((_) {
      if (mounted) _firstNew.requestFocus();
    });
  }

  @override
  Widget build(BuildContext context) {
    final messages = Messages.of(context);
    final formats = Formats.of(context);
    final model = context.watch<TracksViewModel>();
    final months = <String, List<TrackEntry>>{};
    for (final entry in widget.entries) {
      final month = entry.content.date.substring(0, 7);
      months.putIfAbsent(month, () => []).add(entry);
    }
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        for (final entries in months.values) ...[
          GroupTitle(formats.trackMonth(entries.first.content.date)),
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
                for (final (index, entry) in entries.indexed) ...[
                  if (index > 0) const Divider(height: 1),
                  _TrackRow(
                    key: ValueKey(entry.id),
                    entry: entry,
                    focus: entry.id == _firstNewId ? _firstNew : null,
                    onMenu: () => widget.onMenu(entry),
                  ),
                ],
              ],
            ),
          ),
        ],
        if (model.moreFailed) ...[
          const SizedBox(height: 16),
          StatusBanner(
            title: messages.tracksLoadFailed,
            kind: BannerKind.error,
          ),
        ],
        if (model.hasMore) ...[
          const SizedBox(height: 16),
          Center(
            child: AppButton(
              label: model.isLoadingMore
                  ? messages.commonLoading
                  : messages.tracksShowMore,
              kind: ButtonKind.outline,
              needsConnection: true,
              isOffline: context.watch<AppState>().isOffline,
              onPressed: model.isLoadingMore
                  ? null
                  : () => unawaited(_more(model)),
            ),
          ),
        ],
      ],
    );
  }
}

class _TrackRow extends StatelessWidget {
  const _TrackRow({
    required this.entry,
    required this.focus,
    required this.onMenu,
    super.key,
  });

  final TrackEntry entry;
  final FocusNode? focus;
  final VoidCallback onMenu;

  @override
  Widget build(BuildContext context) {
    final messages = Messages.of(context);
    final model = context.watch<TracksViewModel>();
    final content = entry.content;
    final project = model.projectOf(content.projectId);
    return Row(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Expanded(
          child: MergeSemantics(
            child: InkWell(
              focusNode: focus,
              onTap: () => context.go('/tracks/${entry.id}'),
              child: Padding(
                padding: const EdgeInsets.fromLTRB(16, 12, 0, 12),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Wrap(
                      spacing: 8,
                      runSpacing: 4,
                      crossAxisAlignment: WrapCrossAlignment.center,
                      children: [
                        MutedText(
                          Formats.of(context).trackDay(content.date),
                          style: context.text.bodySmall,
                        ),
                        Tag(trackKindLabel(messages, content.kind)),
                      ],
                    ),
                    const SizedBox(height: 4),
                    ClampedText(content.title, style: context.text.titleMedium),
                    if (content.body.trim().isNotEmpty)
                      ClampedText(
                        content.body.trim(),
                        maxLines: 2,
                        style: context.text.bodyMedium?.copyWith(
                          color: context.colors.onSurfaceVariant,
                        ),
                      ),
                    if (content.technologies.isNotEmpty) ...[
                      const SizedBox(height: 6),
                      TechnologyChips(content.technologies),
                    ],
                    if (project != null)
                      _Detail(
                        Icons.folder_outlined,
                        projectName(messages, project),
                      ),
                    for (final link in content.links.take(_linksShown))
                      _Detail(Icons.link, trackLinkText(link)),
                    if (entry.isFromAssistant)
                      _Detail(
                        Icons.smart_toy_outlined,
                        messages.tracksByAssistant,
                      ),
                  ],
                ),
              ),
            ),
          ),
        ),
        NamedIconButton(
          icon: moreIcon(context),
          name: messages.tracksOptions(content.title),
          onPressed: onMenu,
        ),
      ],
    );
  }
}

class _Detail extends StatelessWidget {
  const _Detail(this.icon, this.text);

  final IconData icon;
  final String text;

  @override
  Widget build(BuildContext context) => Padding(
    padding: const EdgeInsets.only(top: 6),
    child: Row(
      children: [
        Icon(icon, size: 16),
        const SizedBox(width: 6),
        Expanded(
          child: Text(
            text,
            maxLines: 1,
            overflow: TextOverflow.ellipsis,
            style: context.text.bodySmall,
          ),
        ),
      ],
    ),
  );
}
