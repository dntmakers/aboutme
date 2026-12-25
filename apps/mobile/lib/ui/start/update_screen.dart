import 'dart:async';

import 'package:material_ui/material_ui.dart';
import 'package:provider/provider.dart';

import '../../l10n/generated/messages.dart';
import '../core/app_state.dart';
import '../core/buttons.dart';
import '../core/colors.dart';
import '../core/device_services.dart';
import '../core/logo.dart';
import '../core/notices.dart';
import '../core/page.dart';
import '../core/sheets.dart';

const String storeListing = 'https://play.google.com/store/apps/details';
const String appleStoreId = String.fromEnvironment('ABOUTME_APP_STORE_ID');

class UpdateScreen extends StatelessWidget {
  const UpdateScreen({super.key});

  Uri _store(AppInfo info) => info.isApple
      ? appleStoreId.isEmpty
            ? Uri.https('apps.apple.com', '/vn/search', {'term': 'aboutme.vn'})
            : Uri.https('apps.apple.com', '/app/id$appleStoreId')
      : Uri.parse(storeListing)
            .replace(queryParameters: const {'id': 'vn.aboutme.app'});

  @override
  Widget build(BuildContext context) {
    final messages = Messages.of(context);
    final state = context.watch<AppState>();
    return PopScope(
      canPop: false,
      child: AppPage(
        children: [
          const SizedBox(height: 48),
          const Align(
            alignment: AlignmentDirectional.centerStart,
            child: LogoMark(size: 48),
          ),
          const SizedBox(height: 24),
          Semantics(
            header: true,
            child: Text(
              messages.updateTitle,
              style: context.text.headlineSmall,
            ),
          ),
          const SizedBox(height: 8),
          Text(messages.updateBody, style: context.text.bodyLarge),
          const SizedBox(height: 24),
          AppButton(
            label: state.info.isApple
                ? messages.updateOpenAppStore
                : messages.updateOpenPlay,
            onPressed: () => unawaited(
              context.read<DeviceServices>().openInBrowser(_store(state.info)),
            ),
          ),
          if (state.unsentCount > 0) ...[
            const SizedBox(height: 24),
            StatusBanner(
              title: messages.updateUnsentTitle,
              body: messages.updateUnsentBody,
            ),
            const SizedBox(height: 12),
            AppButton(
              label: messages.updateCopyUnsent,
              kind: ButtonKind.outline,
              onPressed: () =>
                  unawaited(copyText(context, state.resumes.allUnsentText)),
            ),
          ],
        ],
      ),
    );
  }
}
