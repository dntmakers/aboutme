import 'dart:async';

import 'package:material_ui/material_ui.dart';
import 'package:provider/provider.dart';

import '../../l10n/generated/messages.dart';
import '../../repositories/account_repository.dart';
import '../../repositories/outcome.dart';
import '../core/app_state.dart';
import '../core/buttons.dart';
import '../core/colors.dart';
import '../core/failure_text.dart';
import '../core/formats.dart';
import '../core/notices.dart';
import '../core/page.dart';
import '../core/sheets.dart';
import '../core/unsent_warnings.dart';
import '../core/view_model.dart';
import 'device_name.dart';

class DevicesViewModel extends ViewModel {
  DevicesViewModel(this._accounts, this._state) {
    unawaited(load());
  }

  final AccountRepository _accounts;
  final AppState _state;
  List<SignedInDevice>? _devices;
  Failure? _failure;
  String? _ending;

  List<SignedInDevice>? get devices => _devices;

  Failure? get failure => _failure;

  String? get ending => _ending;

  Future<void> load() async {
    final outcome = await _accounts.devices();
    if (isDisposed) return;
    switch (outcome) {
      case Done(:final value):
        _devices = value;
        _failure = null;
      case Failed(:final failure):
        _failure = failure;
    }
    changed();
  }

  Future<bool> end(SignedInDevice device) async {
    _ending = device.id;
    changed();
    final outcome = await _accounts.endDevice(device.id);
    _ending = null;
    if (outcome case Failed(:final failure)
        when failure.kind != FailureKind.notFound) {
      changed();
      return false;
    }
    _devices = [
      for (final item in _devices ?? const <SignedInDevice>[])
        if (item.id != device.id) item,
    ];
    changed();
    return true;
  }

  Future<ActionResult> endHere(
    Messages messages,
    Future<Outcome<void>> Function() send,
    String fallback,
  ) async {
    final outcome = await send();
    if (outcome case Failed(:final failure)
        when failure.kind != FailureKind.sessionLost) {
      return ActionFailed(failureText(messages, failure, fallback: fallback));
    }
    await _state.session.forgetAccount();
    return const ActionDone();
  }

  Future<Outcome<void>> endCurrent(SignedInDevice device) =>
      _accounts.endDevice(device.id);

  Future<Outcome<void>> endAll() => _accounts.endAllDevices();
}

Future<void> _confirmLeaving(
  BuildContext context, {
  required String title,
  required String body,
  required String action,
  required Future<ActionResult> Function() onConfirm,
}) async {
  final kept = await context.read<AppState>().keptWork();
  if (!context.mounted) return;
  await showConfirm(
    context,
    title: title,
    paragraphs: [body, ...unsentWarnings(Messages.of(context), kept)],
    action: action,
    kind: ButtonKind.destructive,
    onConfirm: onConfirm,
  );
}

class DevicesScreen extends StatelessWidget {
  const DevicesScreen({super.key});

  @override
  Widget build(BuildContext context) => ChangeNotifierProvider(
    create: (context) =>
        DevicesViewModel(context.read(), context.read<AppState>()),
    child: const _Devices(),
  );
}

class _Devices extends StatelessWidget {
  const _Devices();

  @override
  Widget build(BuildContext context) {
    final messages = Messages.of(context);
    final model = context.watch<DevicesViewModel>();
    final isOffline = context.watch<AppState>().isOffline;
    final devices = model.devices;
    final failure = model.failure;
    return AppPage(
      title: messages.devicesDevices,
      onRefresh: model.load,
      children: [
        if (devices == null)
          failure == null
              ? SkeletonList(
                  count: 2,
                  height: 72,
                  label: messages.commonLoading,
                )
              : ErrorState(
                  message: failureText(
                    messages,
                    failure,
                    fallback: messages.devicesLoadFailed,
                  ),
                  action: messages.commonTryAgain,
                  onAction: () => unawaited(model.load()),
                )
        else ...[
          for (final device in devices) ...[
            _DeviceRow(device: device),
            const Divider(height: 24),
          ],
          Align(
            alignment: AlignmentDirectional.centerStart,
            child: AppButton(
              label: messages.devicesLogOutEverywhere,
              kind: ButtonKind.outline,
              needsConnection: true,
              isOffline: isOffline,
              onPressed: () => unawaited(
                _confirmLeaving(
                  context,
                  title: messages.devicesEndAllTitle,
                  body: messages.devicesEndAllBody,
                  action: messages.devicesLogOutEverywhere,
                  onConfirm: () => model.endHere(
                    messages,
                    model.endAll,
                    messages.devicesLogOutEverywhereFailed,
                  ),
                ),
              ),
            ),
          ),
        ],
      ],
    );
  }
}

class _DeviceRow extends StatelessWidget {
  const _DeviceRow({required this.device});

  final SignedInDevice device;

  @override
  Widget build(BuildContext context) {
    final messages = Messages.of(context);
    final model = context.watch<DevicesViewModel>();
    final name = deviceName(messages, device);
    return Wrap(
      alignment: WrapAlignment.spaceBetween,
      crossAxisAlignment: WrapCrossAlignment.center,
      spacing: 12,
      runSpacing: 8,
      children: [
        MergeSemantics(
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Text(name, style: context.text.titleMedium),
              MutedText(
                messages.devicesLastSeen(
                  Formats.of(context).relative(device.lastSeenAt),
                ),
              ),
              if (device.isCurrent)
                Text(
                  messages.devicesCurrentDevice,
                  style: context.text.labelMedium,
                ),
            ],
          ),
        ),
        AppButton(
          label: messages.devicesLogOut,
          semanticLabel: '${messages.devicesLogOut}: $name',
          kind: ButtonKind.destructive,
          needsConnection: true,
          isOffline: context.watch<AppState>().isOffline,
          onPressed: model.ending != null
              ? null
              : () => unawaited(_end(context, model)),
        ),
      ],
    );
  }

  Future<void> _end(BuildContext context, DevicesViewModel model) async {
    final messages = Messages.of(context);
    if (device.isCurrent) {
      await _confirmLeaving(
        context,
        title: messages.devicesEndThisTitle,
        body: messages.signOutBody,
        action: messages.devicesLogOut,
        onConfirm: () => model.endHere(
          messages,
          () => model.endCurrent(device),
          messages.devicesRevokeFailed,
        ),
      );
      return;
    }
    final isEnded = await model.end(device);
    if (!context.mounted) return;
    showNotice(
      context,
      isEnded ? messages.devicesEnded : messages.devicesRevokeFailed,
    );
  }
}
