import 'dart:async';

import 'package:material_ui/material_ui.dart';
import 'package:provider/provider.dart';

import '../../../document/project.dart';
import '../../../l10n/generated/messages.dart';
import '../../../repositories/outcome.dart';
import '../../../repositories/resume_repository.dart';
import '../../core/app_state.dart';
import '../../core/buttons.dart';
import '../../core/failure_text.dart';
import '../../core/fields.dart';
import '../../core/notices.dart';
import '../../core/page.dart';
import '../../core/sheets.dart';
import '../project_view_model.dart';

Future<void> showAddressSheet(BuildContext context, ProjectViewModel model) =>
    showAppSheet<void>(
      context,
      title: Messages.of(context).projectsAddressTitle,
      builder: (_) => _AddressSheet(model: model),
    );

class _AddressSheet extends StatefulWidget {
  const _AddressSheet({required this.model});

  final ProjectViewModel model;

  @override
  State<_AddressSheet> createState() => _AddressSheetState();
}

class _AddressSheetState extends State<_AddressSheet> {
  late String _slug = widget.model.saved.slug;
  bool _isBusy = false;
  String? _fieldError;
  String? _error;
  final FocusNode _field = FocusNode();

  @override
  void dispose() {
    _field.dispose();
    super.dispose();
  }

  Future<void> _change() async {
    final messages = Messages.of(context);
    final slug = _slug.trim();
    if (slug == widget.model.saved.slug) {
      Navigator.of(context).pop();
      return;
    }
    if (!isProjectSlug(slug)) {
      setState(() => _fieldError = messages.projectsAddressInvalid);
      return focusField(_field);
    }
    setState(() {
      _isBusy = true;
      _fieldError = null;
      _error = null;
    });
    final outcome = await sendConfirmed(
      context,
      ({isResend = false}) =>
          widget.model.changeAddress(slug, isResend: isResend),
    );
    if (!mounted) return;
    if (outcome == null) return setState(() => _isBusy = false);
    if (outcome case Failed(:final failure)) {
      setState(() {
        _isBusy = false;
        _fieldError = addressIssue(messages, failure);
        _error = _fieldError != null
            ? null
            : failure.code == unsentChangesCode
            ? messages.trackProjectUnsent
            : failure.kind == FailureKind.changed
            ? messages.trackAddProjectChanged
            : failureText(
                messages,
                failure,
                fallback: messages.projectsTryAgain,
              );
      });
      if (_fieldError != null) focusField(_field);
      return;
    }
    leaveRoute(context);
  }

  @override
  Widget build(BuildContext context) {
    final messages = Messages.of(context);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        CommitField(
          label: messages.projectsNewAddress,
          value: _slug,
          focusNode: _field,
          hint: messages.projectsAddressHint,
          error: _fieldError,
          isLast: true,
          isEnabled: !_isBusy,
          keyboardType: TextInputType.visiblePassword,
          onChanged: (value) => _slug = value,
        ),
        MutedText(messages.projectsAddressNote),
        const SizedBox(height: 12),
        if (_error case final String error)
          StatusBanner(title: error, kind: BannerKind.error),
        const SizedBox(height: 12),
        ButtonGroup(
          children: [
            AppButton(
              label: _isBusy
                  ? messages.projectsWorking
                  : messages.projectsChangeAddress,
              needsConnection: true,
              isOffline: context.watch<AppState>().isOffline,
              onPressed: _isBusy
                  ? null
                  : () => unawaited(SheetGuard.run(context, _change)),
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

String? addressIssue(Messages messages, Failure failure) =>
    switch (failure.code) {
      'project_slug_taken' || 'slug_taken' => messages.projectsSlugTaken,
      'project_slug_held' || 'slug_held' => messages.projectsSlugHeld,
      _ => null,
    };
