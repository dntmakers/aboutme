import 'dart:async';

import 'package:material_ui/material_ui.dart';
import 'package:provider/provider.dart';

import '../../document/document_view.dart';
import '../../document/json.dart';
import '../../l10n/generated/messages.dart';
import '../../repositories/outcome.dart';
import '../../repositories/publish_repository.dart';
import '../../repositories/resume_repository.dart';
import '../core/app_state.dart';
import '../core/buttons.dart';
import '../core/colors.dart';
import '../core/device_services.dart';
import '../core/failure_text.dart';
import '../core/fields.dart';
import '../core/notices.dart';
import '../core/page.dart';
import '../core/sheets.dart';
import '../resume/resume_view_model.dart';
import '../resume/widgets/resume_banners.dart';
import 'publish_view_model.dart';
import 'widgets/access_fields.dart';
import 'widgets/page_fields.dart';
import 'widgets/publish_issue.dart';
import 'widgets/seal_stamp.dart';

class PublishScreen extends StatelessWidget {
  const PublishScreen({super.key});

  @override
  Widget build(BuildContext context) => ChangeNotifierProvider(
    create: (context) => PublishViewModel(
      context.read<ResumeViewModel>(),
      context.read<PublishRepository>(),
    ),
    child: const _PublishForm(),
  );
}

class _PublishForm extends StatefulWidget {
  const _PublishForm();

  @override
  State<_PublishForm> createState() => _PublishFormState();
}

class _PublishFormState extends State<_PublishForm> {
  final Map<String, FocusNode> _fields = {
    for (final field in const ['slug', 'publicTitle', 'faviconEmoji'])
      field: FocusNode(),
  };

  @override
  void dispose() {
    for (final node in _fields.values) {
      node.dispose();
    }
    super.dispose();
  }

  void _showProblem(PublishViewModel model) {
    for (final MapEntry(key: field, value: node) in _fields.entries) {
      if (model.issueOf(field) != null) return focusField(node);
    }
  }

  @override
  Widget build(BuildContext context) {
    final messages = Messages.of(context);
    final model = context.watch<PublishViewModel>();
    return AppPage(
      title: messages.publishTitle,
      isForm: true,
      result: model.result == PublishResult.kept
          ? StatusBanner(
              title: messages.publishPrivate,
              kind: BannerKind.success,
              onClose: model.closeResult,
            )
          : model.failure == null || model.hasFieldIssue
          ? null
          : _Failure(model: model),
      resultId: model.results,
      bottom: _Submit(onProblem: () => _showProblem(model)),
      children: [
        const ConflictBanner(),
        MutedText(messages.publishStagedNote, style: context.text.bodyLarge),
        const SizedBox(height: 16),
        const _Outcome(),
        _Address(model: model, focus: _fields['slug']!),
        const AccessFields(),
        PageFields(
          title: _fields['publicTitle']!,
          icon: _fields['faviconEmoji']!,
        ),
        const SizedBox(height: 8),
        _Summary(model: model),
      ],
    );
  }
}

class _Address extends StatelessWidget {
  const _Address({required this.model, required this.focus});

  final PublishViewModel model;
  final FocusNode focus;

  @override
  Widget build(BuildContext context) {
    final messages = Messages.of(context);
    final code = model.issueOf('slug');
    return CommitField(
      label: messages.publishSlug,
      value: model.draft.slug,
      focusNode: focus,
      prefix: 'aboutme.vn/',
      keyboardType: TextInputType.visiblePassword,
      isRequired: true,
      isLast: true,
      isEnabled: !model.isBusy,
      hint: messages.publishSlugError,
      error: switch (code) {
        'slug_taken' => messages.publishSlugTaken,
        final String code => publishIssueText(messages, code),
        null => null,
      },
      check: (value) =>
          value.trim().isEmpty ||
              value.trim() == model.stored.slug ||
              isPublicSlug(value.trim())
          ? null
          : messages.publishIssueInvalidFormat,
      onChanged: (value) =>
          model.change(model.draft.copyWith(slug: value.trim())),
    );
  }
}

class _Summary extends StatelessWidget {
  const _Summary({required this.model});

  final PublishViewModel model;

  @override
  Widget build(BuildContext context) {
    final messages = Messages.of(context);
    final settings = model.draft;
    final slug = settings.slug.trim();
    final link = 'aboutme.vn/$slug';
    final document = context.watch<ResumeViewModel>().document;
    final lines = settings.live
        ? [
            if (slug.isNotEmpty)
              settings.signInToView
                  ? messages.publishSummarySignIn(link)
                  : messages.publishSummaryLive(link),
            messages.publishShows(_shown(messages, document).join(', ')),
            if (settings.offersDownload) messages.publishSummaryPdf,
            if (settings.isFindable) messages.publishSummarySearch,
            if (settings.isInShowcase) messages.publishSummaryShowcase,
          ]
        : [
            if (model.stored.live)
              messages.publishSummaryOff('aboutme.vn/${model.stored.slug}')
            else
              messages.publishSummaryPrivate,
          ];
    return Semantics(
      liveRegion: true,
      child: Text(lines.join(' '), style: context.text.bodyMedium),
    );
  }

  static List<String> _shown(Messages messages, Json document) {
    final contacts = contactsOf(document).where(
      (contact) =>
          contact['isHidden'] != true &&
          (contact['value'] as String? ?? '').isNotEmpty,
    );
    final sections = [
      for (final section in placedSections(document))
        [
          for (final entry in section.entries)
            if (entry['isHidden'] != true) entry,
        ],
    ].where((entries) => entries.isNotEmpty);
    final projects = {
      for (final entries in sections)
        for (final entry in entries) ?entry['projectId'],
    };
    return [
      messages.publishShowsName,
      if (photoOf(document) != null) messages.publishShowsPhoto,
      if (contacts.isNotEmpty) messages.publishShowsContacts(contacts.length),
      if (sections.isNotEmpty) messages.publishShowsSections(sections.length),
      if (projects.isNotEmpty) messages.publishShowsProjects(projects.length),
    ];
  }
}

