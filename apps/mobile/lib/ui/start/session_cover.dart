import 'dart:async';

import 'package:material_ui/material_ui.dart';
import 'package:provider/provider.dart';

import '../../l10n/generated/messages.dart';
import '../../repositories/session_repository.dart';
import '../core/app_state.dart';
import '../core/buttons.dart';
import '../core/colors.dart';
import '../core/logo.dart';
import '../core/notices.dart';
import '../core/page.dart';
import '../core/sheets.dart';
import '../core/unsent_warnings.dart';

Future<bool> confirmSignOut(BuildContext context) async {
  final messages = Messages.of(context);
  final state = context.read<AppState>();
  final kept = await state.keptWork();
  if (!context.mounted) return false;
  return showConfirm(
    context,
    title: messages.signOutTitle,
    paragraphs: [messages.signOutBody, ...unsentWarnings(messages, kept)],
    action: messages.shellLogout,
    cancel: messages.signOutStay,
    kind: ButtonKind.destructive,
    needsConnection: false,
    onConfirm: () async {
      await state.signOut();
      return const ActionDone();
    },
  );
}

class SessionCover extends StatefulWidget {
  const SessionCover({super.key});

  @override
  State<SessionCover> createState() => _SessionCoverState();
}

class _SessionCoverState extends State<SessionCover> {
  KeptWork _kept = const KeptWork();
  bool _isWaiting = false;
  String? _error;

  @override
  void initState() {
    super.initState();
    unawaited(_count());
  }

  Future<void> _count() async {
    final kept = await context.read<AppState>().keptWork();
    if (mounted) setState(() => _kept = kept);
  }

  Future<void> _signIn() async {
    final messages = Messages.of(context);
    final state = context.read<AppState>();
    setState(() {
      _isWaiting = true;
      _error = null;
    });
    final outcome = await state.session.signIn(language: state.language.name);
    if (!mounted) return;
    setState(() {
      _isWaiting = false;
      _error = switch (outcome) {
        SignInOutcome.done || SignInOutcome.otherAccount => null,
        SignInOutcome.cancelled => messages.startCancelled,
        SignInOutcome.offline => messages.startOffline,
        SignInOutcome.unavailable => messages.startUnavailable,
        SignInOutcome.busy => messages.commonBusySoon,
        SignInOutcome.failed => messages.startFailed,
      };
    });
    if (outcome == SignInOutcome.otherAccount) await _choose(state);
  }

  Future<void> _choose(AppState state) async {
    await _count();
    if (!mounted) return state.session.declineOtherAccount();
    if (_kept.isEmpty) return state.session.acceptOtherAccount();
    final messages = Messages.of(context);
    final kept = _kept;
    final goBack = await showDialog<bool>(
      context: context,
      barrierDismissible: false,
      barrierColor: context.brand.overlay,
      builder: (context) => PopScope(
        canPop: false,
        child: DialogFrame(
          title: messages.sessionOtherTitle,
          children: [
            for (final line in [
              if (kept.resumes > 0) messages.sessionOtherBody(kept.resumes),
              if (kept.projects > 0)
                messages.sessionOtherProjects(kept.projects),
              if (kept.tracks > 0) messages.sessionOtherTracks(kept.tracks),
            ])
              Padding(
                padding: const EdgeInsets.only(bottom: 12),
                child: Text(line),
              ),
            ButtonGroup(
              children: [
                AppButton(
                  label: messages.sessionOtherBack,
                  onPressed: () => Navigator.of(context).pop(true),
                ),
                AppButton(
                  label: messages.sessionOtherDiscard,
                  kind: ButtonKind.destructive,
                  onPressed: () => Navigator.of(context).pop(false),
                ),
              ],
            ),
          ],
        ),
      ),
    );
    if (goBack ?? true) {
      await state.session.declineOtherAccount();
    } else {
      await state.session.acceptOtherAccount();
    }
  }

  @override
  Widget build(BuildContext context) {
    final messages = Messages.of(context);
    return AppPage(
      children: [
        const SizedBox(height: 48),
        const Align(
          alignment: AlignmentDirectional.centerStart,
          child: LogoMark(size: 48),
        ),
        const SizedBox(height: 24),
        Semantics(
          header: true,
          namesRoute: true,
          child: Text(messages.sessionTitle, style: context.text.headlineSmall),
        ),
        const SizedBox(height: 8),
        Text(messages.sessionBody, style: context.text.bodyLarge),
        if (!_kept.isEmpty) ...[
          const SizedBox(height: 8),
          Text(messages.sessionKept, style: context.text.bodyLarge),
        ],
        const SizedBox(height: 24),
        if (_error case final String error) ...[
          StatusBanner(title: error, kind: BannerKind.error),
          const SizedBox(height: 16),
        ],
        ButtonGroup(
          children: [
            AppButton(
              label: _isWaiting ? messages.startWaiting : messages.startSignIn,
              onPressed: _isWaiting ? null : () => unawaited(_signIn()),
            ),
            AppButton(
              label: messages.shellLogout,
              kind: ButtonKind.outline,
              onPressed: _isWaiting
                  ? null
                  : () => unawaited(confirmSignOut(context)),
            ),
          ],
        ),
      ],
    );
  }
}
