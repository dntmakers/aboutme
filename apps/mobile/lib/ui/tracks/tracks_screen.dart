import 'dart:async';

import 'package:go_router/go_router.dart';
import 'package:material_ui/material_ui.dart';
import 'package:provider/provider.dart';

import '../../document/project.dart';
import '../../l10n/generated/messages.dart';
import '../../repositories/outcome.dart';
import '../../repositories/track.dart';
import '../core/app_state.dart';
import '../core/buttons.dart';
import '../core/choices.dart';
import '../core/failure_text.dart';
import '../core/notices.dart';
import '../core/page.dart';
import '../core/sheets.dart';
import '../projects/project_linking.dart';
import 'add_to_project_screen.dart';
import 'start_project_screen.dart';
import 'tracks_view_model.dart';
import 'widgets/track_draft_list.dart';
import 'widgets/track_filters.dart';
import 'widgets/track_list.dart';

class TracksScreen extends StatefulWidget {
  const TracksScreen({this.projectId, super.key});

  final String? projectId;

  @override
  State<TracksScreen> createState() => _TracksScreenState();
}

class _TracksScreenState extends State<TracksScreen> {
  late final TracksViewModel _model = TracksViewModel(
    context.read(),
    context.read(),
    context.read(),
    widget.projectId,
  );

  @override
  void didUpdateWidget(TracksScreen old) {
    super.didUpdateWidget(old);
    final projectId = widget.projectId;
    if (projectId != null && projectId != old.projectId) {
      unawaited(_model.show(TrackFilter(projectId: projectId)));
    }
  }

  @override
  void dispose() {
    _model.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) =>
      ChangeNotifierProvider.value(value: _model, child: const _Tracks());
}

class _Tracks extends StatelessWidget {
  const _Tracks();

  @override
  Widget build(BuildContext context) {
    final messages = Messages.of(context);
    final model = context.watch<TracksViewModel>();
    final isOffline = context.watch<AppState>().isOffline;
    final entries = model.entries;
    final limit = messages.tracksLimitReached(maxTrackEntries);
    return AppPage(
      onRefresh: model.refresh,
      children: [
        RootHeader(
          title: messages.tracksTitle,
          detail: entries == null
              ? null
              : messages.tracksCount(model.total, maxTrackEntries),
          action: AppButton(
            label: messages.tracksNew,
            icon: Icons.add,
            disabledReason: model.isFull ? limit : null,
            onPressed: model.isFull ? null : () => context.go('/tracks/new'),
          ),
        ),
        MutedText(messages.tracksLead),
        const SizedBox(height: 16),
        if (isOffline) ...[
          StatusBanner(title: messages.tracksOffline),
          const SizedBox(height: 16),
        ],
        ..._unlinked(context, model),
        if (model.drafts.isNotEmpty) TrackDraftList(drafts: model.drafts),
        if (entries != null && (model.total > 0 || !model.filter.isEmpty)) ...[
          const TrackFilterBar(),
          const SizedBox(height: 16),
        ],
        ..._content(context, model, isOffline: isOffline),
      ],
    );
  }

  static List<Widget> _unlinked(BuildContext context, TracksViewModel model) {
    final unlinked = model.unlinked;
    if (unlinked == null) return const [];
    final messages = Messages.of(context);
    return [
      StatusBanner(
        title: unlinked.isNewProject
            ? messages.trackToProjectLinkFailed(unlinked.projectName)
            : messages.trackAddLinkFailed,
        kind: BannerKind.error,
        action: messages.trackLinkAgain,
        onAction: model.isLinking
            ? null
            : () async {
                final isLinked = await model.linkAgain();
                if (!isLinked || !context.mounted) return;
                showNotice(
                  context,
                  messages.trackAddDone(unlinked.projectName),
                );
              },
      ),
      const SizedBox(height: 16),
    ];
  }