class _Failure extends StatelessWidget {
  const _Failure({required this.model});

  final PublishViewModel model;

  @override
  Widget build(BuildContext context) => StatusBanner(
    title: _text(Messages.of(context), model.failure!),
    kind: BannerKind.error,
    onClose: model.closeFailure,
  );

  String _text(Messages messages, Failure failure) {
    if (failure.code == unsentChangesCode) return messages.publishBlockedSaving;
    if (failure.isUncertain) {
      return model.draft.live
          ? messages.publishUnknown
          : messages.publishUnknownPrivate;
    }
    return switch (failure.kind) {
      FailureKind.changed => messages.publishStale,
      FailureKind.busy => messages.publishRateLimited,
      FailureKind.refused => switch (failure.issues.firstOrNull) {
        final issue? => publishIssueText(messages, issue.code),
        _ => messages.publishInvalid,
      },
      _ => failureText(
        messages,
        failure,
        fallback: messages.publishFailedGeneric,
      ),
    };
  }
}

class _Outcome extends StatelessWidget {
  const _Outcome();

  @override
  Widget build(BuildContext context) {
    final messages = Messages.of(context);
    final model = context.watch<PublishViewModel>();
    final slug = model.stored.slug;
    final address = context.read<AppState>().info.publicAddress(slug);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        SealStamp(isShown: model.result == PublishResult.published, slug: slug),
        if (model.result == PublishResult.published) ...[
          StatusBanner(
            title: messages.publishPublished,
            kind: BannerKind.success,
          ),
          const SizedBox(height: 12),
          Wrap(
            spacing: 8,
            runSpacing: 8,
            children: [
              AppButton(
                label: messages.publishCopyLink,
                icon: Icons.copy,
                kind: ButtonKind.outline,
                onPressed: () => unawaited(
                  copyText(
                    context,
                    address.toString(),
                    message: messages.shareLinkCopied,
                  ),
                ),
              ),
              Builder(
                builder: (context) => AppButton(
                  label: messages.shareLink,
                  icon: shareIcon(context),
                  kind: ButtonKind.outline,
                  onPressed: () {
                    final box = context.findRenderObject()! as RenderBox;
                    unawaited(
                      context.read<DeviceServices>().shareLink(
                        address,
                        title: context
                            .read<ResumeViewModel>()
                            .savedMetadata
                            .title,
                        origin: box.localToGlobal(Offset.zero) & box.size,
                      ),
                    );
                  },
                ),
              ),
            ],
          ),
          const SizedBox(height: 16),
        ],
      ],
    );
  }
}

class _Submit extends StatelessWidget {
  const _Submit({required this.onProblem});

  final VoidCallback onProblem;

  @override
  Widget build(BuildContext context) {
    final messages = Messages.of(context);
    final model = context.watch<PublishViewModel>();
    final isLive = model.draft.live;
    return AppButton(
      label: model.isBusy
          ? (isLive ? messages.publishPublishing : messages.stateSaving)
          : model.isUncertain
          ? (isLive ? messages.publishRetry : messages.commonTryAgain)
          : model.isUnpublishing
          ? messages.publishUnpublish
          : model.stored.live
          ? messages.publishUpdate
          : isLive
          ? messages.publishPublish
          : messages.commonSave,
      kind: isLive
          ? ButtonKind.seal
          : model.isUnpublishing
          ? ButtonKind.destructive
          : ButtonKind.primary,
      isBusy: model.isBusy,
      needsConnection: true,
      isOffline: context.watch<AppState>().isOffline,
      disabledReason: switch (model.block) {
        PublishBlock.none => null,
        PublishBlock.saving => messages.publishBlockedSaving,
        PublishBlock.conflict => messages.publishBlockedConflict,
        PublishBlock.issue => messages.publishBlockedIssue,
        PublishBlock.address => messages.publishNeedsAddress,
        PublishBlock.fields => messages.commonFixFields,
        PublishBlock.unchanged =>
          isLive
              ? messages.commonNothingChanged
              : messages.publishSummaryPrivate,
      },
      onPressed: model.canSubmit
          ? () => unawaited(_submit(context, model))
          : null,
    );
  }

  Future<void> _submit(BuildContext context, PublishViewModel model) async {
    final messages = Messages.of(context);
    final link = 'aboutme.vn/${model.stored.slug}';
    final asks = model.isUnpublishing || model.changesAddress;
    if (asks && !model.isUncertain) {
      final isSure = await showConfirm(
        context,
        title: model.isUnpublishing
            ? messages.publishUnpublishTitle
            : messages.publishAddressTitle,
        paragraphs: model.isUnpublishing
            ? [messages.publishSummaryOff(link), messages.publishUnpublishNote]
            : [
                messages.publishAddressBody(
                  link,
                  'aboutme.vn/${model.draft.slug.trim()}',
                ),
              ],
        action: model.isUnpublishing
            ? messages.publishUnpublish
            : messages.publishAddressConfirm,
        kind: model.isUnpublishing
            ? ButtonKind.destructive
            : ButtonKind.primary,
        onConfirm: () async => const ActionDone(),
      );
      if (!isSure) return;
    }
    if (!context.mounted) return;
    await sendConfirmed(context, model.submit);
    if (context.mounted) onProblem();
  }
}
