import 'dart:async';

import 'package:material_ui/material_ui.dart';
import 'package:provider/provider.dart';

import '../../../document/fields.dart';
import '../../../document/project.dart';
import '../../../l10n/generated/messages.dart';
import '../../core/app_state.dart';
import '../../core/buttons.dart';
import '../../core/choices.dart';
import '../../core/colors.dart';
import '../../core/device_services.dart';
import '../../core/fields.dart';
import '../../core/formats.dart';
import '../../core/page.dart';
import '../../core/sheets.dart';
import '../../core/status.dart';
import '../../entry/text_screen.dart';
import '../../resume/field_labels.dart';
import '../project_view_model.dart';

const int _counterFrom = 20;

String? counterHint(Messages messages, String value, int limit) {
  final count = codePoints(value.trim());
  return count >= limit - _counterFrom
      ? messages.projectsCounter(count, limit)
      : null;
}

class ProjectMark extends StatelessWidget {
  const ProjectMark({super.key});

  @override
  Widget build(BuildContext context) =>
      StateMark(markOf(context.watch<ProjectViewModel>().saveState));
}

class ProjectTexts extends StatelessWidget {
  const ProjectTexts({super.key});

  @override
  Widget build(BuildContext context) {
    final messages = Messages.of(context);
    final model = context.watch<ProjectViewModel>();
    final project = model.project;
    final language = model.language;
    final path = ['text', language, 'description'];
    final issue = model.issueAt(path);
    Widget field(String name, String label, int limit, {int maxLines = 1}) =>
        _TextField(
          key: ValueKey('$language.$name'),
          language: language,
          field: name,
          label: label,
          limit: limit,
          maxLines: maxLines,
        );
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        GroupTitle(messages.projectsTextSection),
        const _LanguageTabs(),
        const SizedBox(height: 16),
        field('name', messages.projectsFieldsName, maxProjectNameLength),
        field('role', messages.projectsFieldsRole, maxProjectRoleLength),
        field(
          'summary',
          messages.projectsFieldsSummary,
          maxProjectSummaryLength,
          maxLines: 4,
        ),
        field(
          'outcome',
          messages.projectsFieldsOutcome,
          maxProjectOutcomeLength,
          maxLines: 6,
        ),
        RichTextField(
          isMarked: model.conflictsAt(path),
          error: issue == null ? null : issueText(messages, issue),
          target: TextTarget(
            label: messages.projectsFieldsDescription,
            source: project.textOf(language, 'description'),
            locale: Locale(language),
            mark: ChangeNotifierProvider.value(
              value: model,
              child: const ProjectMark(),
            ),
            onCommit: (value) => model.edit(path, value),
            onEditOnWeb: () => unawaited(
              context.read<DeviceServices>().openInBrowser(
                context.read<AppState>().info.web(
                  '/app/projects/${model.projectId}',
                ),
              ),
            ),
          ),
        ),
      ],
    );
  }
}

class _TextField extends StatefulWidget {
  const _TextField({
    required this.language,
    required this.field,
    required this.label,
    required this.limit,
    required this.maxLines,
    super.key,
  });

  final String language;
  final String field;
  final String label;
  final int limit;
  final int maxLines;

  @override
  State<_TextField> createState() => _TextFieldState();
}

class _TextFieldState extends State<_TextField> {
  String? _typed;

  @override
  Widget build(BuildContext context) {
    final messages = Messages.of(context);
    final model = context.watch<ProjectViewModel>();
    final path = ['text', widget.language, widget.field];
    final value = model.project.textOf(widget.language, widget.field);
    final issue = model.issueAt(path);
    final isRequired =
        widget.field == 'name' &&
        widget.language == model.project.defaultLanguage;
    return CommitField(
      label: widget.label,
      value: value,
      maxLines: widget.maxLines,
      isRequired: isRequired,
      capitalization: TextCapitalization.sentences,
      hint: counterHint(messages, _typed ?? value, widget.limit),
      isMarked: model.conflictsAt(path),
      error: issue == null ? null : issueText(messages, issue),
      maxLength: widget.limit,
      holdAs: '${model.projectId}.${path.join('.')}',
      check: (value) => isRequired && value.trim().isEmpty
          ? messages.projectsErrorsNameRequired
          : null,
      onChanged: (value) => setState(() => _typed = value),
      onCommit: (value) {
        final text = value.trim();
        return model.edit(path, text.isEmpty ? null : text);
      },
    );
  }
}

class _LanguageTabs extends StatelessWidget {
  const _LanguageTabs();

