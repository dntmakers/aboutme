import 'dart:async';

import 'package:material_ui/material_ui.dart';
import 'package:provider/provider.dart';

import '../../../document/json.dart';
import '../../../l10n/generated/messages.dart';
import '../../core/app_state.dart';
import '../../core/buttons.dart';
import '../../core/colors.dart';
import '../../core/device_services.dart';
import '../../core/formats.dart';
import '../../core/page.dart';
import '../project_view_model.dart';

class ProjectEvidenceSection extends StatelessWidget {
  const ProjectEvidenceSection({super.key});

  @override
  Widget build(BuildContext context) {
    final messages = Messages.of(context);
    final model = context.watch<ProjectViewModel>();
    final evidence = model.saved.evidence;
    if (evidence == null) return const SizedBox.shrink();
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        GroupTitle(messages.evidenceSection),
        if (evidence.isEmpty) MutedText(messages.projectEvidenceEmpty),
        for (final item in evidence) _EvidenceRow(item: item),
        WebLinkRow(
          title: messages.projectEvidenceOnWeb,
          note: messages.projectEvidenceOnWebNote,
          onPressed: () => unawaited(
            context.read<DeviceServices>().openInBrowser(
              context.read<AppState>().info.web(
                '/app/projects/${model.projectId}',
              ),
            ),
          ),
        ),
      ],
    );
  }
}

class _EvidenceRow extends StatelessWidget {
  const _EvidenceRow({required this.item});

  final Json item;

  @override
  Widget build(BuildContext context) {
    final messages = Messages.of(context);
    final formats = Formats.of(context);
    final flag = switch (item['flagReason']) {
      'rule_failed' => messages.evidenceRuleFailed,
      'gone' => messages.evidenceGone,
      _ => null,
    };
    final label = switch (item['kind']) {
      'repository' => messages.evidenceLabelsRepository,
      'pull_request' => messages.evidenceLabelsPullRequest,
      _ => messages.evidenceLabelsRelease,
    };
    final checked = formats.fullDay(readTime(item, 'checkedAt').toLocal());
    return MergeSemantics(
      child: Padding(
        padding: const EdgeInsets.symmetric(vertical: 8),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text(readString(item, 'title'), style: context.text.titleMedium),
            MutedText(readString(item, 'repositoryName')),
            MutedText(
              item['confirmed'] == true
                  ? '$label · ${messages.evidenceChecked(checked)}'
                  : messages.evidenceChecked(checked),
              style: context.text.bodySmall,
            ),
            if (flag != null) Text(flag, style: context.text.bodySmall),
          ],
        ),
      ),
    );
  }
}
