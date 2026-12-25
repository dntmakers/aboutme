import 'dart:async';

import 'package:material_ui/material_ui.dart';
import 'package:provider/provider.dart';

import '../../../l10n/generated/messages.dart';
import '../../../repositories/publish_repository.dart';
import '../../core/app_state.dart';
import '../../core/choices.dart';
import '../../core/colors.dart';
import '../../core/fields.dart';
import '../../core/page.dart';
import '../../core/sheets.dart';
import '../publish_view_model.dart';

class AccessFields extends StatelessWidget {
  const AccessFields({super.key});

  @override
  Widget build(BuildContext context) {
    final messages = Messages.of(context);
    final model = context.watch<PublishViewModel>();
    final offers = context.watch<AppState>().offers;
    final draft = model.draft;
    final isBusy = model.isBusy;
    final needsLive = isBusy || !draft.live;
    final showcaseIssue = model.issueOf('showcaseEnabled');
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        GroupTitle(messages.publishOptions),
        SwitchRow(
          label: messages.publishLive,
          help: messages.publishLiveHelp,
          value: draft.live,
          onChanged: isBusy ? null : (live) => model.setLive(live: live),
        ),
        SwitchRow(
          label: messages.publishDownload,
          help: messages.publishDownloadHelp,
          value: draft.downloadEnabled,
          onChanged: needsLive
              ? null
              : (value) => model.change(draft.copyWith(downloadEnabled: value)),
        ),
        SwitchRow(
          label: messages.publishDiscovery,
          help: draft.signInToView
              ? messages.publishDiscoveryOffForSignIn
              : messages.publishDiscoveryHelp,
          value: draft.seoGeoEnabled,
          onChanged: needsLive || draft.signInToView
              ? null
              : (value) => model.change(draft.copyWith(seoGeoEnabled: value)),
        ),
        if (offers.signInToView || draft.signInToView)
          SwitchRow(
            label: messages.publishSignInToView,
            help: messages.publishSignInToViewHelp,
            value: draft.signInToView,
            onChanged: isBusy
                ? null
                : (value) => model.change(
                    value
                        ? draft.copyWith(
                            signInToView: true,
                            seoGeoEnabled: false,
                          )
                        : draft.copyWith(signInToView: false),
                  ),
          ),
        SwitchRow(
          label: messages.publishShowcaseLabel,
          help: !draft.live
              ? messages.publishShowcaseNeedsPublic
              : draft.signInToView
              ? messages.publishShowcaseNeedsOpenView
              : messages.publishShowcaseHelp,
          value: draft.showcaseEnabled,
          error: showcaseIssue == 'requires_open_view'
              ? messages.publishShowcaseIssueOpenView
              : showcaseIssue == null
              ? null
              : messages.publishIssueRequiresLive,
          onChanged:
              isBusy ||
                  !draft.showcaseEnabled && (!draft.live || draft.signInToView)
              ? null
              : (value) => model.change(draft.copyWith(showcaseEnabled: value)),
        ),
        if (draft.showcaseEnabled)
          PickerField(
            label: messages.publishShowcaseRoleLabel,
            hint: messages.publishShowcaseRoleHint,
            value: _roleName(messages, draft.showcaseRole),
            onPressed: needsLive || draft.signInToView
                ? null
                : () => unawaited(_chooseRole(context, model)),
          ),
        if (offers.changeReview) ...[
          SwitchRow(
            label: messages.publishReviewLabel,
            help: draft.live
                ? messages.publishReviewHelp
                : '${messages.publishReviewHelp} '
                      '${messages.publishReviewNeedsPublic}',
            value: draft.reviewEnabled,
            onChanged: needsLive
                ? null
                : (value) => model.change(draft.copyWith(reviewEnabled: value)),
          ),
          if (model.turnsReviewOff)
            Container(
              margin: const EdgeInsets.only(bottom: 16),
              padding: const EdgeInsets.all(12),
              decoration: BoxDecoration(
                color: context.colors.surfaceDim,
                borderRadius: BorderRadius.circular(10),
              ),
              child: Text(
                [
                  messages.publishReviewOffWarning,
                  if (model.waiting > 0)
                    messages.publishReviewOffWaiting(model.waiting),
                ].join(' '),
                style: context.text.bodyMedium,
              ),
            ),
        ],
      ],
    );
  }

  static Future<void> _chooseRole(
    BuildContext context,
    PublishViewModel model,
  ) async {
    final messages = Messages.of(context);
    final chosen = await showChoices<String>(
      context,
      title: messages.publishShowcaseRoleLabel,
      selected: model.draft.showcaseRole ?? '',
      choices: [
        Choice('', messages.publishShowcaseNoRole),
        for (final role in showcaseRoles)
          Choice(role, _roleName(messages, role)),
      ],
    );
    if (chosen == null) return;
    model.change(
      chosen.isEmpty
          ? model.draft.copyWith(clearRole: true)
          : model.draft.copyWith(showcaseRole: chosen),
    );
  }
}

String _roleName(Messages messages, String? role) => switch (role) {
  'backend' => messages.publishShowcaseRolesBackend,
  'frontend' => messages.publishShowcaseRolesFrontend,
  'mobile' => messages.publishShowcaseRolesMobile,
  'devops' => messages.publishShowcaseRolesDevops,
  'data-ai' => messages.publishShowcaseRolesDataAi,
  'qa' => messages.publishShowcaseRolesQa,
  'fresher' => messages.publishShowcaseRolesFresher,
  'brse' => messages.publishShowcaseRolesBrse,
  'security' => messages.publishShowcaseRolesSecurity,
  null || '' => messages.publishShowcaseNoRole,
  _ => messages.publishShowcaseRolesOther,
};
