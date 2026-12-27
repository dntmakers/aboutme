import 'dart:async';

import 'package:material_ui/material_ui.dart';
import 'package:provider/provider.dart';

import '../../document/json.dart';
import '../../document/project.dart';
import '../../document/project_additions.dart';
import '../../document/resume.dart';
import '../../editing/project_queue.dart';
import '../../l10n/generated/messages.dart';
import '../../repositories/outcome.dart';
import '../../repositories/project_repository.dart';
import '../../repositories/resume_repository.dart';
import '../../repositories/track.dart';
import '../../repositories/track_repository.dart';
import '../core/app_state.dart';
import '../core/buttons.dart';
import '../core/choices.dart';
import '../core/failure_text.dart';
import '../core/fields.dart';
import '../core/formats.dart';
import '../core/notices.dart';
import '../core/page.dart';
import '../core/sheets.dart';
import '../projects/project_linking.dart';
import 'tracks_screen.dart';
import 'tracks_view_model.dart';

Future<UnlinkedTrack?> showAddToProject(
  BuildContext context,
  TrackEntry entry,
) => Navigator.of(context, rootNavigator: true).push(
  MaterialPageRoute<UnlinkedTrack>(
    fullscreenDialog: true,
    builder: (_) => AddToProjectScreen(entry: entry),
  ),
);

class AddToProjectScreen extends StatefulWidget {
  const AddToProjectScreen({required this.entry, super.key});

  final TrackEntry entry;

  @override
  State<AddToProjectScreen> createState() => _AddToProjectScreenState();
}

class _AddToProjectScreenState extends State<AddToProjectScreen> {
  late final ProjectRepository _projects = context.read();
  ProjectQueue? _queue;
  bool _addsTechnologies = false;
  bool _addsText = false;
  String? _language;
  bool _isBusy = false;
  bool _wasSubmitted = false;
  String? _error;

  @override
  void initState() {
    super.initState();
    final resumes = context.read<ResumeRepository>();
    if (resumes.summaries == null) unawaited(resumes.load());
  }

  @override
  void dispose() {
    _close();
    super.dispose();
  }

  void _queueChanged() {
    if (mounted) setState(() {});
  }

  void _close() {
    final queue = _queue;
    if (queue == null) return;
    queue.removeListener(_queueChanged);
    _projects.release(queue.accepted.id);
  }

  Future<void> _choose() async {
    final messages = Messages.of(context);
    final chosen = await chooseProject(
      context,
      title: messages.trackProject,
      projects: _projects.projects ?? const [],
      selected: _queue?.accepted.id ?? '',
    );
    if (chosen == null || chosen == _queue?.accepted.id || !mounted) return;
    setState(() {
      _isBusy = true;
      _error = null;
    });
    _projects.retain(chosen);
    final outcome = await _projects.open(chosen);
    if (!mounted) {
      _projects.release(chosen);
      return;
    }
    switch (outcome) {
      case Done(:final value):
        _close();
        value.addListener(_queueChanged);
        setState(() {
          _queue = value;
          _addsTechnologies = false;
          _addsText = false;
          _language = null;
          _isBusy = false;
        });
      case Failed(:final failure):
        _projects.release(chosen);
        if (!mounted) return;
        setState(() {
          _isBusy = false;
          _error = failureText(
            messages,
            failure,
            fallback: messages.projectsProjectUnavailable,
          );
        });
    }
  }

  String _languageOf(LibraryProject project) {
    final chosen = _language;
    return chosen != null && project.text.containsKey(chosen)
        ? chosen
        : project.defaultLanguage;
  }

  String _description(LibraryProject project) =>
      project.textOf(_languageOf(project), 'description') +
      descriptionFromText(widget.entry.content.body);

  bool _technologiesFit(LibraryProject project, List<String> missing) =>
      project.technologies.length + missing.length <= maxTechnologies;

  Json _merged(LibraryProject project) {
    final content = project.content;
    final language = _languageOf(project);
    final missing = missingTechnologies(
      project,
      widget.entry.content.technologies,
    );
    return {
      ...content,
      if (_addsTechnologies)
        'technologies': [...project.technologies, ...missing],
      if (_addsText)
        'text': {
          ...asJson(content['text']),
          language: {
            ...?project.text[language],
            'description': _description(project),
          },
        },
    };
  }

