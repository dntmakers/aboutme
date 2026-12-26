import 'dart:async';

import 'package:go_router/go_router.dart';
import 'package:material_ui/material_ui.dart';
import 'package:provider/provider.dart';

import '../../document/fields.dart';
import '../../l10n/generated/messages.dart';
import '../../repositories/outcome.dart';
import '../../repositories/resume_repository.dart';
import '../../repositories/settings_repository.dart';
import '../core/app_state.dart';
import '../core/buttons.dart';
import '../core/choices.dart';
import '../core/colors.dart';
import '../core/failure_text.dart';
import '../core/fields.dart';
import '../core/notices.dart';
import '../core/page.dart';
import '../core/view_model.dart';
import 'resumes_view_model.dart';

class NewResumeViewModel extends ViewModel {
  NewResumeViewModel(this._resumes, AppLanguage language)
    : _language = language.name,
      _isUncertain = _resumes.hasUncertainCreate;

  final ResumeRepository _resumes;

  String _title = '';
  String _language;
  String _code = '';
  bool _isOther = false;
  bool _isBusy = false;
  bool _isUncertain;
  bool _wasSubmitted = false;
  Failure? _failure;

  bool get isBusy => _isBusy;

  bool get isUncertain => _isUncertain;

  Failure? get failure => _failure;

  String get languageChoice => _isOther ? '' : _language;

  bool get isOther => _isOther;

  String get title => _title;

  String get code => _code;

  bool get titleMissing => _wasSubmitted && _title.trim().isEmpty;

  bool get titleTooLong => codePoints(_title.trim()) > maxTitleLength;

  bool get codeInvalid =>
      _isOther && _wasSubmitted && !isLanguageTag(_code.trim());

  set title(String value) {
    _title = value;
    changed();
  }

  set code(String value) {
    _code = value;
    changed();
  }

  void chooseLanguage(String value) {
    _isOther = value.isEmpty;
    if (!_isOther) _language = value;
    changed();
  }

  Future<String?> create() async {
    _wasSubmitted = true;
    changed();
    if (_title.trim().isEmpty || titleTooLong || codeInvalid) return null;
    _isBusy = true;
    _failure = null;
    changed();
    final outcome = await _resumes.create(
      title: _title.trim(),
      lng: _isOther ? _code.trim() : _language,
    );
    _isBusy = false;
    _isUncertain = _resumes.hasUncertainCreate;
    switch (outcome) {
      case Done(:final value):
        return value.resumeId;
      case Failed(:final failure):
        _failure = failure;
        changed();
        return null;
    }
  }

  Future<void> refreshList() async {
    final outcome = await _resumes.load();
    if (outcome case Failed(:final failure)) {
      _failure = failure;
      changed();
    }
  }

  void closeFailure() {
    _failure = null;
    changed();
  }

  void abandon() {
    _resumes.abandonCreate();
    _isUncertain = false;
    _failure = null;
    changed();
  }
}

class NewResumeScreen extends StatelessWidget {
  const NewResumeScreen({super.key});

  @override
  Widget build(BuildContext context) => ChangeNotifierProvider(
    create: (context) =>
        NewResumeViewModel(context.read(), context.read<AppState>().language),
    child: const _NewResumeBody(),
  );
}

class _NewResumeBody extends StatefulWidget {
  const _NewResumeBody();

  @override
  State<_NewResumeBody> createState() => _NewResumeBodyState();
}

class _NewResumeBodyState extends State<_NewResumeBody> {
  final FocusNode _title = FocusNode();
  final FocusNode _code = FocusNode();

  @override
  void dispose() {
    _title.dispose();
    _code.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final messages = Messages.of(context);
    final model = context.watch<NewResumeViewModel>();
    final isOffline = context.watch<AppState>().isOffline;
    final failure = model.failure;
    return AppPage(
      title: messages.newTitle,
      isForm: true,
      canPop: !model.isBusy,
      result: model.isUncertain
          ? StatusBanner(
              title: messages.createUncertain,
              kind: BannerKind.error,
              action: messages.createRefreshList,
              onAction: () => unawaited(_check(context, model)),
              otherAction: messages.createAbandon,
              onOtherAction: model.abandon,
            )
          : failure == null
          ? null
          : StatusBanner(
              title: failure.code == 'resume_cap_exceeded'
                  ? messages.createCap(maxResumes)
                  : failureText(
                      messages,
                      failure,
                      fallback: messages.createCreateFailed,
                    ),
              kind: BannerKind.error,
              onClose: model.closeFailure,
            ),
      bottom: AppButton(
        label: model.isBusy ? messages.createCreating : messages.listCreate,
        needsConnection: true,
        isOffline: isOffline,
        disabledReason: model.isUncertain ? messages.createUncertain : null,
        showsReason: false,
        onPressed: model.isBusy || model.isUncertain
            ? null
            : () => unawaited(_create(model)),
      ),
      children: [
        MutedText(messages.newLead, style: context.text.bodyLarge),
        const SizedBox(height: 24),
        CommitField(
          label: messages.createTitle,
          value: model.title,
          focusNode: _title,
          maxLength: maxTitleLength,
          isRequired: true,
          isLast: true,
          capitalization: TextCapitalization.sentences,
          onChanged: (value) => model.title = value,
          error: model.titleMissing ? messages.createTitleRequired : null,
        ),
        Semantics(
          header: true,
          child: Text(
            messages.createResumeLanguage,
            style: context.text.labelMedium,
          ),
        ),
        RadioRows(
          choices: [
            Choice('vi', messages.createLanguageNameVi),
            Choice('en', messages.createLanguageNameEn),
            Choice('', messages.createLanguageOther),
          ],
          selected: model.languageChoice,
          onSelected: model.chooseLanguage,
        ),
        if (model.isOther)
          CommitField(
            label: messages.createLanguageCode,
            value: model.code,
            focusNode: _code,
            hint: messages.createLanguageHint,
            isLast: true,
            onChanged: (value) => model.code = value,
            error: model.codeInvalid ? messages.createLanguageError : null,
          ),
        MutedText(messages.createBlankLanguageHint),
      ],
    );
  }

  Future<void> _create(NewResumeViewModel model) async {
    final id = await model.create();
    if (!mounted) return;
    if (id != null) return context.go('/resumes/$id');
    if (model.titleMissing || model.titleTooLong) {
      focusField(_title);
    } else if (model.codeInvalid) {
      focusField(_code);
    }
  }

  static Future<void> _check(
    BuildContext context,
    NewResumeViewModel model,
  ) async {
    await model.refreshList();
    if (context.mounted) context.go('/resumes');
  }
}