  @override
  Widget build(BuildContext context) {
    final messages = Messages.of(context);
    final formats = Formats.of(context);
    final model = context.watch<ProjectViewModel>();
    final project = model.project;
    final language = model.language;
    final isDefault = language == project.defaultLanguage;
    return Semantics(
      label: messages.projectsLanguageTabs,
      container: true,
      explicitChildNodes: true,
      child: SingleChildScrollView(
        scrollDirection: Axis.horizontal,
        child: Row(
          children: [
            SegmentedPill<String>(
              isExpanded: false,
              choices: [
                for (final code in project.text.keys)
                  Choice(
                    code,
                    code == project.defaultLanguage
                        ? messages.projectsDefaultTab(
                            formats.languageName(code),
                          )
                        : formats.languageName(code),
                  ),
              ],
              selected: language,
              onSelected: (code) => model.language = code,
            ),
            if (!isDefault)
              NamedIconButton(
                icon: moreIcon(context),
                name: messages.projectsLanguageActions(
                  formats.languageName(language),
                ),
                onPressed: () => unawaited(
                  showRowMenu(
                    context,
                    title: formats.languageName(language),
                    items: [
                      MenuItem(
                        label: messages.projectsMakeDefault,
                        icon: Icons.star_outline,
                        disabledReason:
                            project.textOf(language, 'name').trim().isEmpty
                            ? messages.projectsErrorsNameRequired
                            : null,
                        onSelected: () => model.makeDefault(language),
                      ),
                      MenuItem(
                        label: messages.projectsRemoveLanguage,
                        icon: Icons.delete_outline,
                        isDestructive: true,
                        onSelected: () =>
                            unawaited(_remove(context, model, language)),
                      ),
                    ],
                  ),
                ),
              ),
            if (project.text.length < maxProjectLanguages)
              AppButton(
                label: messages.projectsAddLanguage,
                icon: Icons.add,
                kind: ButtonKind.text,
                onPressed: () => unawaited(_add(context, model)),
              ),
          ],
        ),
      ),
    );
  }

  static Future<void> _remove(
    BuildContext context,
    ProjectViewModel model,
    String language,
  ) {
    final messages = Messages.of(context);
    final name = Formats.of(context).languageName(language);
    return showConfirm(
      context,
      title: messages.projectsRemoveLanguage,
      paragraphs: [messages.projectRemoveLanguageBody(name)],
      action: messages.projectsRemoveLanguage,
      kind: ButtonKind.destructive,
      needsConnection: false,
      onConfirm: () async => model.removeLanguage(language)
          ? const ActionDone()
          : ActionFailed(messages.resumeJournalFull),
    );
  }

  static Future<void> _add(BuildContext context, ProjectViewModel model) async {
    final code = await showAppSheet<String>(
      context,
      title: Messages.of(context).projectsAddLanguageTitle,
      builder: (_) => _LanguageSheet(used: model.project.text.keys.toSet()),
    );
    if (code != null) model.addLanguage(code);
  }
}

class _LanguageSheet extends StatefulWidget {
  const _LanguageSheet({required this.used});

  final Set<String> used;

  @override
  State<_LanguageSheet> createState() => _LanguageSheetState();
}

class _LanguageSheetState extends State<_LanguageSheet> {
  static final RegExp _key = RegExp(r'^[a-z]{2,8}$');

  late String _choice = [
    'vi',
    'en',
    '',
  ].firstWhere((code) => !widget.used.contains(code));
  String _code = '';
  bool _isInvalid = false;

  void _add() {
    final code = _choice.isEmpty ? _code.trim() : _choice;
    if (!_key.hasMatch(code) || widget.used.contains(code)) {
      setState(() => _isInvalid = true);
      return;
    }
    Navigator.of(context).pop(code);
  }

  @override
  Widget build(BuildContext context) {
    final messages = Messages.of(context);
    final formats = Formats.of(context);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Text(messages.projectsLanguageLabel, style: context.text.labelMedium),
        RadioRows(
          choices: [
            for (final code in const ['vi', 'en'])
              if (!widget.used.contains(code))
                Choice(code, formats.languageName(code)),
            Choice('', messages.projectsOtherLanguage),
          ],
          selected: _choice,
          onSelected: (value) => setState(() => _choice = value),
        ),
        if (_choice.isEmpty)
          CommitField(
            label: messages.projectsLanguageCode,
            value: _code,
            hint: messages.projectsLanguageCodeHint,
            isLast: true,
            error: _isInvalid ? messages.projectsLanguageCodeError : null,
            onChanged: (value) => setState(() {
              _code = value;
              _isInvalid = false;
            }),
          ),
        const SizedBox(height: 16),
        ButtonGroup(
          children: [
            AppButton(label: messages.projectsAdd, onPressed: _add),
            AppButton(
              label: messages.commonCancel,
              kind: ButtonKind.outline,
              onPressed: () => Navigator.of(context).pop(),
            ),
          ],
        ),
      ],
    );
  }
}
