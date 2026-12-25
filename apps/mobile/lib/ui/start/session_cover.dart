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

Future<bool> confirmSignOut(BuildContext context) async {
  final messages = Messages.of(context);
  final state = context.read<AppState>();
  final kept = await state.keptCount();
  if (!context.mounted) return false;
  return showConfirm(
    context,
    title: messages.signOutTitle,
    paragraphs: [
      messages.signOutBody,
      if (kept > 0) messages.signOutUnsent(kept),
    ],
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
  int _kept = 0;
  bool _isWaiting = false;
  String? _error;

  @override
  void initState() {
    super.initState();
    unawaited(_count());
  }

  Future<void> _count() async {
    final kept = await context.read<AppState>().keptCount();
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
    if (_kept == 0) return state.session.acceptOtherAccount();
    final messages = Messages.of(context);
    final goBack = await showDialog<bool>(
      context: context,
      barrierDismissible: false,
      barrierColor: context.brand.overlay,
      builder: (context) => PopScope(
        canPop: false,
        child: DialogFrame(
          title: messages.sessionOtherTitle,
          children: [
            Text(messages.sessionOtherBody(_kept)),
            const SizedBox(height: 16),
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
        if (_kept > 0) ...[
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
