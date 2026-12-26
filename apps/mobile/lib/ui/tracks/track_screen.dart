import 'dart:async';

import 'package:go_router/go_router.dart';
import 'package:material_ui/material_ui.dart';
import 'package:provider/provider.dart';

import '../../l10n/generated/messages.dart';
import '../../repositories/track.dart';
import '../../repositories/track_draft.dart';
import '../../repositories/track_drafts.dart';
import '../core/app_state.dart';
import '../core/buttons.dart';
import '../core/chips.dart';
import '../core/choices.dart';
import '../core/failure_text.dart';
import '../core/fields.dart';
import '../core/formats.dart';
import '../core/notices.dart';
import '../core/page.dart';
import '../core/sheets.dart';
import '../projects/project_linking.dart';
import '../projects/widgets/project_texts.dart';
import 'track_form_view_model.dart';
import 'track_labels.dart';
import 'tracks_screen.dart';
import 'widgets/track_links.dart';

class TrackScreen extends StatelessWidget {
  const TrackScreen({this.entryId, super.key});

  final String? entryId;

  @override
  Widget build(BuildContext context) => ChangeNotifierProvider(
    key: ValueKey(entryId),
    create: (context) => TrackFormViewModel(
      context.read(),
      context.read(),
      context.read(),
      entryId: entryId,
    ),
    child: const _Track(),
  );
}

class _Track extends StatefulWidget {
  const _Track();

  @override
  State<_Track> createState() => _TrackState();
}

class _TrackState extends State<_Track> {
  final Map<TrackField, FocusNode> _focus = {
    for (final field in TrackField.values) field: FocusNode(),
  };
  late final TrackFormViewModel _model = context.read();
  late final AppLifecycleListener _lifecycle;
  bool _isLeaving = false;

  @override
  void initState() {
    super.initState();
    _lifecycle = AppLifecycleListener(onInactive: _model.keepDraft);
  }

  @override
  void dispose() {
    _lifecycle.dispose();
    for (final node in _focus.values) {
      node.dispose();
    }
    super.dispose();
  }

  void _leave() {
    _isLeaving = true;
    context.go(originOf(context) ?? '/tracks');
  }

  Future<void> _discard(TrackFormViewModel model) async {
    final messages = Messages.of(context);
    final isDiscarded = await showConfirm(
      context,
      title: messages.trackDiscardTitle,
      paragraphs: const [],
      action: messages.trackDiscard,
      cancel: messages.trackKeepEditing,
      kind: ButtonKind.destructive,
      needsConnection: false,
      onConfirm: () async => const ActionDone(),
    );
    if (isDiscarded) await model.discardDraft();
  }

  Future<void> _save(TrackFormViewModel model) async {
    final messages = Messages.of(context);
    FocusScope.of(context).unfocus();
    final result = await model.save(
      isOffline: context.read<AppState>().isOffline,
    );
    if (!mounted) return;
    switch (result) {
      case TrackSaveResult.saved:
        showNotice(context, messages.tracksSaved);
        _leave();
      case TrackSaveResult.queued:
        showNotice(context, messages.tracksQueuedSaved);
        _leave();
      case TrackSaveResult.unkept:
        showNotice(context, messages.trackDraftNotKept);
        _leave();
      case TrackSaveResult.gone:
        showNotice(context, messages.trackNotFound);
        _leave();
      case TrackSaveResult.failed:
        final first = TrackField.values.where(model.refuses).firstOrNull;
        if (first != null) focusField(_focus[first]!);
    }
  }

  Future<void> _delete(TrackFormViewModel model) async {
    final isDeleted = await confirmDeleteTrack(
      context,
      model.entry!,
      model.delete,
    );
    if (isDeleted && mounted) _leave();
  }

