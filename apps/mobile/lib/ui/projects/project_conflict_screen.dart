import 'dart:async';

import 'package:material_ui/material_ui.dart';
import 'package:provider/provider.dart';

import '../../document/json.dart';
import '../../document/rich_text.dart';
import '../../editing/intents.dart';
import '../../editing/project_merge.dart';
import '../../l10n/generated/messages.dart';
import '../core/buttons.dart';
import '../core/colors.dart';
import '../core/formats.dart';
import '../core/notices.dart';
import '../core/page.dart';
import '../core/value_compare.dart';
import '../resume/field_labels.dart';
import 'project_view_model.dart';

Future<void> showProjectConflicts(
  BuildContext context,
  ProjectViewModel model,
) => Navigator.of(context, rootNavigator: true).push(
  MaterialPageRoute<void>(
    fullscreenDialog: true,
    builder: (_) => ChangeNotifierProvider.value(
      value: model,
      child: const _ProjectConflicts(),
    ),
  ),
);

String projectFieldName(Formats formats, List<String> path) {
  final messages = formats.messages;
  if (path.first == 'text') {
    final language = formats.languageName(path[1]);
    if (path.length == 2) return language;
    return '$language · ${projectTextLabel(messages, path[2])}';
  }
  return switch (path.first) {
    'dates' => messages.fieldsDatesDateRange,
    'repositoryUrl' => messages.projectsRepositoryUrl,
    'demoUrl' => messages.projectsDemoUrl,
    'technologies' => messages.projectsTechnologies,
    _ => messages.projectProposalsDefaultLanguage,
  };
}

String projectTextLabel(Messages messages, String field) => switch (field) {
  'name' => messages.projectsFieldsName,
  'role' => messages.projectsFieldsRole,
  'summary' => messages.projectsFieldsSummary,
  'outcome' => messages.projectsFieldsOutcome,
  _ => messages.projectsFieldsDescription,
};

class _ProjectConflicts extends StatefulWidget {
  const _ProjectConflicts();

  @override
  State<_ProjectConflicts> createState() => _ProjectConflictsState();
}

class _ProjectConflictsState extends State<_ProjectConflicts> {
  bool _isBusy = false;

  Future<void> _resolve(
    ProjectViewModel model,
    ProjectConflict conflict, {
    required bool keepMine,
  }) async {
    setState(() => _isBusy = true);
    await model.queue!.resolve(conflict.key, keepMine: keepMine);
    if (!mounted) return;
    setState(() => _isBusy = false);
    if (model.conflicts.isNotEmpty) return;
    showNotice(context, Messages.of(context).conflictResolved);
    Navigator.of(context).pop();
  }

  static String _text(Formats formats, List<String> path, Presence value) {
    final content = value.value;
    if (!value.present || content == null) {
      return formats.messages.conflictEmptyValue;
    }
    if (path.first == 'dates') return dateRangeText(formats, content);
    if (path.last == 'description') {
      return RichTextDocument.parse('$content').plainText;
    }
    if (path.first == 'defaultLanguage') {
      return formats.languageName('$content');
    }
    if (content is List) return content.join(', ');
    if (content is Map) {
      return [
        for (final MapEntry(:key, :value) in asJson(content).entries)
          '${projectTextLabel(formats.messages, key)}: $value',
      ].join('\n');
    }
    return '$content';
  }

  @override
  Widget build(BuildContext context) {
    final messages = Messages.of(context);
    final formats = Formats.of(context);
    final model = context.watch<ProjectViewModel>();
    final conflicts = model.conflicts;
    final conflict = conflicts.firstOrNull;
    if (conflict == null) {
      return AppPage(
        title: messages.editorConflictTitle,
        leading: const CloseLeading(),
        children: [Text(messages.conflictResolved)],
      );
    }
    final path = conflict.edit.path;
    return AppPage(
      title: messages.editorConflictTitle,
      leading: const CloseLeading(),
      canPop: !_isBusy,
      bottom: ButtonGroup(
        children: [
          AppButton(
            label: messages.editorConflictControlApplyField,
            onPressed: _isBusy
                ? null
                : () => unawaited(_resolve(model, conflict, keepMine: true)),
          ),
          AppButton(
            label: messages.editorAcceptLatest,
            kind: ButtonKind.outline,
            onPressed: _isBusy
                ? null
                : () => unawaited(_resolve(model, conflict, keepMine: false)),
          ),
        ],
      ),
      children: [
        if (conflicts.length > 1)
          MutedText(messages.conflictPager(1, conflicts.length)),
        Text(messages.editorConflictDescription, style: context.text.bodyLarge),
        const SizedBox(height: 16),
        Semantics(
          header: true,
          child: Text(
            projectFieldName(formats, path),
            style: context.text.titleMedium,
          ),
        ),
        const SizedBox(height: 12),
        ValueCompare(
          firstLabel: messages.conflictLatest,
          first: Text(
            _text(formats, path, conflict.latest),
            style: context.text.bodyLarge,
          ),
          secondLabel: messages.conflictYours,
          second: Text(
            _text(formats, path, conflict.edit.value),
            style: context.text.bodyLarge,
          ),
        ),
        const SizedBox(height: 16),
        AppButton(
          label: messages.conflictLater,
          kind: ButtonKind.text,
          onPressed: _isBusy ? null : () => Navigator.of(context).pop(),
        ),
      ],
    );
  }
}