  Future<void> _add() async {
    final queue = _queue;
    setState(() => _wasSubmitted = true);
    if (queue == null) return;
    final messages = Messages.of(context);
    final navigator = Navigator.of(context);
    final tracks = context.read<TrackRepository>();
    final project = queue.accepted;
    setState(() {
      _isBusy = true;
      _error = null;
    });
    if (_addsTechnologies || _addsText) {
      final outcome = await _projects.replace(project.id, _merged);
      if (outcome case Failed(:final failure)) {
        if (!mounted) return;
        setState(() {
          _isBusy = false;
          _error = failure.code == unsentChangesCode
              ? messages.trackProjectUnsent
              : failure.kind == FailureKind.changed
              ? messages.trackAddProjectChanged
              : failure.code == 'public_state_busy'
              ? messages.commonBusySoon
              : failureText(messages, failure);
        });
        return;
      }
    }
    final entry = tracks.find(widget.entry.id) ?? widget.entry;
    final linked = await tracks.replace(
      entry,
      entry.content.linkedTo(project.id),
    );
    final name = projectName(messages, project);
    if (linked is Failed) {
      navigator.pop(
        UnlinkedTrack(
          entryId: entry.id,
          projectId: project.id,
          projectName: name,
          isNewProject: false,
        ),
      );
      return;
    }
    if (mounted) showNotice(context, messages.trackAddDone(name));
    navigator.pop();
  }

  @override
  Widget build(BuildContext context) {
    final messages = Messages.of(context);
    final queue = _queue;
    final isUnsent =
        queue != null && (queue.hasWork || queue.conflicts.isNotEmpty);
    final project = queue?.accepted;
    return AppPage(
      title: messages.tracksAddToProject,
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
        label: messages.trackAddAction,
        isBusy: _isBusy,
        needsConnection: true,
        isOffline: context.watch<AppState>().isOffline,
        disabledReason: isUnsent ? messages.trackProjectUnsent : null,
        onPressed: _isBusy || isUnsent ? null : () => unawaited(_add()),
      ),
      children: [
        PickerField(
          label: messages.trackProject,
          value: project == null ? '' : projectName(messages, project),
          error: _wasSubmitted && project == null
              ? messages.commonRequired
              : null,
          onPressed: _isBusy ? null : () => unawaited(_choose()),
        ),
        if (project != null) ..._additions(context, project),
      ],
    );
  }

  List<Widget> _additions(BuildContext context, LibraryProject project) {
    final messages = Messages.of(context);
    final formats = Formats.of(context);
    final content = widget.entry.content;
    final missing = missingTechnologies(project, content.technologies);
    final fits = _technologiesFit(project, missing);
    final textFits = descriptionFits(_description(project));
    final language = _languageOf(project);
    final published = [
      for (final summary
          in context.watch<ResumeRepository>().summaries ??
              const <ResumeSummary>[])
        if (summary.metadata.isPublic &&
            project.linkedResumeIds.contains(summary.id))
          summary,
    ].length;
    return [
      if (missing.isNotEmpty)
        SwitchRow(
          label: messages.trackAddMissing(missing.join(', ')),
          value: _addsTechnologies && fits,
          error: fits
              ? null
              : messages.trackAddTechnologiesFull(maxTechnologies),
          onChanged: fits && !_isBusy
              ? (value) => setState(() => _addsTechnologies = value)
              : null,
        ),
      if (content.body.trim().isNotEmpty) ...[
        SwitchRow(
          label: messages.trackAddAppend,
          value: _addsText && textFits,
          error: textFits ? null : messages.trackAddTooLong,
          onChanged: textFits && !_isBusy
              ? (value) => setState(() => _addsText = value)
              : null,
        ),
        if (project.text.length > 1) ...[
          const SizedBox(height: 12),
          PickerField(
            label: messages.trackAddLanguage,
            value: formats.languageName(language),
            onPressed: () => unawaited(_chooseLanguage(project, language)),
          ),
        ],
      ],
      if ((_addsTechnologies || _addsText) && published > 0) ...[
        const SizedBox(height: 12),
        StatusBanner(title: messages.trackAddPublic(published)),
      ],
    ];
  }

  Future<void> _chooseLanguage(LibraryProject project, String selected) async {
    final formats = Formats.of(context);
    final chosen = await showChoices<String>(
      context,
      title: formats.messages.trackAddLanguage,
      selected: selected,
      choices: [
        for (final code in [
          project.defaultLanguage,
          ...project.text.keys.where((code) => code != project.defaultLanguage),
        ])
          Choice(code, formats.languageName(code)),
      ],
    );
    if (chosen != null && mounted) setState(() => _language = chosen);
  }
}