  @override
  Widget build(BuildContext context) {
    final messages = Messages.of(context);
    final model = context.watch<TrackFormViewModel>();
    final isOffline = context.watch<AppState>().isOffline;
    final title = model.isNew ? messages.tracksNew : messages.trackEditTitle;
    if (model.isGone) {
      return AppPage(
        title: title,
        children: [
          NotFoundPanel(
            title: messages.trackNotFound,
            action: messages.commonBack,
            onAction: _leave,
          ),
        ],
      );
    }
    if (!model.isReady) {
      final failure = model.loadFailure;
      return AppPage(
        title: title,
        children: [
          if (failure == null)
            SkeletonList(count: 4, height: 64, label: messages.commonLoading)
          else
            ErrorState(
              message: isOffline
                  ? messages.tracksOffline
                  : failureText(
                      messages,
                      failure,
                      fallback: messages.tracksLoadFailed,
                    ),
              action: messages.commonTryAgain,
              onAction: () => unawaited(model.load()),
            ),
        ],
      );
    }
    final page = AppPage(
      title: title,
      isForm: true,
      canPop: !model.isBusy,
      backTo: originOf(context),
      result: _problem(context, model),
      bottom: AppButton(
        label: messages.commonSave,
        isBusy: model.isBusy,
        disabledReason: model.needsTitle
            ? messages.trackNeedsTitle
            : model.hasBadFields
            ? messages.commonFixFields
            : model.isChanged
            ? null
            : messages.commonNothingChanged,
        onPressed: model.canSave ? () => unawaited(_save(model)) : null,
      ),
      children: _form(context, model, isOffline: isOffline),
    );
    return PopScope(
      onPopInvokedWithResult: (didPop, _) =>
          unawaited(_left(model, didPop: didPop)),
      child: page,
    );
  }

  Future<void> _left(TrackFormViewModel model, {required bool didPop}) async {
    if (_isLeaving || model.isBusy) return;
    if (!didPop && originOf(context) == null) return;
    if (!model.isChanged || model.isQueued) return;
    final messages = Messages.of(context);
    final messenger = ScaffoldMessenger.of(context);
    final isKept = await model.keepDraft();
    tellWith(
      messenger,
      isKept ? messages.trackDraftKept : messages.trackDraftNotKept,
    );
  }

  static Widget? _problem(BuildContext context, TrackFormViewModel model) {
    final problem = model.problem;
    if (problem == null) return null;
    final messages = Messages.of(context);
    final isChanged = problem == TrackDraftProblem.changed;
    return StatusBanner(
      title: switch (problem) {
        TrackDraftProblem.changed => messages.trackChanged,
        TrackDraftProblem.gone => messages.trackNotFound,
        TrackDraftProblem.projectDeleted => messages.trackProjectDeleted,
        TrackDraftProblem.full => messages.trackLimit,
        TrackDraftProblem.uncertain => messages.trackMaybeSaved,
        TrackDraftProblem.refused =>
          model.hasRefusedFields
              ? messages.commonFixFields
              : messages.trackSaveFailed,
      },
      kind: BannerKind.error,
      onClose: model.closeProblem,
      action: isChanged ? messages.trackReload : null,
      onAction: () => unawaited(model.reload()),
      otherAction: isChanged ? messages.conflictCopyYours : null,
      onOtherAction: () => unawaited(
        copyText(
          context,
          [
            model.title,
            model.body,
          ].where((text) => text.trim().isNotEmpty).join('\n\n'),
          message: messages.conflictCopied,
        ),
      ),
    );
  }

