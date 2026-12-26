import 'package:material_ui/material_ui.dart';
import 'package:provider/provider.dart';

import '../../../document/document_view.dart';
import '../../../document/public_page.dart';
import '../../../l10n/generated/messages.dart';
import '../../core/buttons.dart';
import '../../core/colors.dart';
import '../../core/fields.dart';
import '../../core/page.dart';
import '../../resume/resume_view_model.dart';
import '../publish_view_model.dart';

class PageFields extends StatelessWidget {
  const PageFields({required this.title, required this.icon, super.key});

  final FocusNode title;
  final FocusNode icon;

  @override
  Widget build(BuildContext context) {
    final messages = Messages.of(context);
    final model = context.watch<PublishViewModel>();
    final resume = context.read<ResumeViewModel>();
    final name = personalOf(resume.document)['fullName'] as String? ?? '';
    final draft = model.draft;
    final titleIssue = model.issueOf('publicTitle');
    final iconIssue = model.issueOf('faviconEmoji');
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        GroupTitle(messages.publishPageLegend),
        CommitField(
          label: messages.publishPageTitle,
          value: draft.publicTitle,
          focusNode: title,
          placeholder: defaultPublicTitle(name, resume.metadata.lng),
          capitalization: TextCapitalization.sentences,
          isEnabled: !model.isBusy,
          hint: messages.publishPageTitleHint(
            publicTitleLength(draft.publicTitle),
            maxPublicTitleLength,
          ),
          error: switch (publicTitleProblem(draft.publicTitle)) {
            PublicTitleProblem.tooLong => messages.publishPageTitleErrorTooLong,
            PublicTitleProblem.invalidCharacters =>
              messages.publishPageTitleErrorInvalidCharacters,
            null => switch (titleIssue) {
              null => null,
              'too_long' => messages.publishPageTitleErrorTooLong,
              'invalid_characters' =>
                messages.publishPageTitleErrorInvalidCharacters,
              _ => messages.publishPageTitleErrorGeneric,
            },
          },
          onChanged: (value) =>
              model.change(draft.copyWith(publicTitle: value)),
        ),
        CommitField(
          label: messages.publishPageEmoji,
          value: draft.faviconEmoji,
          focusNode: icon,
          hint: messages.publishPageEmojiHint,
          isLast: true,
          isEnabled: !model.isBusy,
          error: !isPublicIcon(draft.faviconEmoji)
              ? messages.publishPageEmojiErrorInvalidEmoji
              : switch (iconIssue) {
                  null => null,
                  'invalid_emoji' => messages.publishPageEmojiErrorInvalidEmoji,
                  _ => messages.publishPageEmojiErrorGeneric,
                },
          onChanged: (value) =>
              model.change(draft.copyWith(faviconEmoji: value.trim())),
        ),
        Semantics(
          label: messages.publishPageSuggestedIcons,
          container: true,
          explicitChildNodes: true,
          child: Wrap(
            spacing: 8,
            runSpacing: 8,
            children: [
              for (final icon in suggestedIcons)
                Semantics(
                  button: true,
                  selected: icon == draft.faviconEmoji,
                  label: messages.publishPageUseIcon(icon),
                  excludeSemantics: true,
                  child: InkWell(
                    borderRadius: BorderRadius.circular(8),
                    onTap: model.isBusy
                        ? null
                        : () =>
                              model.change(draft.copyWith(faviconEmoji: icon)),
                    child: Container(
                      width: 48,
                      height: 48,
                      alignment: Alignment.center,
                      decoration: icon == draft.faviconEmoji
                          ? BoxDecoration(
                              color: context.colors.surfaceDim,
                              borderRadius: BorderRadius.circular(8),
                            )
                          : null,
                      child: Text(icon, style: context.text.titleLarge),
                    ),
                  ),
                ),
            ],
          ),
        ),
        if (draft.faviconEmoji.isNotEmpty)
          Align(
            alignment: AlignmentDirectional.centerStart,
            child: AppButton(
              label: messages.publishPageRemoveIcon,
              kind: ButtonKind.text,
              onPressed: model.isBusy
                  ? null
                  : () => model.change(draft.copyWith(faviconEmoji: '')),
            ),
          ),
      ],
    );
  }
}
