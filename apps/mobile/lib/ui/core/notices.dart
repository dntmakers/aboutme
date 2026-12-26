import 'dart:async';

import 'package:flutter/semantics.dart';
import 'package:material_ui/material_ui.dart';

import '../../l10n/generated/messages.dart';
import 'buttons.dart';
import 'colors.dart';

void showNotice(
  BuildContext context,
  String message, {
  String? action,
  VoidCallback? onAction,
}) => tellWith(
  ScaffoldMessenger.of(context),
  message,
  action: action,
  onAction: onAction,
);

void tellWith(
  ScaffoldMessengerState messenger,
  String message, {
  String? action,
  VoidCallback? onAction,
}) {
  messenger
    ..hideCurrentSnackBar()
    ..showSnackBar(
      SnackBar(
        content: Text(message),
        duration: const Duration(seconds: 4),
        action: action == null
            ? null
            : SnackBarAction(label: action, onPressed: onAction ?? () {}),
      ),
    );
}

void announce(BuildContext context, String message) {
  unawaited(
    SemanticsService.sendAnnouncement(
      View.of(context),
      message,
      Directionality.of(context),
    ),
  );
}

enum BannerKind { info, success, error }

class StatusBanner extends StatelessWidget {
  const StatusBanner({
    required this.title,
    this.body,
    this.kind = BannerKind.info,
    this.action,
    this.onAction,
    this.otherAction,
    this.onOtherAction,
    this.onClose,
    super.key,
  });

  final String title;
  final String? body;
  final BannerKind kind;
  final String? action;
  final VoidCallback? onAction;
  final String? otherAction;
  final VoidCallback? onOtherAction;
  final VoidCallback? onClose;

  @override
  Widget build(BuildContext context) {
    final colors = context.colors;
    final isError = kind == BannerKind.error;
    return Semantics(
      liveRegion: true,
      container: true,
      child: DecoratedBox(
        decoration: BoxDecoration(
          color: isError ? colors.errorContainer : colors.surfaceDim,
          borderRadius: BorderRadius.circular(10),
        ),
        child: Padding(
          padding: const EdgeInsets.all(12),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Row(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Icon(
                    switch (kind) {
                      BannerKind.info => Icons.info_outline,
                      BannerKind.success => Icons.check_circle_outline,
                      BannerKind.error => Icons.error_outline,
                    },
                    size: 20,
                    color: isError ? colors.error : null,
                  ),
                  const SizedBox(width: 8),
                  Expanded(
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        Text(title, style: context.text.labelMedium),
                        if (body case final String body)
                          Text(body, style: context.text.bodyMedium),
                      ],
                    ),
                  ),
                  if (onClose case final VoidCallback onClose)
                    NamedIconButton(
                      icon: Icons.close,
                      name: Messages.of(context).commonClose,
                      onPressed: onClose,
                    ),
                ],
              ),
              if (action case final String action)
                Align(
                  alignment: AlignmentDirectional.centerEnd,
                  child: Wrap(
                    alignment: WrapAlignment.end,
                    spacing: 8,
                    children: [
                      if (otherAction case final String otherAction)
                        AppButton(
                          label: otherAction,
                          kind: ButtonKind.text,
                          onPressed: onOtherAction,
                        ),
                      AppButton(
                        label: action,
                        kind: ButtonKind.text,
                        onPressed: onAction,
                      ),
                    ],
                  ),
                ),
            ],
          ),
        ),
      ),
    );
  }
}

const Duration _backShown = Duration(seconds: 4);

double connectionLineHeight(BuildContext context) =>
    MediaQuery.textScalerOf(context).scale(18) + 14;

class ConnectionLine extends StatefulWidget {
  const ConnectionLine({required this.isOffline, super.key});

  final bool isOffline;

  @override
  State<ConnectionLine> createState() => _ConnectionLineState();
}

class _ConnectionLineState extends State<ConnectionLine> {
  Timer? _back;

  @override
  void didUpdateWidget(ConnectionLine old) {
    super.didUpdateWidget(old);
    if (widget.isOffline == old.isOffline) return;
    _back?.cancel();
    _back = widget.isOffline
        ? null
        : Timer(_backShown, () => setState(() => _back = null));
  }

