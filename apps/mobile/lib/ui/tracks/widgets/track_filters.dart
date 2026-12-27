import 'dart:async';

import 'package:material_ui/material_ui.dart';
import 'package:provider/provider.dart';

import '../../../document/project.dart';
import '../../../l10n/generated/messages.dart';
import '../../../repositories/track.dart';
import '../../core/buttons.dart';
import '../../core/chips.dart';
import '../../core/choices.dart';
import '../../core/fields.dart';
import '../../core/sheets.dart';
import '../../projects/project_linking.dart';
import '../track_labels.dart';
import '../tracks_screen.dart';
import '../tracks_view_model.dart';

class TrackFilterBar extends StatelessWidget {
  const TrackFilterBar({super.key});

  @override
  Widget build(BuildContext context) {
    final messages = Messages.of(context);
    final model = context.watch<TracksViewModel>();
    final filter = model.filter;
    final project = model.projectOf(filter.projectId);
    Widget chip(String label, TrackFilter without) => RemovableChip(
      label: label,
      removeName: messages.tracksRemoveFilter(label),
      onRemoved: () => unawaited(model.show(without)),
    );
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Row(
          children: [
            const Expanded(child: _SearchField()),
            const SizedBox(width: 8),
            NamedIconButton(
              icon: Icons.tune,
              name: filter.active == 0
                  ? messages.tracksFilters
                  : messages.tracksActiveFilters(filter.active),
              onPressed: () => unawaited(
                showAppSheet<void>(
                  context,
                  title: messages.tracksFilters,
                  builder: (_) => ChangeNotifierProvider.value(
                    value: model,
                    child: const _FilterSheet(),
                  ),
                ),
              ),
            ),
          ],
        ),
        if (filter.active > 0) ...[
          const SizedBox(height: 8),
          Wrap(
            spacing: 8,
            runSpacing: 8,
            children: [
              if (filter.kind case final TrackKind kind)
                chip(
                  trackKindLabel(messages, kind),
                  _with(filter, kind: () => null),
                ),
              if (filter.technology case final String technology)
                chip(technology, _with(filter, technology: () => null)),
              if (filter.projectId != null)
                chip(
                  project == null
                      ? messages.trackProject
                      : projectName(messages, project),
                  _with(filter, projectId: () => null),
                ),
            ],
          ),
        ],
      ],
    );
  }
}

TrackFilter _with(
  TrackFilter filter, {
  TrackKind? Function()? kind,
  String? Function()? technology,
  String? Function()? projectId,
}) => TrackFilter(
  search: filter.search,
  kind: kind == null ? filter.kind : kind(),
  technology: technology == null ? filter.technology : technology(),
  projectId: projectId == null ? filter.projectId : projectId(),
);

class _SearchField extends StatefulWidget {
  const _SearchField();

  @override
  State<_SearchField> createState() => _SearchFieldState();
}

class _SearchFieldState extends State<_SearchField> {
  final TextEditingController _text = TextEditingController();

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    final search = context.watch<TracksViewModel>().search;
    if (search != _text.text) _text.text = search;
  }

  @override
  void dispose() {
    _text.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final messages = Messages.of(context);
    final model = context.read<TracksViewModel>();
    return Semantics(
      label: messages.tracksSearch,
      child: TextField(
        controller: _text,
        textInputAction: TextInputAction.search,
        onChanged: model.type,
        onSubmitted: model.find,
        decoration: InputDecoration(
          hintText: messages.tracksSearch,
          prefixIcon: const Icon(Icons.search),
        ),
      ),
    );
  }
}

class _FilterSheet extends StatelessWidget {
  const _FilterSheet();

  @override
  Widget build(BuildContext context) {
    final messages = Messages.of(context);
    final model = context.watch<TracksViewModel>();
    final filter = model.filter;
    final projects = model.projects ?? const <LibraryProject>[];
    final project = model.projectOf(filter.projectId);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        FieldBlock(
          label: messages.trackKind,
          child: ChoicePills<TrackKind?>(
            choices: [
              Choice(null, messages.tracksKindAll),
              for (final kind in TrackKind.values)
                Choice(kind, trackKindLabel(messages, kind)),
            ],
            selected: filter.kind,
            onSelected: (kind) =>
                unawaited(model.show(_with(filter, kind: () => kind))),
          ),
        ),
        PickerField(
          label: messages.trackTechnologies,
          value: filter.technology ?? messages.tracksAllTechnologies,
          onPressed: () async {
            final chosen = await showChoices<String>(
              context,
              title: messages.trackTechnologies,
              selected: filter.technology ?? '',
              choices: [
                Choice('', messages.tracksAllTechnologies),
                for (final name in model.technologies) Choice(name, name),
              ],
            );
            if (chosen == null) return;
            await model.show(
              _with(filter, technology: () => chosen.isEmpty ? null : chosen),
            );
          },
        ),
        PickerField(
          label: messages.trackProject,
          value: filter.projectId == null
              ? messages.tracksAllProjects
              : project == null
              ? messages.trackProject
              : projectName(messages, project),
          onPressed: () async {
            final chosen = await chooseProject(
              context,
              title: messages.trackProject,
              projects: projects,
              selected: filter.projectId ?? '',
              none: messages.tracksAllProjects,
            );
            if (chosen == null) return;
            await model.show(
              _with(filter, projectId: () => chosen.isEmpty ? null : chosen),
            );
          },
        ),
        ButtonGroup(
          children: [
            AppButton(
              label: messages.commonDone,
              onPressed: () => Navigator.of(context).pop(),
            ),
            if (filter.active > 0)
              AppButton(
                label: messages.tracksClearFilters,
                kind: ButtonKind.outline,
                onPressed: () =>
                    unawaited(model.show(TrackFilter(search: filter.search))),
              ),
          ],
        ),
      ],
    );
  }
}
