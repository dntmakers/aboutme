import 'dart:async';

import 'package:material_ui/material_ui.dart';
import 'package:provider/provider.dart';

import '../../l10n/generated/messages.dart';
import '../core/app_state.dart';
import '../core/buttons.dart';
import '../core/colors.dart';
import '../core/device_services.dart';
import '../core/logo.dart';
import '../core/page.dart';

final Uri _source = Uri.parse('https://github.com/dntmakers/aboutme');

class AboutScreen extends StatelessWidget {
  const AboutScreen({super.key});

  @override
  Widget build(BuildContext context) {
    final messages = Messages.of(context);
    final info = context.read<AppState>().info;
    final device = context.read<DeviceServices>();
    final version = messages.aboutVersion(info.version, '${info.build}');
    return AppPage(
      title: messages.settingsAbout,
      children: [
        const Align(
          alignment: AlignmentDirectional.centerStart,
          child: AppLogo(height: 40),
        ),
        const SizedBox(height: 16),
        MutedText(version),
        const SizedBox(height: 12),
        Text(messages.aboutFree, style: context.text.bodyLarge),
        Text(messages.aboutNoTracking, style: context.text.bodyLarge),
        const SizedBox(height: 16),
        WebLinkRow(
          title: messages.aboutSource,
          onPressed: () => unawaited(device.openInBrowser(_source)),
        ),
        AppRow(
          title: messages.aboutLicences,
          trailing: const Icon(Icons.chevron_right),
          onPressed: () => showLicensePage(
            context: context,
            applicationVersion: version,
            useRootNavigator: true,
          ),
        ),
        WebLinkRow(
          title: messages.startTerms,
          onPressed: () => unawaited(device.openInBrowser(info.web('/terms'))),
        ),
        WebLinkRow(
          title: messages.startPrivacy,
          onPressed: () =>
              unawaited(device.openInBrowser(info.web('/privacy'))),
        ),
      ],
    );
  }
}