  static List<Widget> _content(
    BuildContext context,
    TracksViewModel model, {
    required bool isOffline,
  }) {
    final messages = Messages.of(context);
    final entries = model.entries;
    final failure = model.failure;
    if (entries == null) {
      if (isOffline) return const [];
      return [
        if (failure == null)
          SkeletonList(count: 3, height: 104, label: messages.commonLoading)
        else
          ErrorState(
            message: failureText(
              messages,
              failure,
              fallback: messages.tracksLoadFailed,
            ),
            action: messages.commonTryAgain,
            onAction: () => unawaited(model.refresh()),
          ),
      ];
    }
    return [
      if (failure != null && !isOffline) ...[
        StatusBanner(
          title: messages.tracksLoadFailed,
          kind: BannerKind.error,
          action: messages.commonTryAgain,
          onAction: () => unawaited(model.refresh()),
        ),
        const SizedBox(height: 16),
      ],
      if (entries.isEmpty && model.filter.isEmpty)
        EmptyState(
          title: messages.tracksEmptyTitle,
          body: messages.tracksEmptyLead,
          action: messages.tracksNew,
          onAction: isOffline ? null : () => context.go('/tracks/new'),
        )
      else if (entries.isEmpty)
        EmptyState(
          title: messages.tracksNoMatch,
          action: messages.tracksClearFilters,
          onAction: () => unawaited(model.show(const TrackFilter())),
        )
      else
        TrackList(
          entries: entries,
          onMenu: (entry) => unawaited(_menu(context, model, entry)),
        ),
    ];
  }

  static Future<void> _menu(
    BuildContext context,
    TracksViewModel model,
    TrackEntry entry,
  ) {
    final messages = Messages.of(context);
    final projects = model.projects ?? const <LibraryProject>[];
    final isOffline = context.read<AppState>().isOffline;
    final offline = isOffline ? messages.commonNeedsConnection : null;
    return showRowMenu(
      context,
      title: entry.content.title,
      items: [
        MenuItem(
          label: messages.tracksEdit,
          icon: Icons.edit_outlined,
          onSelected: () => context.go('/tracks/${entry.id}'),
        ),
        MenuItem(
          label: messages.tracksStartProject,
          icon: Icons.create_new_folder_outlined,
          disabledReason: projects.length >= maxProjects
              ? messages.tracksProjectLimit(maxProjects)
              : offline,
          onSelected: () => unawaited(
            showStartProject(
              context,
              entry,
            ).then((unlinked) => _settle(model, unlinked)),
          ),
        ),
        MenuItem(
          label: messages.tracksAddToProject,
          icon: Icons.drive_folder_upload_outlined,
          disabledReason: projects.isEmpty
              ? messages.tracksNoProjects
              : offline,
          onSelected: () => unawaited(
            showAddToProject(
              context,
              entry,
            ).then((unlinked) => _settle(model, unlinked)),
          ),
        ),
        MenuItem(
          label: messages.commonDelete,
          icon: Icons.delete_outline,
          isDestructive: true,
          disabledReason: offline,
          onSelected: () => unawaited(
            confirmDeleteTrack(context, entry, () => model.delete(entry)),
          ),
        ),
      ],
    );
  }

  static void _settle(TracksViewModel model, UnlinkedTrack? unlinked) {
    if (unlinked != null) model.unlinked = unlinked;
  }
}

Future<bool> confirmDeleteTrack(
  BuildContext context,
  TrackEntry entry,
  Future<Outcome<void>> Function() send,
) async {
  final messages = Messages.of(context);
  final isDeleted = await showConfirm(
    context,
    title: messages.trackDeleteTitle,
    paragraphs: [messages.trackDeleteBody(entry.content.title)],
    action: messages.commonDelete,
    kind: ButtonKind.destructive,
    onConfirm: () async => switch (await send()) {
      Done() || Failed(failure: Failure(kind: FailureKind.notFound)) =>
        const ActionDone(),
      Failed(failure: Failure(kind: FailureKind.changed)) => ActionFailed(
        messages.trackChanged,
      ),
      Failed(:final failure) => ActionFailed(
        failureText(messages, failure, fallback: messages.trackSaveFailed),
      ),
    },
  );
  if (isDeleted && context.mounted) showNotice(context, messages.tracksDeleted);
  return isDeleted;
}

Future<String?> chooseProject(
  BuildContext context, {
  required String title,
  required List<LibraryProject> projects,
  required String selected,
  String? none,
}) {
  final messages = Messages.of(context);
  return showChoices<String>(
    context,
    title: title,
    selected: selected,
    choices: [
      if (none != null) Choice('', none),
      for (final project in projects)
        Choice(project.id, projectName(messages, project)),
    ],
  );
}
