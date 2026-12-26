import 'dart:async';

import 'package:go_router/go_router.dart';
import 'package:material_ui/material_ui.dart';
import 'package:provider/provider.dart';

import '../../document/fields.dart';
import '../../document/project.dart';
import '../../document/resume.dart';
import '../../editing/intents.dart';
import '../../l10n/generated/messages.dart';
import '../../repositories/outcome.dart';
import '../../repositories/project_repository.dart';
import '../../repositories/resume_repository.dart';
import '../core/app_state.dart';
import '../core/buttons.dart';
import '../core/colors.dart';
import '../core/failure_text.dart';
import '../core/fields.dart';
import '../core/notices.dart';
import '../core/page.dart';
import '../core/sheets.dart';
import 'project_linking.dart';

Future<void> showNewProject(BuildContext context) => showAppSheet<void>(
  context,
  title: Messages.of(context).projectsCreateTitle,
  builder: (_) => const _NewProject(),
);

class _NewProject extends StatefulWidget {
  const _NewProject();

  @override
  State<_NewProject> createState() => _NewProjectState();
}

class _NewProjectState extends State<_NewProject> {
  final Set<String> _checked = {};
  String _name = '';
  bool _isBusy = false;
  bool _wasSubmitted = false;
  String? _error;
  final FocusNode _nameFocus = FocusNode();

  bool get _isValid {
    final name = _name.trim();
    return name.isNotEmpty && codePoints(name) <= maxProjectNameLength;
  }

  @override
  void dispose() {
    _nameFocus.dispose();
    super.dispose();
  }

  @override
  void initState() {
    super.initState();
    unawaited(_load());
  }

  Future<void> _load() async {
    await context.read<ResumeRepository>().load();
    if (mounted) setState(() {});
  }

  Future<void> _create(List<ResumeSummary> resumes) async {
    setState(() => _wasSubmitted = true);
    if (!_isValid) return focusField(_nameFocus);
    final messages = Messages.of(context);
    final router = GoRouter.of(context);
    final projects = context.read<ProjectRepository>();
    final repository = context.read<ResumeRepository>();
    final state = context.read<AppState>();
    setState(() {
      _isBusy = true;
      _error = null;
    });
    final outcome = await projects.create(
      name: _name.trim(),
      language: state.language.name,
    );
    if (outcome case Failed(:final failure)) {
      if (!mounted) return;
      setState(() {
        _isBusy = false;
        _error = failure.code == 'project_limit'
            ? messages.projectsLimitReached(maxProjects)
            : failureText(
                messages,
                failure,
                fallback: messages.projectsTryAgain,
              );
      });
      return;
    }
    final project = (outcome as Done<LibraryProject>).value;
    final refused = <String>[];
    for (final summary in resumes) {
      if (!_checked.contains(summary.id)) continue;
      final opened = await repository.open(summary.id);
      final linked = switch (opened) {
        Done(:final value) => await linkToResume(
          value,
          ProjectLink(project.id),
          project.id,
        ),
        Failed() => null,
      };
      if (linked == null) refused.add(summary.metadata.title);
    }
    if (_checked.isNotEmpty) await projects.load();
    if (!mounted) return;
    if (refused.isNotEmpty) {
      showNotice(context, messages.projectsNotLinked(refused.join(', ')));
    }
    leaveRoute(context);
    router.go('/projects/${project.id}');
  }

  @override
  Widget build(BuildContext context) {
    final messages = Messages.of(context);
    final resumes =
        context.read<ResumeRepository>().summaries ?? const <ResumeSummary>[];
    final published = resumes
        .where((item) => item.metadata.isPublic && _checked.contains(item.id))
        .length;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        CommitField(
          label: messages.projectsNameLabel,
          value: _name,
          focusNode: _nameFocus,
          isRequired: true,
          isLast: true,
          isEnabled: !_isBusy,
          capitalization: TextCapitalization.sentences,
          error: _wasSubmitted && !_isValid
              ? messages.projectsCreateInvalid
              : null,
          onChanged: (value) => setState(() => _name = value),
        ),
        if (resumes.isNotEmpty) ...[
          Text(messages.projectsShowOnResumes, style: context.text.labelMedium),
          for (final summary in resumes)
            CheckboxListTile(
              contentPadding: EdgeInsets.zero,
              controlAffinity: ListTileControlAffinity.leading,
              title: Text(summary.metadata.title),
              subtitle: MutedText(
                summary.metadata.isPublic
                    ? messages.projectsPublicMark
                    : messages.projectsDraftMark,
              ),
              value: _checked.contains(summary.id),
              onChanged: _isBusy
                  ? null
                  : (value) => setState(
                      () => value ?? false
                          ? _checked.add(summary.id)
                          : _checked.remove(summary.id),
                    ),
            ),
          if (published > 1)
            MutedText(
              '${messages.projectsSharedPublic} '
              '${messages.projectsSharedReader}',
            ),
        ],
        if (_error case final String error) ...[
          const SizedBox(height: 12),
          StatusBanner(title: error, kind: BannerKind.error),
        ],
        const SizedBox(height: 16),
        ButtonGroup(
          children: [
            AppButton(
              label: _isBusy
                  ? messages.projectsWorking
                  : messages.projectsCreate,
              isBusy: _isBusy,
              needsConnection: true,
              isOffline: context.watch<AppState>().isOffline,
              onPressed: _isBusy
                  ? null
                  : () => unawaited(
                      SheetGuard.run(context, () => _create(resumes)),
                    ),
            ),
            AppButton(
              label: messages.commonCancel,
              kind: ButtonKind.outline,
              onPressed: _isBusy ? null : () => Navigator.of(context).pop(),
            ),
          ],
        ),
      ],
    );
  }
}
