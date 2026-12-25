import 'package:go_router/go_router.dart';
import 'package:material_ui/material_ui.dart';
import 'package:provider/provider.dart';

import '../../document/document_view.dart';
import '../../document/fields.dart';
import '../../editing/intents.dart';
import '../../l10n/generated/messages.dart';
import '../core/fields.dart';
import '../core/page.dart';
import 'field_labels.dart';
import 'resume_view_model.dart';
import 'widgets/contact_list.dart';
import 'widgets/photo_block.dart';
import 'widgets/resume_banners.dart';

class PersonalScreen extends StatelessWidget {
  const PersonalScreen({this.isRoot = false, super.key});

  final bool isRoot;

  @override
  Widget build(BuildContext context) {
    final messages = Messages.of(context);
    final model = context.watch<ResumeViewModel>();
    final personal = personalOf(model.document);
    Widget field(String path) {
      bool owns(EditIntent intent) =>
          intent is PersonalField && intent.path == path;
      final issue = model.issuesWhere(owns).firstOrNull;
      return CommitField(
        label: personalFieldLabel(messages, path),
        value: personal[path] as String? ?? '',
        isMarked: model.conflictWhere(owns) != null,
        error: issue == null ? null : issueText(messages, issue),
        capitalization: TextCapitalization.words,
        isCorrected: path != 'fullName',
        placeholder: path == 'headline'
            ? messages.personalHeadlineExample
            : null,
        holdAs: '${model.resumeId}.personal.$path',
        onCommit: (value) => model.edit(
          PersonalField(
            path,
            value.trim().isEmpty
                ? const Presence.absent()
                : Presence.of(value.trim()),
          ),
        ),
        maxLength: maxNameLength,
      );
    }

    return EditPage(
      title: messages.editorPersonalDetails,
      leading: isRoot
          ? const SizedBox.shrink()
          : BackButton(
              onPressed: () => context.go('/resumes/${model.resumeId}'),
            ),
      children: [
        const SavingBanners(),
        const PhotoBlock(),
        const SizedBox(height: 24),
        field('fullName'),
        field('headline'),
        GroupTitle(messages.fieldsPersonalContactDetails),
        const ContactList(),
      ],
    );
  }
}
