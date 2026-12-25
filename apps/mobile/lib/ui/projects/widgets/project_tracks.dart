import 'dart:async';

import 'package:go_router/go_router.dart';
import 'package:material_ui/material_ui.dart';
import 'package:provider/provider.dart';

import '../../../l10n/generated/messages.dart';
import '../../../repositories/outcome.dart';
import '../../../repositories/track.dart';
import '../../../repositories/track_repository.dart';
import '../../core/buttons.dart';
import '../../core/colors.dart';
import '../../core/formats.dart';
import '../../core/notices.dart';
import '../../core/page.dart';

const int _shown = 5;

class ProjectTracksSection extends StatefulWidget {
  const ProjectTracksSection(this.projectId, {super.key});

  final String projectId;

  @override
  State<ProjectTracksSection> createState() => _ProjectTracksSectionState();
}

class _ProjectTracksSectionState extends State<ProjectTracksSection> {
  Outcome<List<TrackEntry>>? _outcome;

  @override
  void initState() {
    super.initState();
    unawaited(_load());
  }

  Future<void> _load() async {
    final outcome = await context.read<TrackRepository>().ofProject(
      widget.projectId,
      _shown,
    );
    if (mounted) setState(() => _outcome = outcome);
  }

  @override
  Widget build(BuildContext context) {
    final messages = Messages.of(context);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        GroupTitle(messages.projectTracksTitle),
        ...switch (_outcome) {
          null => [MutedText(messages.commonLoading)],
          Failed() => [
            StatusBanner(
              title: messages.tracksLoadFailed,
              kind: BannerKind.error,
              action: messages.commonTryAgain,
              onAction: () {
                setState(() => _outcome = null);
                unawaited(_load());
              },
            ),
          ],
          Done(value: final entries) when entries.isEmpty => [
            MutedText(messages.projectTracksEmpty),
          ],
          Done(value: final entries) => [
            for (final entry in entries)
              ListTile(
                contentPadding: EdgeInsets.zero,
                title: Text(entry.content.title),
                subtitle: MutedText(
                  Formats.of(context).trackDate(entry.content.date),
                  style: context.text.bodySmall,
                ),
                onTap: () =>
                    context.go(withOrigin(context, '/tracks/${entry.id}')),
              ),
          ],
        },
        Align(
          alignment: AlignmentDirectional.centerStart,
          child: AppButton(
            label: messages.projectTracksSeeAll,
            kind: ButtonKind.text,
            onPressed: () => context.go('/tracks?project=${widget.projectId}'),
          ),
        ),
      ],
    );
  }
}
