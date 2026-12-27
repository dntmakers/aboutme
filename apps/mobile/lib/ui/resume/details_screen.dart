import 'package:material_ui/material_ui.dart';
import 'package:provider/provider.dart';

import '../../document/fields.dart';
import '../../editing/intents.dart';
import '../../l10n/generated/messages.dart';
import '../core/choices.dart';
import '../core/colors.dart';
import '../core/fields.dart';
import '../core/page.dart';
import 'resume_view_model.dart';
import 'widgets/resume_banners.dart';

class DetailsScreen extends StatefulWidget {
  const DetailsScreen({super.key});

  @override
  State<DetailsScreen> createState() => _DetailsScreenState();
}

class _DetailsScreenState extends State<DetailsScreen> {
  bool _choosesOther = false;

  void _setLanguage(ResumeViewModel model, String value) {
    setState(() => _choosesOther = value.isEmpty);
    if (value.isNotEmpty) model.edit(MetadataField('lng', value));
  }

  @override
  Widget build(BuildContext context) {
    final messages = Messages.of(context);
    final model = context.watch<ResumeViewModel>();
    final metadata = model.metadata;
    final lng = metadata.lng;
    final isOther = _choosesOther || lng != 'vi' && lng != 'en';
    bool owns(EditIntent intent, String field) =>
        intent is MetadataField && intent.field == field;
    return EditPage(
      title: messages.resumeDetails,
      children: [
        const SavingBanners(),
        CommitField(
          label: messages.createTitle,
          value: metadata.title,
          isRequired: true,
          isLast: true,
          capitalization: TextCapitalization.sentences,
          maxLength: maxTitleLength,
          holdAs: '${model.resumeId}.title',
          check: (value) =>
              value.trim().isEmpty ? messages.createTitleRequired : null,
          isMarked:
              model.conflictWhere((intent) => owns(intent, 'title')) != null,
          onCommit: (value) => model.edit(MetadataField('title', value.trim())),
        ),
        Semantics(
          header: true,
          child: Text(
            messages.fieldsLanguageResumeLanguage,
            style: context.text.labelMedium,
          ),
        ),
        RadioRows(
          choices: [
            Choice('vi', messages.createLanguageNameVi),
            Choice('en', messages.createLanguageNameEn),
            Choice('', messages.createLanguageOther),
          ],
          selected: isOther ? '' : lng,
          onSelected: (value) => _setLanguage(model, value),
        ),
        if (isOther)
          CommitField(
            label: messages.createLanguageCode,
            value: lng == 'vi' || lng == 'en' ? '' : lng,
            hint: messages.createLanguageHint,
            isLast: true,
            normalize: (value) => value.trim(),
            check: (value) =>
                isLanguageTag(value) ? null : messages.fieldsLanguageCodeError,
            onCommit: (value) => model.edit(MetadataField('lng', value)),
          ),
        MutedText(messages.fieldsLanguageHint),
      ],
    );
  }
}
