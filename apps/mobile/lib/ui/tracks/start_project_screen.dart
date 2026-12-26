import 'dart:async';

import 'package:go_router/go_router.dart';
import 'package:material_ui/material_ui.dart';
import 'package:provider/provider.dart';

import '../../document/fields.dart';
import '../../document/project.dart';
import '../../document/project_additions.dart';
import '../../l10n/generated/messages.dart';
import '../../repositories/outcome.dart';
import '../../repositories/project_repository.dart';
import '../../repositories/track.dart';
import '../../repositories/track_repository.dart';
import '../core/app_state.dart';
import '../core/buttons.dart';
import '../core/chips.dart';
import '../core/choices.dart';
import '../core/failure_text.dart';
import '../core/fields.dart';
import '../core/notices.dart';
import '../core/page.dart';
import '../core/sheets.dart';
import '../projects/project_linking.dart';
import 'track_labels.dart';
import 'tracks_view_model.dart';

Future<UnlinkedTrack?> showStartProject(
  BuildContext context,
  TrackEntry entry,
) => Navigator.of(context, rootNavigator: true).push(
  MaterialPageRoute<UnlinkedTrack>(
    fullscreenDialog: true,
    builder: (_) => StartProjectScreen(entry: entry),
  ),
);

class StartProjectScreen extends StatefulWidget {
  const StartProjectScreen({required this.entry, super.key});

  final TrackEntry entry;

  @override
  State<StartProjectScreen> createState() => _StartProjectScreenState();
}

class _StartProjectScreenState extends State<StartProjectScreen> {
  late String _name = widget.entry.content.title;
  late List<String> _technologies = widget.entry.content.technologies;
  String _typedTechnology = '';
  late bool _useText = _hasText;
  String _repositoryUrl = '';
  String _demoUrl = '';
  bool _isBusy = false;
  bool _wasSubmitted = false;
  Set<String> _refused = const {};
  String? _error;
  final FocusNode _nameFocus = FocusNode();

  @override
  void dispose() {
    _nameFocus.dispose();
    super.dispose();
  }

  bool get _hasText => widget.entry.content.body.trim().isNotEmpty;

  bool get _textFits =>
      descriptionFits(descriptionFromText(widget.entry.content.body));

  bool get _isNameValid {
    final name = _name.trim();
    return name.isNotEmpty && codePoints(name) <= maxProjectNameLength;
  }

  Future<void> _create() async {
    setState(() {
      _wasSubmitted = true;
      _technologies = addChips(
        _technologies,
        _typedTechnology,
        maxCount: maxTechnologies,
        maxLength: maxTechnologyLength,
      ).values;
    });
    if (!_isNameValid) return focusField(_nameFocus);
    final messages = Messages.of(context);
    final router = GoRouter.of(context);
    final state = context.read<AppState>();
    final tracks = context.read<TrackRepository>();
    final projects = context.read<ProjectRepository>();
    setState(() {
      _isBusy = true;
      _refused = const {};
      _error = null;
    });
    final created = await projects.createFrom(
      projectFromText(
        name: _name,
        language: state.language.name,
        technologies: _technologies,
        text: _useText ? widget.entry.content.body : '',
        repositoryUrl: _repositoryUrl,
        demoUrl: _demoUrl,
      ),
    );
    if (created case Failed(:final failure)) {
      if (!mounted) return;
      setState(() {
        _isBusy = false;
        if (failure.code == 'document_invalid') {
          _refused = {
            for (final issue in failure.issues)
              for (final field in const [
                'name',
                'description',
                'technologies',
                'repositoryUrl',
                'demoUrl',
              ])
                if (issue.path.contains(field)) field,
          };
        }
        if (_refused.isEmpty) {
          _error = failure.code == 'project_limit'
              ? messages.trackToProjectLimit(maxProjects)
              : failureText(messages, failure);
        }
      });
      if (_refused.contains('name')) focusField(_nameFocus);
      return;
    }
    final project = (created as Done<LibraryProject>).value;
    final entry = tracks.find(widget.entry.id) ?? widget.entry;
    final linked = await tracks.replace(
      entry,
      entry.content.linkedTo(project.id),
    );
    if (!mounted) return;
    if (linked is Failed) {
      leaveRoute(
        context,
        UnlinkedTrack(
          entryId: entry.id,
          projectId: project.id,
          projectName: projectName(messages, project),
          isNewProject: true,
        ),
      );
      return;
    }
    leaveRoute(context);
    router.go('/projects/${project.id}');
  }