  @override
  void dispose() {
    _back?.cancel();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final isOffline = widget.isOffline;
    if (!isOffline && _back == null) return const SizedBox.shrink();
    final messages = Messages.of(context);
    return Semantics(
      liveRegion: true,
      container: true,
      child: ColoredBox(
        color: context.colors.surfaceDim,
        child: ConstrainedBox(
          constraints: const BoxConstraints(minHeight: 32),
          child: Padding(
            padding: const EdgeInsets.symmetric(horizontal: 16, vertical: 6),
            child: Row(
              children: [
                Icon(
                  isOffline
                      ? Icons.cloud_off_outlined
                      : Icons.cloud_done_outlined,
                  size: 18,
                ),
                const SizedBox(width: 8),
                Expanded(
                  child: Text(
                    isOffline
                        ? messages.commonOffline
                        : messages.commonBackOnline,
                    style: context.text.bodySmall,
                  ),
                ),
              ],
            ),
          ),
        ),
      ),
    );
  }
}

class EmptyState extends StatelessWidget {
  const EmptyState({
    required this.title,
    this.body,
    this.action,
    this.onAction,
    super.key,
  });

  final String title;
  final String? body;
  final String? action;
  final VoidCallback? onAction;

  @override
  Widget build(BuildContext context) => DecoratedBox(
    decoration: BoxDecoration(
      border: Border.all(color: context.colors.outlineVariant),
      borderRadius: BorderRadius.circular(10),
    ),
    child: Padding(
      padding: const EdgeInsets.all(24),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Text(title, style: context.text.titleMedium),
          if (body case final String body) ...[
            const SizedBox(height: 6),
            Text(
              body,
              style: context.text.bodyMedium?.copyWith(
                color: context.colors.onSurfaceVariant,
              ),
            ),
          ],
          if (action case final String action) ...[
            const SizedBox(height: 16),
            AppButton(label: action, onPressed: onAction),
          ],
        ],
      ),
    ),
  );
}

class ErrorState extends StatelessWidget {
  const ErrorState({
    required this.message,
    this.title,
    this.action,
    this.onAction,
    super.key,
  });

  final String message;
  final String? title;
  final String? action;
  final VoidCallback? onAction;

  @override
  Widget build(BuildContext context) => Semantics(
    liveRegion: true,
    container: true,
    child: Padding(
      padding: const EdgeInsets.symmetric(vertical: 24),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Icon(Icons.error_outline, color: context.colors.error),
          const SizedBox(height: 8),
          if (title case final String title)
            Text(title, style: context.text.titleMedium),
          Text(message, style: context.text.bodyLarge),
          if (onAction != null) ...[
            const SizedBox(height: 16),
            AppButton(
              label: action ?? Messages.of(context).commonTryAgain,
              kind: ButtonKind.outline,
              onPressed: onAction,
            ),
          ],
        ],
      ),
    ),
  );
}

class SkeletonList extends StatefulWidget {
  const SkeletonList({
    required this.count,
    required this.height,
    this.label,
    super.key,
  });

  final int count;
  final double height;
  final String? label;

  @override
  State<SkeletonList> createState() => _SkeletonListState();
}

class _SkeletonListState extends State<SkeletonList>
    with SingleTickerProviderStateMixin {
  late final AnimationController _pulse = AnimationController(
    vsync: this,
    duration: const Duration(milliseconds: 600),
    lowerBound: 0.6,
    value: 1,
  );
  bool _isVisible = false;

  @override
  void initState() {
    super.initState();
    unawaited(
      Future<void>.delayed(const Duration(milliseconds: 200), () {
        if (mounted) setState(() => _isVisible = true);
      }),
    );
  }

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    if (MediaQuery.disableAnimationsOf(context)) {
      _pulse
        ..stop()
        ..value = 1;
    } else if (!_pulse.isAnimating) {
      unawaited(_pulse.repeat(reverse: true));
    }
  }

  @override
  void dispose() {
    _pulse.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) => Semantics(
    label: widget.label ?? Messages.of(context).commonLoading,
    child: Visibility(
      visible: _isVisible,
      maintainSize: true,
      maintainAnimation: true,
      maintainState: true,
      child: FadeTransition(
        opacity: _pulse,
        child: Column(
          children: [
            for (var index = 0; index < widget.count; index += 1)
              Padding(
                padding: const EdgeInsets.only(bottom: 12),
                child: DecoratedBox(
                  decoration: BoxDecoration(
                    color: context.colors.secondaryContainer,
                    borderRadius: BorderRadius.circular(10),
                  ),
                  child: SizedBox(
                    height: widget.height,
                    width: double.infinity,
                  ),
                ),
              ),
          ],
        ),
      ),
    ),
  );
}
