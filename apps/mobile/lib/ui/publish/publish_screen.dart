import 'dart:async';

import 'package:material_ui/material_ui.dart';
import 'package:provider/provider.dart';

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

class _PublishForm extends StatelessWidget {
  const _PublishForm();

  @override
  Widget build(BuildContext context) {
    final messages = Messages.of(context);
    final model = context.watch<PublishViewModel>();
    return AppPage(
      title: messages.publishTitle,
      bottom: const _Submit(),
      children: [
        const ConflictBanner(),
        MutedText(messages.publishStagedNote, style: context.text.bodyLarge),
        const SizedBox(height: 16),
        const _Outcome(),
        _Address(model: model),
        const AccessFields(),
        const PageFields(),
        const SizedBox(height: 8),
        _Summary(settings: model.draft),
      ],
    );
  }
}

class _Address extends StatelessWidget {
  const _Address({required this.model});

  final PublishViewModel model;

  @override
  Widget build(BuildContext context) {
    final messages = Messages.of(context);
    final code = model.issueOf('slug');
    final isUntouched = model.draft.slug.isEmpty && model.stored.slug.isEmpty;
    return CommitField(
      label: messages.publishSlug,
      value: model.draft.slug,
      prefix: 'aboutme.vn/',
      keyboardType: TextInputType.visiblePassword,
      isRequired: true,
      isLast: true,
      isEnabled: !model.isBusy,
      hint: messages.publishSlugError,
      error: switch (code) {
        'slug_taken' => messages.publishSlugTaken,
        final String code => publishIssueText(messages, code),
        null when !model.isSlugValid && !isUntouched =>
          messages.publishIssueInvalidFormat,
        null => null,
      },
      onChanged: (value) =>
          model.change(model.draft.copyWith(slug: value.trim())),
      onCommit: (_) {},
    );
  }
}

String publishIssueText(Messages messages, String code) => switch (code) {
  'required_for_live' => messages.publishIssueRequiredForLive,
  'requires_live' => messages.publishIssueRequiresLive,
  'requires_open_view' => messages.publishShowcaseIssueOpenView,
  'invalid_format' => messages.publishIssueInvalidFormat,
  'reserved' => messages.publishIssueReserved,
  'required' => messages.publishIssueRequired,
  'visible_entry_required' => messages.publishIssueVisibleEntryRequired,
  _ => messages.publishInvalid,
};

class _Summary extends StatelessWidget {
  const _Summary({required this.settings});

  final PublishSettings settings;

  @override
  Widget build(BuildContext context) {
    final messages = Messages.of(context);
    final slug = settings.slug.trim();
    if (slug.isEmpty) return const SizedBox.shrink();
    final link = 'aboutme.vn/$slug';
    final lines = settings.live
        ? [
            if (settings.signInToView)
              messages.publishSummarySignIn(link)
            else
              messages.publishSummaryLive(link),
            if (settings.seoGeoEnabled) messages.publishSummarySearch,
          ]
        : [messages.publishSummaryOff(link)];
    return Semantics(
      liveRegion: true,
      child: Text(lines.join(' '), style: context.text.bodyMedium),
    );
  }
}

class _Outcome extends StatelessWidget {
  const _Outcome();

  @override
  Widget build(BuildContext context) {
    final messages = Messages.of(context);
    final model = context.watch<PublishViewModel>();
    final failure = model.failure;
    if (failure != null) {
      if (failure.kind == FailureKind.reauthRequired) {
        return const SizedBox.shrink();
      }
      return Padding(
        padding: const EdgeInsets.only(bottom: 16),
        child: StatusBanner(
          title: _failureText(messages, model, failure),
          kind: BannerKind.error,
          isAssertive: true,
        ),
      );
    }
    final slug = model.stored.slug;
    final address = context.read<AppState>().info.publicAddress(slug);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        SealStamp(isShown: model.result == PublishResult.published, slug: slug),
        if (model.result != PublishResult.none) ...[
          StatusBanner(
            title: model.result == PublishResult.published
                ? messages.publishPublished
                : messages.publishPrivate,
            kind: BannerKind.success,
          ),
          const SizedBox(height: 12),
        ],
        if (model.result == PublishResult.published) ...[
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

  String _failureText(
    Messages messages,
    PublishViewModel model,
    Failure failure,
  ) {
    if (failure.code == unsentChangesCode) return messages.publishBlockedSaving;
    if (failure.code == 'slug_taken') return messages.publishSlugTaken;
    if (failure.isUncertain) return messages.publishUnknown;
    return switch (failure.kind) {
      FailureKind.changed => messages.publishStale,
      FailureKind.busy => messages.publishRateLimited,
      FailureKind.refused => switch (failure.issues.firstOrNull) {
        final issue? when !model.hasFieldIssue => publishIssueText(
          messages,
          issue.code,
        ),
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

class _Submit extends StatelessWidget {
  const _Submit();

  @override
  Widget build(BuildContext context) {
    final messages = Messages.of(context);
    final model = context.watch<PublishViewModel>();
    return AppButton(
      label: model.isBusy
          ? messages.publishPublishing
          : model.isUncertain
          ? messages.publishRetry
          : model.isUnpublishing
          ? messages.publishUnpublish
          : model.stored.live
          ? messages.publishUpdate
          : messages.publishPublish,
      kind: model.isUnpublishing ? ButtonKind.destructive : ButtonKind.seal,
      isBusy: model.isBusy,
      needsConnection: true,
      isOffline: context.watch<AppState>().isOffline,
      disabledReason: switch (model.block) {
        PublishBlock.none => null,
        PublishBlock.saving => messages.publishBlockedSaving,
        PublishBlock.conflict => messages.publishBlockedConflict,
        PublishBlock.issue => messages.publishBlockedIssue,
      },
      onPressed: model.canSubmit
          ? () => unawaited(_submit(context, model))
          : null,
    );
  }

  static Future<void> _submit(
    BuildContext context,
    PublishViewModel model,
  ) async {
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
    final outcome = await model.submit();
    if (!context.mounted) return;
    if (outcome case Failed(
      failure: Failure(kind: FailureKind.reauthRequired),
    )) {
      await showReauth(context);
    }
  }
}
