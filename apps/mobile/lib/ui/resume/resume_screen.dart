import 'dart:async';

import 'package:go_router/go_router.dart';
import 'package:material_ui/material_ui.dart';
import 'package:provider/provider.dart';

import '../../document/document_view.dart';
import '../../document/json.dart';
import '../../document/resume.dart';
import '../../l10n/generated/messages.dart';
import '../../repositories/resume_repository.dart';
import '../core/app_state.dart';
import '../core/buttons.dart';
import '../core/choices.dart';
import '../core/colors.dart';
import '../core/device_services.dart';
import '../core/page.dart';
import '../core/sheets.dart';
import '../core/status.dart';
import '../preview/preview_pane.dart';
import '../resumes/resume_actions.dart';
import 'personal_screen.dart';
import 'resume_view_model.dart';
import 'section_labels.dart';
import 'share_sheet.dart';
import 'widgets/resume_banners.dart';
import 'widgets/section_picker.dart';

class ResumeHome extends StatelessWidget {
  const ResumeHome({super.key});

  @override
  Widget build(BuildContext context) {
    final isWide = MediaQuery.sizeOf(context).width >= wideLayout;
    if (!isWide) return const ResumeScreen();
    final view = context.select<ResumeViewModel, ResumeView>(
      (model) => model.view,
    );
    return view == ResumeView.preview
        ? AppPage(
            title: Messages.of(context).editorPreview,
            leading: const SizedBox.shrink(),
            children: const [PreviewPane()],
          )
        : const PersonalScreen(isRoot: true);
  }
}

class ResumeScreen extends StatelessWidget {
  const ResumeScreen({this.isPane = false, super.key});

  final bool isPane;

  @override
  Widget build(BuildContext context) {
    final messages = Messages.of(context);
    final model = context.watch<ResumeViewModel>();
    final base = '/resumes/${model.resumeId}';
    final showsPreview = model.view == ResumeView.preview && !isPane;
    return EditPage(
      title: model.metadata.title,
      isPane: isPane,
      leading: BackButton(
        onPressed: () => context.go(originOf(context) ?? '/resumes'),
      ),
      backTo: originOf(context),
      onRefresh: model.refresh,
      actions: [
        NamedIconButton(
          icon: shareIcon(context),
          name: messages.listShare,
          onPressed: () =>
              unawaited(showShareSheet(context, model.savedMetadata)),
        ),
        NamedIconButton(
          icon: moreIcon(context),
          name: messages.commonMore,
          onPressed: () => unawaited(_menu(context, model)),
        ),
      ],
      bottom: AppButton(
        label: messages.editorPublish,
        kind: ButtonKind.seal,
        onPressed: () => context.go('$base/publish'),
      ),
      children: [
        SegmentedPill(
          choices: [
            Choice(ResumeView.edit, messages.editorEdit),
            Choice(ResumeView.preview, messages.editorPreview),
          ],
          selected: model.view,
          onSelected: (view) {
            model.view = view;
            if (isPane) context.go(base);
          },
        ),
        const SizedBox(height: 8),
        _PublicStrip(metadata: model.savedMetadata),
        const ResumeBanners(),
        const SizedBox(height: 8),
        if (showsPreview) const PreviewPane() else const _Outline(),
      ],
    );
  }

  static Future<void> _menu(BuildContext context, ResumeViewModel model) {
    final messages = Messages.of(context);
    final state = context.read<AppState>();
    final base = '/resumes/${model.resumeId}';
    final pending = model.savedMetadata.pendingChangeCount;
    MenuItem open(String label, IconData icon, String path) => MenuItem(
      label: label,
      icon: icon,
      onSelected: () => context.go('$base/$path'),
    );
    return showRowMenu(
      context,
      title: model.metadata.title,
      items: [
        open(messages.resumeDetails, Icons.badge_outlined, 'details'),
        open(messages.resumeArrange, Icons.swap_vert, 'arrange'),
        open(messages.editorHistory, Icons.history, 'history'),
        if (state.offers.changeReview)
          MenuItem(
            label: messages.editorProposals,
            icon: Icons.difference_outlined,
            name: pending > 0 ? messages.proposalsToolName(pending) : null,
            trailing: pending > 0 ? CoinBadge(pending) : null,
            onSelected: () => context.go('$base/proposals'),
          ),
        open(messages.shellViews, Icons.bar_chart, 'views'),
        MenuItem(
          label: messages.resumeDesignOnWeb,
          icon: Icons.open_in_new,
          onSelected: () => openResumeOnWeb(context, model.resumeId),
        ),
        MenuItem(
          label: messages.listDeleteTitle,
          icon: Icons.delete_outline,
          isDestructive: true,
          onSelected: () => unawaited(_delete(context, model)),
        ),
      ],
    );
  }

  static Future<void> _delete(
    BuildContext context,
    ResumeViewModel model,
  ) async {
    final router = GoRouter.of(context);
    final resumes = context.read<ResumeRepository>();
    final summary = model.queue!.accepted.summary;
    final deleted = await confirmDeleteResume(
      context,
      summary,
      ({isResend = false}) => resumes.delete(summary, isResend: isResend),
    );
    if (deleted) router.go('/resumes');
  }
}