  @override
  Widget build(BuildContext context) {
    final messages = Messages.of(context);
    String? refused(String field) =>
        _refused.contains(field) ? messages.editorIssueGeneric : null;
    return AppPage(
      title: messages.tracksStartProject,
      isForm: true,
      leading: const CloseLeading(),
      canPop: !_isBusy,
      result: _error == null
          ? null
          : StatusBanner(
              title: _error!,
              kind: BannerKind.error,
              onClose: () => setState(() => _error = null),
            ),
      bottom: AppButton(
        label: messages.trackToProjectCreate,
        isBusy: _isBusy,
        needsConnection: true,
        isOffline: context.watch<AppState>().isOffline,
        onPressed: _isBusy ? null : () => unawaited(_create()),
      ),
      children: [
        MutedText(messages.trackToProjectLead),
        const SizedBox(height: 16),
        CommitField(
          label: messages.trackToProjectName,
          value: _name,
          focusNode: _nameFocus,
          isRequired: true,
          isEnabled: !_isBusy,
          error: _wasSubmitted && !_isNameValid
              ? messages.projectsCreateInvalid
              : refused('name'),
          onChanged: (value) => setState(() => _name = value),
        ),
        ChipInput(
          label: messages.projectsTechnologies,
          values: _technologies,
          hint:
              refused('technologies') ?? messages.projectTechnologiesHintTouch,
          maxCount: maxTechnologies,
          maxLength: maxTechnologyLength,
          fullMessage: messages.projectsTechnologiesFull(maxTechnologies),
          tooLongMessage: messages.projectsTechnologyTooLong(
            maxTechnologyLength,
          ),
          removeName: messages.projectsRemoveTechnology,
          onTyped: (value) => _typedTechnology = value,
          onChanged: (values) => setState(() => _technologies = values),
        ),
        SwitchRow(
          label: messages.trackToProjectUseText,
          value: _useText && _textFits,
          error: _hasText && !_textFits
              ? messages.trackAddTooLong
              : refused('description'),
          onChanged: _hasText && _textFits
              ? (value) => setState(() => _useText = value)
              : null,
        ),
        const SizedBox(height: 16),
        _linkPicker(
          messages.projectsRepositoryUrl,
          _repositoryUrl,
          refused('repositoryUrl'),
          (url) => _repositoryUrl = url,
        ),
        _linkPicker(
          messages.projectsDemoUrl,
          _demoUrl,
          refused('demoUrl'),
          (url) => _demoUrl = url,
        ),
      ],
    );
  }

  Widget _linkPicker(
    String label,
    String selected,
    String? error,
    void Function(String url) use,
  ) {
    final messages = Messages.of(context);
    final links = widget.entry.content.links;
    final link = links.where((item) => item.url == selected).firstOrNull;
    return PickerField(
      label: label,
      value: link == null ? messages.trackToProjectNoLink : trackLinkText(link),
      error: error,
      onPressed: () async {
        final chosen = await showChoices<String>(
          context,
          title: label,
          selected: selected,
          choices: [
            Choice('', messages.trackToProjectNoLink),
            for (final link in links)
              Choice(link.url, trackLinkText(link), name: link.url),
          ],
        );
        if (chosen != null && mounted) setState(() => use(chosen));
      },
    );
  }
}
