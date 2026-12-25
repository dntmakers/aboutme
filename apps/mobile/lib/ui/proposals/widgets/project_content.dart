import 'package:material_ui/material_ui.dart';
import 'package:provider/provider.dart';

import '../../../document/json.dart';
import '../../../l10n/generated/messages.dart';
import '../../../repositories/project_repository.dart';
import '../../../repositories/proposals.dart';
import '../../../repositories/resume_repository.dart';
import '../../core/colors.dart';
import '../../core/formats.dart';
import '../../core/page.dart';
import '../../history/widgets/document_outline.dart';
import '../../projects/project_linking.dart';
import '../../resume/field_labels.dart';
import '../../resume/resume_view_model.dart';

class PinnedProject extends StatelessWidget {
  const PinnedProject({required this.project, super.key});

  final ProposedProject project;

  @override
  Widget build(BuildContext context) {
    final messages = Messages.of(context);
    final formats = Formats.of(context);
    final resume = context.watch<ResumeViewModel>();
    final library = context.read<ProjectRepository>().find(project.id);
    final isShared =
        library != null &&
        showsOnOtherPublicResume(
          context.read<ResumeRepository>(),
          library,
          resume.resumeId,
        );
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        MutedText(
          messages.proposalsProjectPinned(formats.time(project.savedAt)),
        ),
        Disclosure(
          label: messages.proposalsProjectContent,
          child: ProjectContentView(
            content: project.content,
            language: resume.metadata.lng,
          ),
        ),
        if (resume.isPublic) MutedText(messages.proposalsProjectLinkPublic),
        if (isShared)
          Container(
            margin: const EdgeInsets.only(top: 8),
            padding: const EdgeInsets.all(12),
            decoration: BoxDecoration(
              color: context.colors.surfaceDim,
              borderRadius: BorderRadius.circular(10),
            ),
            child: Text(
              '${messages.projectsSharedPublic} '
              '${messages.projectsSharedReader}',
              style: context.text.bodyMedium,
            ),
          ),
      ],
    );
  }
}

class ProjectContentView extends StatelessWidget {
  const ProjectContentView({
    required this.content,
    required this.language,
    super.key,
  });

  final Json content;
  final String language;

  @override
  Widget build(BuildContext context) {
    final messages = Messages.of(context);
    final texts = asJson(content['text']);
    final primary = language.split('-').first;
    final shown = texts.containsKey(primary)
        ? primary
        : content['defaultLanguage']! as String;
    final text = asJson(texts[shown]);
    final locale = Locale(shown);
    final dates = dateRangeText(Formats.of(context), content['dates']);
    final technologies = asList(content['technologies'] ?? const <Object?>[]);
    Widget? row(String label, Object? value) =>
        value is! String || value.isEmpty
        ? null
        : LabelledValue(label: label, value: value, locale: locale);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        ?row(messages.projectsFieldsName, text['name']),
        ?row(messages.projectsFieldsRole, text['role']),
        ?row(messages.fieldsDatesDateRange, dates),
        ?row(messages.projectsTechnologies, technologies.join(', ')),
        ?row(messages.projectsFieldsSummary, text['summary']),
        ?row(messages.projectsFieldsOutcome, text['outcome']),
        if (text['description'] case final String source when source.isNotEmpty)
          LabelledValue(
            label: messages.projectsFieldsDescription,
            richText: source,
            locale: locale,
          ),
        ?row(messages.projectsRepositoryUrl, content['repositoryUrl']),
        ?row(messages.projectsDemoUrl, content['demoUrl']),
      ],
    );
  }
}
