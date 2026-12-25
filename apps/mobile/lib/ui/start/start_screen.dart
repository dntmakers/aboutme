import 'dart:async';

import 'package:material_ui/material_ui.dart';
import 'package:provider/provider.dart';

import '../../l10n/generated/messages.dart';
import '../../repositories/session_repository.dart';
import '../../repositories/settings_repository.dart';
import '../core/app_state.dart';
import '../core/buttons.dart';
import '../core/choices.dart';
import '../core/colors.dart';
import '../core/device_services.dart';
import '../core/logo.dart';
import '../core/notices.dart';
import '../core/page.dart';
import '../core/view_model.dart';

enum StartMessage { none, cancelled, failed, offline, unavailable, busy }

class StartViewModel extends ViewModel {
  StartViewModel(this._state, this._device) {
    watch(_state.capabilities);
  }

  final AppState _state;
  final DeviceServices _device;

  bool _isWaiting = false;
  bool _didOpenRegistration = false;
  StartMessage _message = StartMessage.none;

  bool get isWaiting => _isWaiting;

  bool get didOpenRegistration => _didOpenRegistration;

  bool get isUnavailable =>
      _message == StartMessage.unavailable ||
      (_state.capabilities.isKnown && !_state.offers.offersApp);

  StartMessage get message => _message;

  Future<void> signIn() async {
    _isWaiting = true;
    _message = StartMessage.none;
    _state.clearSignedOut();
    changed();
    final outcome = await _state.session.signIn(language: _state.language.name);
    if (outcome == SignInOutcome.otherAccount) {
      await _state.session.acceptOtherAccount();
    }
    _isWaiting = false;
    _message = switch (outcome) {
      SignInOutcome.done || SignInOutcome.otherAccount => StartMessage.none,
      SignInOutcome.cancelled => StartMessage.cancelled,
      SignInOutcome.offline => StartMessage.offline,
      SignInOutcome.unavailable => StartMessage.unavailable,
      SignInOutcome.busy => StartMessage.busy,
      SignInOutcome.failed => StartMessage.failed,
    };
    changed();
  }

  Future<void> createAccount() async {
    if (_state.isOffline) {
      _message = StartMessage.offline;
      changed();
      return;
    }
    _didOpenRegistration = await _device.openInBrowser(
      _state.info
          .web('/register')
          .replace(queryParameters: {'lang': _state.language.name}),
    );
    if (!_didOpenRegistration) _message = StartMessage.failed;
    changed();
  }
}

class StartScreen extends StatelessWidget {
  const StartScreen({super.key});

  @override
  Widget build(BuildContext context) => ChangeNotifierProvider(
    create: (context) => StartViewModel(context.read(), context.read()),
    child: const _StartBody(),
  );
}

class _StartBody extends StatelessWidget {
  const _StartBody();

  @override
  Widget build(BuildContext context) {
    final messages = Messages.of(context);
    final model = context.watch<StartViewModel>();
    final state = context.watch<AppState>();
    final device = context.read<DeviceServices>();
    final isBlocked = model.isWaiting || model.isUnavailable;
    return AppPage(
      children: [
        Align(
          alignment: AlignmentDirectional.centerEnd,
          child: SegmentedPill(
            isExpanded: false,
            choices: const [
              Choice(AppLanguage.vi, 'VI', name: 'Tiếng Việt'),
              Choice(AppLanguage.en, 'EN', name: 'English'),
            ],
            selected: state.language,
            onSelected: (language) =>
                unawaited(state.settings.setLanguage(language)),
          ),
        ),
        const SizedBox(height: 48),
        Center(
          child: ConstrainedBox(
            constraints: const BoxConstraints(maxWidth: 360),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                const Align(
                  alignment: AlignmentDirectional.centerStart,
                  child: AppLogo(height: 48),
                ),
                const SizedBox(height: 24),
                Semantics(
                  header: true,
                  child: Text(
                    messages.startStatement,
                    style: context.text.displaySmall,
                  ),
                ),
                const SizedBox(height: 12),
                MutedText(messages.startLead, style: context.text.bodyLarge),
                const SizedBox(height: 24),
                if (state.session.keepsTokens) ...[
                  StatusBanner(
                    title: messages.signOutKeptOnDevice,
                    kind: BannerKind.error,
                  ),
                  const SizedBox(height: 16),
                ],
                if (state.signedOutOffline case final bool wasOffline) ...[
                  StatusBanner(
                    title: messages.signOutBrowserNote,
                    body: wasOffline ? messages.signOutOfflineNote : null,
                    action: messages.signOutManageOnWeb,
                    onAction: () => unawaited(
                      device.openInBrowser(
                        state.info.web('/app/settings/sessions'),
                      ),
                    ),
                  ),
                  const SizedBox(height: 16),
                ],
                if (model.message == StartMessage.failed ||
                    model.message == StartMessage.busy) ...[
                  StatusBanner(
                    title: model.message == StartMessage.busy
                        ? messages.commonBusySoon
                        : messages.startFailed,
                    kind: BannerKind.error,
                  ),
                  const SizedBox(height: 16),
                ],
                ButtonGroup(
                  children: [
                    AppButton(
                      label: messages.startSignIn,
                      onPressed: isBlocked
                          ? null
                          : () => unawaited(model.signIn()),
                    ),
                    AppButton(
                      label: messages.startCreateAccount,
                      kind: ButtonKind.outline,
                      onPressed: isBlocked
                          ? null
                          : () => unawaited(model.createAccount()),
                    ),
                  ],
                ),
                if (model.isWaiting) const _Waiting(),
                if (_line(messages, model) case final String line)
                  Semantics(
                    liveRegion: true,
                    child: Padding(
                      padding: const EdgeInsets.only(top: 12),
                      child: Text(line, style: context.text.bodyMedium),
                    ),
                  ),
                const SizedBox(height: 12),
                MutedText(messages.startBrowserNote),
                const SizedBox(height: 32),
                Wrap(
                  spacing: 8,
                  children: [
                    _WebLink(messages.startTerms, '/terms'),
                    _WebLink(messages.startPrivacy, '/privacy'),
                  ],
                ),
              ],
            ),
          ),
        ),
      ],
    );
  }

  static String? _line(Messages messages, StartViewModel model) {
    if (model.isUnavailable) return messages.startUnavailable;
    return switch (model.message) {
      StartMessage.cancelled => messages.startCancelled,
      StartMessage.offline => messages.startOffline,
      _ => model.didOpenRegistration ? messages.startCreateNote : null,
    };
  }
}

class _Waiting extends StatelessWidget {
  const _Waiting();

  @override
  Widget build(BuildContext context) => Semantics(
    liveRegion: true,
    child: Padding(
      padding: const EdgeInsets.only(top: 12),
      child: Row(
        children: [
          const SizedBox.square(
            dimension: 20,
            child: CircularProgressIndicator(strokeWidth: 2),
          ),
          const SizedBox(width: 12),
          Expanded(
            child: Text(
              Messages.of(context).startWaiting,
              style: context.text.bodyMedium,
            ),
          ),
        ],
      ),
    ),
  );
}

class _WebLink extends StatelessWidget {
  const _WebLink(this.label, this.path);

  final String label;
  final String path;

  @override
  Widget build(BuildContext context) => AppButton(
    label: label,
    kind: ButtonKind.text,
    onPressed: () => unawaited(
      context.read<DeviceServices>().openInBrowser(
        context.read<AppState>().info.web(path),
      ),
    ),
  );
}
