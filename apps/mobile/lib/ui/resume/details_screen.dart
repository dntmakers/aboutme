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
  String? _titleError;
  String? _codeError;
  bool _choosesOther = false;

  void _setTitle(ResumeViewModel model, String value) {
    final messages = Messages.of(context);
    final title = value.trim();
    final error = title.isEmpty
        ? messages.createTitleRequired
        : codePoints(title) > maxTitleLength
        ? messages.editorIssueLimit
        : null;
    if (mounted) setState(() => _titleError = error);
    if (error == null) model.edit(MetadataField('title', title));
  }

  void _setLanguage(ResumeViewModel model, String value) {
    setState(() {
      _choosesOther = value.isEmpty;
      _codeError = null;
    });
    if (value.isNotEmpty) model.edit(MetadataField('lng', value));
  }

  void _setCode(ResumeViewModel model, String value) {
    final code = value.trim();
    final isValid = isLanguageTag(code);
    if (mounted) {
      setState(
        () => _codeError = isValid
            ? null
            : Messages.of(context).fieldsLanguageCodeError,
      );
    }
    if (isValid) model.edit(MetadataField('lng', code));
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
    return AppPage(
      title: messages.resumeDetails,
      children: [
        const ConflictBanner(),
        CommitField(
          label: messages.createTitle,
          value: metadata.title,
          isRequired: true,
          isLast: true,
          capitalization: TextCapitalization.sentences,
          error: _titleError,
          isMarked:
              model.conflictWhere((intent) => owns(intent, 'title')) != null,
          onCommit: (value) => _setTitle(model, value),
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
            error: _codeError,
            onCommit: (value) => _setCode(model, value),
          ),
        MutedText(messages.fieldsLanguageHint),
      ],
    );
  }
}
