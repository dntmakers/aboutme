import 'dart:async';

import 'package:go_router/go_router.dart';
import 'package:material_ui/material_ui.dart';
import 'package:provider/provider.dart';

import '../../document/document_view.dart';
import '../../document/ids.dart';
import '../../editing/intents.dart';
import '../../editing/reconcile.dart';
import '../../l10n/generated/messages.dart';
import '../core/app_state.dart';
import '../core/buttons.dart';
import '../core/colors.dart';
import '../core/formats.dart';
import '../core/notices.dart';
import '../core/page.dart';
import '../core/value_compare.dart';
import 'field_labels.dart';
import 'resume_view_model.dart';

Future<void> showConflicts(BuildContext context, ResumeViewModel model) =>
    Navigator.of(context, rootNavigator: true).push(
      MaterialPageRoute<void>(
        fullscreenDialog: true,
        builder: (_) => ChangeNotifierProvider.value(
          value: model,
          child: const ConflictScreen(),
        ),
      ),
    );

class _Control {
  const _Control(this.label, this.confirmation, [this.path]);

  final String label;
  final ConflictConfirmation? confirmation;
  final String? path;
}

class ConflictScreen extends StatefulWidget {
  const ConflictScreen({super.key});

  @override
  State<ConflictScreen> createState() => _ConflictScreenState();
}

class _ConflictScreenState extends State<ConflictScreen> {
  bool _isBusy = false;
  String? _error;

  _Control? _controlOf(
    Messages messages,
    ResumeViewModel model,
    EditConflict conflict,
  ) {
    final applies = _Control(
      messages.editorConflictControlApplyField,
      const ApplyValue(),
    );
    String sectionPath(String key) => 'sections/${Uri.encodeComponent(key)}';
    switch (conflict.command.intent) {
      case MetadataField():
      case PersonalField():
      case SectionMetadata():
        return applies;
      case EntryFieldEdit(:final sectionKey):
        return conflict.kind == ConflictKind.targetChanged
            ? applies
            : _Control(
                messages.editorConflictControlSelectEntry,
                null,
                sectionPath(sectionKey),
              );
      case EntryUpsert():
        return _Control(
          messages.editorConflictControlRecreateEntry,
          RecreateEntry(newUuid()),
        );
      case EntryDelete():
        return _Control(
          messages.editorConflictControlConfirmDeletion,
          const ConfirmDelete(),
        );
      case EntryReorder(:final sectionKey):
        final section = sectionOf(model.document, sectionKey);
        return _Control(
          messages.editorConflictControlReopenEntryOrder,
          section == null
              ? null
              : ReorderMembers([
                  for (final entry in entriesOf(section))
                    entry['id']! as String,
                ]),
          sectionPath(sectionKey),
        );
      case StructureIntent():
        return _Control(
          messages.editorConflictControlReopenPlacement,
          null,
          'arrange',
        );
      case PhotoCropIntent():
        return _Control(
          messages.editorConflictControlReopenCrop,
          null,
          'personal',
        );
      case ProjectLink():
      case ProjectLinkEntry():
      case ProjectRefresh():
        return null;
    }
  }

  Future<void> _use(
    ResumeViewModel model,
    EditConflict conflict,
    _Control control,
  ) async {
    final messages = Messages.of(context);
    final router = GoRouter.of(context);
    final path = control.path;
    setState(() {
      _isBusy = true;
      _error = null;
    });
    var isDone = true;
    if (control.confirmation case final ConflictConfirmation confirmation) {
      isDone = await model.queue!.applyMine(conflict.id, confirmation);
    } else {
      await model.queue!.acceptLatest(conflict.id);
    }
    if (!mounted) return;
    setState(() {
      _isBusy = false;
      _error = isDone ? null : messages.commonError;
    });
    if (!isDone) return;
    if (path != null) {
      Navigator.of(context).pop();
      router.go('/resumes/${model.resumeId}/$path');
      return;
    }
    _closeWhenDone(model);
  }

  Future<void> _acceptLatest(
    ResumeViewModel model,
    EditConflict conflict,
  ) async {
    setState(() => _isBusy = true);
    await model.queue!.acceptLatest(conflict.id);
    if (!mounted) return;
    setState(() => _isBusy = false);
    _closeWhenDone(model);
  }

  void _closeWhenDone(ResumeViewModel model) {
    if (model.conflicts.isNotEmpty) return;
    showNotice(context, Messages.of(context).conflictResolved);
    Navigator.of(context).pop();
  }

  @override
  Widget build(BuildContext context) {
    final messages = Messages.of(context);
    final model = context.watch<ResumeViewModel>();
    final conflicts = model.conflicts;
    final conflict = conflicts.firstOrNull;
    final isOffline = context.watch<AppState>().isOffline;
    if (conflict == null) {
      return AppPage(
        title: messages.editorConflictTitle,
        leading: const CloseLeading(),
        children: [Text(messages.conflictResolved)],
      );
    }
    final control = _controlOf(messages, model, conflict);
    final formats = Formats.of(context);
    final document = model.document;
    final intent = conflict.command.intent;
    String text(Presence value) {
      final shown = editValueText(formats, document, intent, value);
      return shown.isEmpty ? messages.conflictEmptyValue : shown;
    }

    return AppPage(
      title: messages.editorConflictTitle,
      leading: const CloseLeading(),
      canPop: !_isBusy,
      bottom: ButtonGroup(
        children: [
          if (control != null)
            AppButton(
              label: control.label,
              needsConnection: true,
              isOffline: isOffline,
              onPressed: _isBusy
                  ? null
                  : () => unawaited(_use(model, conflict, control)),
            ),
          AppButton(
            label: messages.editorAcceptLatest,
            kind: ButtonKind.outline,
            onPressed: _isBusy
                ? null
                : () => unawaited(_acceptLatest(model, conflict)),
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
            editTarget(messages, document, intent),
            style: context.text.titleMedium,
          ),
        ),
        const SizedBox(height: 12),
        ValueCompare(
          firstLabel: messages.conflictLatest,
          first: Text(
            text(conflict.latest.target),
            style: context.text.bodyLarge,
          ),
          secondLabel: messages.conflictYours,
          second: Text(
            text(conflict.command.intended?.target ?? const Presence.absent()),
            style: context.text.bodyLarge,
          ),
        ),
        if (_error case final String error) ...[
          const SizedBox(height: 16),
          StatusBanner(title: error, kind: BannerKind.error),
        ],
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
