import 'dart:async';

import 'package:go_router/go_router.dart';
import 'package:material_ui/material_ui.dart';
import 'package:provider/provider.dart';

import '../../l10n/generated/messages.dart';
import '../../repositories/account_repository.dart';
import '../../repositories/settings_repository.dart';
import '../core/app_state.dart';
import '../core/buttons.dart';
import '../core/choices.dart';
import '../core/device_services.dart';
import '../core/fields.dart';
import '../core/page.dart';
import '../core/view_model.dart';
import '../start/session_cover.dart';

class _ProfileViewModel extends ViewModel {
  _ProfileViewModel(this._accounts) {
    watch(_accounts);
    if (_accounts.profile == null) unawaited(_accounts.loadProfile());
  }

  final AccountRepository _accounts;

  AccountProfile? get profile => _accounts.profile;
}

class SettingsScreen extends StatelessWidget {
  const SettingsScreen({super.key});

  @override
  Widget build(BuildContext context) => ChangeNotifierProvider(
    create: (context) => _ProfileViewModel(context.read()),
    child: const _Settings(),
  );
}

class _Settings extends StatelessWidget {
  const _Settings();

  @override
  Widget build(BuildContext context) {
    final messages = Messages.of(context);
    final state = context.watch<AppState>();
    final profile = context.watch<_ProfileViewModel>().profile;
    void web(String path) => unawaited(
      context.read<DeviceServices>().openInBrowser(state.info.web(path)),
    );
    return AppPage(
      children: [
        RootHeader(title: messages.shellSettings),
        if (profile != null) ...[
          GroupTitle(messages.settingsAccount),
          AppRow(
            title: profile.name.isEmpty ? profile.email : profile.name,
            lines: [if (profile.name.isNotEmpty) profile.email],
          ),
        ],
        GroupTitle(messages.settingsDisplay),
        FieldBlock(
          label: messages.shellLocaleLabel,
          hint: messages.settingsLanguageNote,
          child: SegmentedPill(
            choices: const [
              Choice(AppLanguage.vi, 'Tiếng Việt'),
              Choice(AppLanguage.en, 'English'),
            ],
            selected: state.language,
            onSelected: (language) =>
                unawaited(state.settings.setLanguage(language)),
          ),
        ),
        FieldBlock(
          label: messages.settingsTheme,
          child: SegmentedPill(
            choices: [
              Choice(AppTheme.system, messages.settingsThemeSystem),
              Choice(AppTheme.light, messages.settingsThemeLight),
              Choice(AppTheme.dark, messages.settingsThemeDark),
            ],
            selected: state.settings.theme,
            onSelected: (theme) => unawaited(state.settings.setTheme(theme)),
          ),
        ),
        GroupTitle(messages.settingsSecurity),
        AppRow(
          title: messages.devicesDevices,
          trailing: const Icon(Icons.chevron_right),
          onPressed: () => context.go('/settings/devices'),
        ),
        WebLinkRow(
          title: messages.settingsSecurityOnWeb,
          note: messages.settingsSecurityOnWebNote,
          onPressed: () => web('/app/settings/sessions'),
        ),
        GroupTitle(messages.settingsAssistants),
        if (state.offers.agentAccess)
          AppRow(
            title: messages.agentsTitle,
            trailing: const Icon(Icons.chevron_right),
            onPressed: () => context.go('/settings/agents'),
          ),
        WebLinkRow(
          title: messages.agentsGuideLink,
          onPressed: () => web('/guide/mcp'),
        ),
        GroupTitle(messages.privacyTitle),
        WebLinkRow(
          title: messages.privacyExportTitle,
          note: messages.settingsExportNote,
          onPressed: () => web('/app/settings/sessions'),
        ),
        AppRow(
          title: messages.privacyDeleteTitle,
          trailing: const Icon(Icons.chevron_right),
          onPressed: () => context.go('/settings/delete-account'),
        ),
        const Divider(height: 32),
        AppRow(
          title: messages.settingsAbout,
          trailing: const Icon(Icons.chevron_right),
          onPressed: () => context.go('/settings/about'),
        ),
        const SizedBox(height: 24),
        AppButton(
          label: messages.shellLogout,
          kind: ButtonKind.outline,
          onPressed: () => unawaited(confirmSignOut(context)),
        ),
      ],
    );
  }
}
