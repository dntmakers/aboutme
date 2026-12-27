import 'dart:async';

import 'package:material_ui/material_ui.dart';
import 'package:provider/provider.dart';

import '../../document/document_view.dart';
import '../../document/json.dart';
import '../../document/project.dart';
import '../../document/resume.dart';
import '../../editing/intents.dart';
import '../../editing/resume_queue.dart';
import '../../l10n/generated/messages.dart';
import '../../repositories/project_repository.dart';
import '../../repositories/resume_repository.dart';
import '../core/buttons.dart';
import '../core/page.dart';
import '../core/sheets.dart';

String projectName(Messages messages, LibraryProject project) =>
    project.name.trim().isEmpty ? messages.projectsUntitled : project.name;

String publicResumeTitles(ResumeRepository resumes, Iterable<String> ids) => [
  for (final summary in resumes.summaries ?? const <ResumeSummary>[])
    if (summary.metadata.isPublic && ids.contains(summary.id))
      summary.metadata.title,
].join(', ');

bool showsOnOtherPublicResume(
  ResumeRepository resumes,
  LibraryProject project,
  String resumeId,
) {
  bool isPublic(String id) =>
      resumes.summaries?.any(
        (summary) => summary.id == id && summary.metadata.isPublic,
      ) ??
      false;
  return isPublic(resumeId) &&
      project.linkedResumeIds.any((id) => id != resumeId && isPublic(id));
}

Future<bool> confirmSharedProject(
  BuildContext context,
  LibraryProject project,
  String resumeId,
) async {
  final resumes = context.read<ResumeRepository>();
  if (!showsOnOtherPublicResume(resumes, project, resumeId)) return true;
  final messages = Messages.of(context);
  return showConfirm(
    context,
    title: projectName(messages, project),
    paragraphs: [messages.projectsSharedPublic, messages.projectsSharedReader],
    action: messages.projectsAddAnyway,
    needsConnection: false,
    onConfirm: () async => const ActionDone(),
  );
}

Future<EntryLocation?> linkToResume(
  ResumeQueue queue,
  EditIntent intent,
  String projectId,
) async {
  queue.edit(intent);
  await queue.settle();
  return linkedEntry(queue.accepted.document, projectId);
}

EntryLocation? matchingEntry(Json document, LibraryProject project) {
  final names = {
    for (final language in project.text.keys)
      project.textOf(language, 'name').trim().toLowerCase(),
  }..remove('');
  final links = {project.repositoryUrl, project.demoUrl}..remove('');
  for (final section in placedSections(document)) {
    if (section.type != 'project') continue;
    for (final entry in section.entries) {
      if (entry['projectId'] != null) continue;
      final title = (entry['title'] as String? ?? '').trim().toLowerCase();
      if (names.contains(title) || links.contains(entry['link'])) {
        return EntryLocation(sectionKey: section.key, entry: entry);
      }
    }
  }
  return null;
}

Future<LibraryProject?> pickProject(
  BuildContext context, {
  required String title,
  Set<String> without = const {},
}) => showAppSheet<LibraryProject>(
  context,
  title: title,
  builder: (_) => _ProjectPicker(without: without),
);

class _ProjectPicker extends StatefulWidget {
  const _ProjectPicker({required this.without});

  final Set<String> without;

  @override
  State<_ProjectPicker> createState() => _ProjectPickerState();
}

class _ProjectPickerState extends State<_ProjectPicker> {
  bool _isLoading = true;

  @override
  void initState() {
    super.initState();
    unawaited(_load());
  }

  Future<void> _load() async {
    setState(() => _isLoading = true);
    await context.read<ProjectRepository>().load();
    if (mounted) setState(() => _isLoading = false);
  }

  @override
  Widget build(BuildContext context) {
    final messages = Messages.of(context);
    final projects = context.read<ProjectRepository>().projects;
    if (projects == null) {
      return _isLoading
          ? MutedText(messages.projectsLoading)
          : Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                Text(messages.projectsUnavailable),
                const SizedBox(height: 12),
                AppButton(
                  label: messages.commonTryAgain,
                  kind: ButtonKind.outline,
                  onPressed: () => unawaited(_load()),
                ),
              ],
            );
    }
    final offered = [
      for (final project in projects)
        if (!widget.without.contains(project.id)) project,
    ];
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        if (offered.isEmpty) MutedText(messages.projectsEmpty),
        for (final project in offered)
          AppRow(
            title: projectName(messages, project),
            icon: Icons.folder_outlined,
            lines: [
              if (project.textOf(project.defaultLanguage, 'role').isNotEmpty)
                project.textOf(project.defaultLanguage, 'role'),
            ],
            onPressed: () => Navigator.of(context).pop(project),
          ),
      ],
    );
  }
}