void openResumeOnWeb(BuildContext context, String resumeId, {String? panel}) =>
    unawaited(
      context.read<DeviceServices>().openInBrowser(
        context
            .read<AppState>()
            .info
            .web('/app/resumes/$resumeId')
            .replace(queryParameters: panel == null ? null : {'panel': panel}),
      ),
    );

class _PublicStrip extends StatelessWidget {
  const _PublicStrip({required this.metadata});

  final ResumeMetadata metadata;

  @override
  Widget build(BuildContext context) {
    final messages = Messages.of(context);
    final isPublic = metadata.isPublic;
    return Semantics(
      button: isPublic,
      child: InkWell(
        onTap: isPublic
            ? () => unawaited(showShareSheet(context, metadata))
            : null,
        child: ConstrainedBox(
          constraints: const BoxConstraints(minHeight: 48),
          child: Padding(
            padding: const EdgeInsets.symmetric(vertical: 8),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                if (isPublic)
                  PublicLink(slug: metadata.slug!)
                else
                  const StateMark(StateMarkKind.draft),
                MutedText(
                  isPublic ? messages.statePublicNote : messages.stateDraftNote,
                  style: context.text.bodySmall,
                ),
              ],
            ),
          ),
        ),
      ),
    );
  }
}

class _Outline extends StatelessWidget {
  const _Outline();

  @override
  Widget build(BuildContext context) {
    final messages = Messages.of(context);
    final model = context.watch<ResumeViewModel>();
    final base = '/resumes/${model.resumeId}';
    final personal = personalOf(model.document);
    final locale = Locale(model.metadata.lng);
    final sections = model.sections;
    final hasBoth =
        sections.map((section) => section.column).toSet().length ==
        SectionColumn.values.length;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        _OutlineRow(
          icon: Icons.person_outline,
          title: messages.editorPersonalDetails,
          detail: [
            personal['fullName'],
            personal['headline'],
          ].whereType<String>().where((part) => part.isNotEmpty).join(' · '),
          detailLocale: locale,
          onPressed: () => context.go('$base/personal'),
        ),
        for (final column in SectionColumn.values) ...[
          if (hasBoth)
            Padding(
              padding: const EdgeInsets.only(top: 16, bottom: 4),
              child: Semantics(
                header: true,
                child: Text(
                  column == SectionColumn.main
                      ? messages.arrangeMainGroup
                      : messages.arrangeSidebarGroup,
                  style: context.text.titleSmall,
                ),
              ),
            ),
          for (final section in sections)
            if (section.column == column)
              _OutlineRow(
                icon: sectionIcon(section.type),
                title: sectionName(messages, section.fields),
                detail: _sectionDetail(messages, section.entries),
                onPressed: () => context.go(
                  '$base/sections/${Uri.encodeComponent(section.key)}',
                ),
              ),
        ],
        const SizedBox(height: 16),
        Align(
          alignment: AlignmentDirectional.centerStart,
          child: AppButton(
            label: messages.editorAddSection,
            icon: Icons.add,
            kind: ButtonKind.outline,
            onPressed: () => unawaited(_add(context, model)),
          ),
        ),
        const SizedBox(height: 16),
        WebLinkRow(
          title: messages.resumeDesignOnWeb,
          note: messages.resumeDesignOnWebNote,
          onPressed: () => openResumeOnWeb(context, model.resumeId),
        ),
      ],
    );
  }

  static String _sectionDetail(Messages messages, List<Json> entries) {
    final hidden = entries.where((entry) => entry['isHidden'] == true).length;
    return [
      if (entries.isEmpty)
        messages.resumeNoEntries
      else
        messages.resumeEntries(entries.length),
      if (hidden > 0) messages.resumeHiddenCount(hidden),
    ].join(' · ');
  }

  static Future<void> _add(BuildContext context, ResumeViewModel model) async {
    final router = GoRouter.of(context);
    final key = await addSection(context, model);
    if (key != null) {
      router.go(
        '/resumes/${model.resumeId}/sections/${Uri.encodeComponent(key)}',
      );
    }
  }
}

class _OutlineRow extends StatelessWidget {
  const _OutlineRow({
    required this.icon,
    required this.title,
    required this.detail,
    required this.onPressed,
    this.detailLocale,
  });

  final IconData icon;
  final String title;
  final String detail;
  final Locale? detailLocale;
  final VoidCallback onPressed;

  @override
  Widget build(BuildContext context) => MergeSemantics(
    child: Semantics(
      button: true,
      child: InkWell(
        onTap: onPressed,
        child: ConstrainedBox(
          constraints: const BoxConstraints(minHeight: 56),
          child: Padding(
            padding: const EdgeInsets.symmetric(vertical: 8, horizontal: 4),
            child: Row(
              children: [
                Icon(icon, color: context.colors.onSurfaceVariant),
                const SizedBox(width: 12),
                Expanded(
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Text(title, style: context.text.titleMedium),
                      if (detail.isNotEmpty)
                        Text(
                          detail,
                          locale: detailLocale,
                          style: context.text.bodyMedium?.copyWith(
                            color: context.colors.onSurfaceVariant,
                          ),
                        ),
                    ],
                  ),
                ),
                const Icon(Icons.chevron_right),
              ],
            ),
          ),
        ),
      ),
    ),
  );
}
