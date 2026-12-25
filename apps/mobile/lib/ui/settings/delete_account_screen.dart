import 'dart:async';

import 'package:go_router/go_router.dart';
import 'package:material_ui/material_ui.dart';
import 'package:provider/provider.dart';

import '../../l10n/generated/messages.dart';
import '../../repositories/account_repository.dart';
import '../../repositories/outcome.dart';
import '../core/app_state.dart';
import '../core/buttons.dart';
import '../core/colors.dart';
import '../core/failure_text.dart';
import '../core/fields.dart';
import '../core/notices.dart';
import '../core/page.dart';
import '../core/sheets.dart';

const String _typedWord = 'DELETE';

class DeleteAccountScreen extends StatefulWidget {
  const DeleteAccountScreen({super.key});

  @override
  State<DeleteAccountScreen> createState() => _DeleteAccountScreenState();
}

class _DeleteAccountScreenState extends State<DeleteAccountScreen> {
  KeptWork _kept = const KeptWork();
  String _typed = '';
  bool _isBusy = false;
  bool _isConfirmed = false;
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

  Future<void> _delete() async {
    final messages = Messages.of(context);
    final state = context.read<AppState>();
    final accounts = context.read<AccountRepository>();
    final router = GoRouter.of(context);
    setState(() {
      _isBusy = true;
      _isConfirmed = false;
      _error = null;
    });
    final outcome = await accounts.deleteAccount();
    if (outcome case Failed(:final failure)) {
      if (!mounted) return;
      if (failure.kind == FailureKind.reauthRequired) {
        final isConfirmed = await showReauth(context);
        if (!mounted) return;
        setState(() {
          _isBusy = false;
          _isConfirmed = isConfirmed;
        });
        return;
      }
      setState(() {
        _isBusy = false;
        _error = switch (failure.kind) {
          FailureKind.sessionLost => messages.privacyDeleteErrorSessionRequired,
          FailureKind.changed => messages.privacyDeleteErrorAccountChanged,
          FailureKind.busy => messages.privacyDeleteErrorRateLimited,
          _ => failureText(
            messages,
            failure,
            fallback: messages.privacyDeleteErrorUnavailable,
          ),
        };
      });
      return;
    }
    await state.session.forgetAccount();
    router.go('/account-deleted');
  }

  @override
  Widget build(BuildContext context) {
    final messages = Messages.of(context);
    return AppPage(
      title: messages.privacyDeleteTitle,
      canPop: !_isBusy,
      children: [
        Text(messages.privacyDeleteDescription, style: context.text.bodyLarge),
        const SizedBox(height: 12),
        Text(messages.privacyDeletionDisclosure, style: context.text.bodyLarge),
        if (!_kept.isEmpty) ...[
          const SizedBox(height: 12),
          StatusBanner(title: messages.deleteAccountUnsent),
        ],
        const SizedBox(height: 24),
        CommitField(
          label: messages.privacyDeleteConfirmInput,
          value: _typed,
          isEnabled: !_isBusy,
          isLast: true,
          capitalization: TextCapitalization.characters,
          onChanged: (value) => setState(() => _typed = value),
          onCommit: (_) {},
        ),
        if (_isConfirmed) ...[
          StatusBanner(title: messages.reauthDone, kind: BannerKind.success),
          const SizedBox(height: 16),
        ],
        if (_error case final String error) ...[
          StatusBanner(title: error, kind: BannerKind.error, isAssertive: true),
          const SizedBox(height: 16),
        ],
        AppButton(
          label: messages.privacyDeleteAction,
          kind: ButtonKind.destructive,
          isBusy: _isBusy,
          needsConnection: true,
          isOffline: context.watch<AppState>().isOffline,
          onPressed: _isBusy || _typed.trim() != _typedWord
              ? null
              : () => unawaited(_delete()),
        ),
      ],
    );
  }
}

class AccountDeletedScreen extends StatelessWidget {
  const AccountDeletedScreen({super.key});

  @override
  Widget build(BuildContext context) {
    final messages = Messages.of(context);
    return AppPage(
      children: [
        const SizedBox(height: 48),
        Semantics(
          header: true,
          namesRoute: true,
          child: Text(
            messages.deleteAccountDoneTitle,
            style: context.text.headlineSmall,
          ),
        ),
        const SizedBox(height: 12),
        Text(messages.privacyDeletionDisclosure, style: context.text.bodyLarge),
        const SizedBox(height: 24),
        AppButton(
          label: messages.deleteAccountDoneAction,
          onPressed: () => context.go('/start'),
        ),
      ],
    );
  }
}