  List<Widget> _form(
    BuildContext context,
    TrackFormViewModel model, {
    required bool isOffline,
  }) {
    final messages = Messages.of(context);
    final formats = Formats.of(context);
    final entry = model.entry;
    final project = model.project;
    String? refused(TrackField field) =>
        model.refuses(field) ? messages.editorIssueGeneric : null;
    return [
      if (model.wasRestored) ...[
        StatusBanner(
          title: model.isQueued
              ? messages.tracksQueued
              : messages.trackDraftRestored,
          action: messages.trackDraftDiscard,
          onAction: () => unawaited(_discard(model)),
        ),
        const SizedBox(height: 16),
      ],
      if (entry != null && entry.isFromAssistant) ...[
        MutedText(messages.trackByAssistant(formats.time(entry.updatedAt))),
        const SizedBox(height: 16),
      ],
      Focus(
        focusNode: _focus[TrackField.date],
        child: PickerField(
          label: messages.trackDate,
          value: formats.trackDate(model.date),
          icon: Icons.calendar_today_outlined,
          error: refused(TrackField.date),
          onPressed: () => unawaited(_pickDate(model)),
        ),
      ),
      Focus(
        focusNode: _focus[TrackField.kind],
        child: FieldBlock(
          label: messages.trackKind,
          error: refused(TrackField.kind),
          child: ChoicePills<TrackKind>(
            choices: [
              for (final kind in TrackKind.values)
                Choice(kind, trackKindLabel(messages, kind)),
            ],
            selected: model.kind,
            onSelected: (kind) =>
                model.set(TrackField.kind, () => model.kind = kind),
          ),
        ),
      ),
      CommitField(
        key: ValueKey('title-${model.generation}'),
        label: messages.trackTitle,
        value: model.title,
        placeholder: messages.trackTitleExample,
        isRequired: true,
        focusNode: _focus[TrackField.title],
        capitalization: TextCapitalization.sentences,
        hint: counterHint(messages, model.title, maxTrackTitleLength),
        maxLength: maxTrackTitleLength,
        error: refused(TrackField.title),
        onChanged: (value) =>
            model.set(TrackField.title, () => model.title = value),
      ),
      CommitField(
        key: ValueKey('body-${model.generation}'),
        label: messages.trackDetails,
        value: model.body,
        minLines: 6,
        maxLines: null,
        focusNode: _focus[TrackField.body],
        capitalization: TextCapitalization.sentences,
        hint: model.bodyBytes >= maxTrackBodyBytes * 0.9 && !model.bodyTooLong
            ? '${messages.trackDetailsHint} ${messages.trackNearLimit}'
            : messages.trackDetailsHint,
        error: model.bodyTooLong
            ? messages.trackOverLimit
            : refused(TrackField.body),
        onChanged: (value) =>
            model.set(TrackField.body, () => model.body = value),
      ),
      Focus(
        focusNode: _focus[TrackField.technologies],
        child: ChipInput(
          label: messages.trackTechnologies,
          values: model.technologies,
          suggestions: model.suggestions,
          hint:
              refused(TrackField.technologies) ??
              messages.projectTechnologiesHintTouch,
          maxCount: maxTrackTechnologies,
          maxLength: maxTrackTechnologyLength,
          fullMessage: messages.projectsTechnologiesFull(maxTrackTechnologies),
          tooLongMessage: messages.projectsTechnologyTooLong(
            maxTrackTechnologyLength,
          ),
          removeName: messages.projectsRemoveTechnology,
          onTyped: model.typeTechnology,
          onChanged: (values) => model.set(
            TrackField.technologies,
            () => model.technologies = values,
          ),
        ),
      ),
      Focus(
        focusNode: _focus[TrackField.links],
        child: TrackLinksField(error: refused(TrackField.links)),
      ),
      Focus(
        focusNode: _focus[TrackField.project],
        child: PickerField(
          label: messages.trackProject,
          value: model.projectId == null
              ? messages.trackNoProject
              : project == null
              ? messages.trackProject
              : projectName(messages, project),
          error: refused(TrackField.project),
          onPressed: () => unawaited(_pickProject(model)),
        ),
      ),
      if (entry != null)
        AppButton(
          label: messages.trackDelete,
          kind: ButtonKind.destructive,
          needsConnection: true,
          isOffline: isOffline,
          onPressed: model.isBusy ? null : () => unawaited(_delete(model)),
        ),
    ];
  }

  Future<void> _pickDate(TrackFormViewModel model) async {
    final today = DateTime.now().toUtc();
    final chosen = await showDatePicker(
      context: context,
      initialDate: DateTime.parse(model.date),
      firstDate: DateTime(1970),
      lastDate: DateTime(today.year, today.month, today.day + 1),
    );
    if (chosen == null) return;
    model.set(
      TrackField.date,
      () => model.date = TrackFormViewModel.trackDay(chosen),
    );
  }

  Future<void> _pickProject(TrackFormViewModel model) async {
    final messages = Messages.of(context);
    final chosen = await chooseProject(
      context,
      title: messages.trackProject,
      projects: model.projects,
      selected: model.projectId ?? '',
      none: messages.trackNoProject,
    );
    if (chosen == null) return;
    model.set(
      TrackField.project,
      () => model.projectId = chosen.isEmpty ? null : chosen,
    );
  }
}
