import 'dart:async';

import 'package:flutter/services.dart';
import 'package:material_ui/material_ui.dart';
import 'package:provider/provider.dart';

import '../../l10n/generated/messages.dart';
import '../../repositories/outcome.dart';
import '../../repositories/session_repository.dart';
import 'app_state.dart';
import 'buttons.dart';
import 'choices.dart';
import 'colors.dart';
import 'fields.dart';
import 'large_text.dart';
import 'notices.dart';
import 'pinned.dart';

Future<T?> showAppSheet<T>(
  BuildContext context, {
  required String title,
  required WidgetBuilder builder,
}) => showModalBottomSheet<T>(
  context: context,
  useRootNavigator: true,
  isScrollControlled: true,
  useSafeArea: true,
  constraints: const BoxConstraints(maxWidth: 640),
  sheetAnimationStyle: MediaQuery.disableAnimationsOf(context)
      ? AnimationStyle.noAnimation
      : null,
  builder: (context) => _Sheet(title: title, child: builder(context)),
);

class SheetGuard extends InheritedNotifier<ValueNotifier<bool>> {
  const SheetGuard({
    required ValueNotifier<bool> busy,
    required super.child,
    super.key,
  }) : super(notifier: busy);

  static Future<T> run<T>(
    BuildContext context,
    Future<T> Function() work,
  ) async {
    final busy = context.getInheritedWidgetOfExactType<SheetGuard>()?.notifier;
    busy?.value = true;
    try {
      return await work();
    } finally {
      if (context.mounted) busy?.value = false;
    }
  }
}

class _Sheet extends StatefulWidget {
  const _Sheet({required this.title, required this.child});

  final String title;
  final Widget child;

  @override
  State<_Sheet> createState() => _SheetState();
}

class _SheetState extends State<_Sheet> {
  final ValueNotifier<bool> _busy = ValueNotifier(false);

  @override
  void dispose() {
    _busy.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) => SheetGuard(
    busy: _busy,
    child: ValueListenableBuilder(
      valueListenable: _busy,
      builder: (context, isBusy, child) => PopScope(
        canPop: !isBusy,
        child: GestureDetector(
          onVerticalDragUpdate: isBusy ? (_) {} : null,
          child: child,
        ),
      ),
      child: _SheetFrame(title: widget.title, child: widget.child),
    ),
  );
}

class _SheetFrame extends StatelessWidget {
  const _SheetFrame({required this.title, required this.child});

  final String title;
  final Widget child;

  @override
  Widget build(BuildContext context) {
    final messages = Messages.of(context);
    final view = MediaQuery.of(context);
    final isScrolledWhole = isTyping(context) || hasLargeText(context);
    final header = Column(
      key: const ValueKey('header'),
      mainAxisSize: MainAxisSize.min,
      children: _header(context, messages),
    );
    return Padding(
      padding: EdgeInsets.only(bottom: view.viewInsets.bottom),
      child: ConstrainedBox(
        constraints: BoxConstraints(maxHeight: view.size.height * 0.9),
        child: SafeArea(
          top: false,
          child: Column(
            mainAxisSize: MainAxisSize.min,
            children: [
              if (!isScrolledWhole) header,
              Flexible(
                key: const ValueKey('content'),
                child: SingleChildScrollView(
                  child: Column(
                    mainAxisSize: MainAxisSize.min,
                    children: [
                      if (isScrolledWhole) header,
                      Padding(
                        key: const ValueKey('content'),
                        padding: const EdgeInsets.fromLTRB(16, 8, 16, 16),
                        child: child,
                      ),
                    ],
                  ),
                ),
              ),
            ],
          ),
        ),
      ),
    );
  }

  List<Widget> _header(BuildContext context, Messages messages) => [
    Semantics(
      label: messages.commonSheetHandle,
      button: true,
      onTap: () => Navigator.of(context).maybePop(),
      child: SizedBox(
        height: 48,
        width: double.infinity,
        child: Center(
          child: DecoratedBox(
            decoration: ShapeDecoration(
              color: context.colors.outline,
              shape: const StadiumBorder(),
            ),
            child: const SizedBox(width: 32, height: 4),
          ),
        ),
      ),
    ),
    Padding(
      padding: const EdgeInsetsDirectional.only(start: 16, end: 4),
      child: Row(
        children: [
          Expanded(
            child: Semantics(
              header: true,
              namesRoute: true,
              child: Text(title, style: context.text.titleLarge),
            ),
          ),
          NamedIconButton(
            icon: Icons.close,
            name: messages.commonClose,
            onPressed: () => Navigator.of(context).maybePop(),
          ),
        ],
      ),
    ),
  ];
}

class MenuItem {
  const MenuItem({
    required this.label,
    required this.icon,
    required this.onSelected,
    this.isDestructive = false,
    this.disabledReason,
    this.trailing,
    this.name,
  });

  final String label;
  final IconData icon;
  final VoidCallback onSelected;
  final bool isDestructive;
  final String? disabledReason;
  final Widget? trailing;
  final String? name;
}

Future<void> showRowMenu(
  BuildContext context, {
  required String title,
  required List<MenuItem> items,
}) async {
  final chosen = await showAppSheet<MenuItem>(
    context,
    title: title,
    builder: (context) => Column(
      children: [
        for (final item in items)
          Semantics(
            label: item.name,
            enabled: item.disabledReason == null,
            child: Opacity(
              opacity: item.disabledReason == null ? 1 : 0.6,
              child: AppRow(
                title: item.label,
                icon: item.icon,
                trailing: item.trailing,
                lines: [?item.disabledReason],
                isDestructive: item.isDestructive,
                onPressed: item.disabledReason == null
                    ? () => Navigator.of(context).pop(item)
                    : null,
              ),
            ),
          ),
      ],
    ),
  );
  chosen?.onSelected();
}

Future<T?> showChoices<T>(
  BuildContext context, {
  required String title,
  required List<Choice<T>> choices,
  required T? selected,
}) => showAppSheet<T>(
  context,
  title: title,
  builder: (context) => RadioRows<T?>(
    choices: [
      for (final choice in choices)
        Choice<T?>(choice.value, choice.label, name: choice.name),
    ],
    selected: selected,
    onSelected: (value) => Navigator.of(context).pop(value),
  ),
);

sealed class ActionResult {
  const ActionResult();
}

class ActionDone extends ActionResult {
  const ActionDone();
}

class ActionFailed extends ActionResult {
  const ActionFailed(this.message, {this.nextAction, this.isFinal = false});

  final String message;
  final String? nextAction;
  final bool isFinal;
}

class ActionNeedsReauth extends ActionResult {
  const ActionNeedsReauth(this.resend);

  final Future<ActionResult> Function() resend;
}

void leaveRoute(BuildContext context, [Object? result]) {
  if (!context.mounted) return;
  final route = ModalRoute.of(context);
  if (route == null || !route.isActive) return;
  final navigator = Navigator.of(context);
  if (route.isCurrent) {
    navigator.pop(result);
  } else {
    navigator.removeRoute(route, result);
  }
}

Future<bool> showConfirm(
  BuildContext context, {
  required String title,
  required List<String> paragraphs,
  required String action,
  required Future<ActionResult> Function() onConfirm,
  String? busyLabel,
  ButtonKind kind = ButtonKind.primary,
  String? cancel,
  String? typedWord,
  String? typedLabel,
  bool needsConnection = true,
}) async {
  final done = await showDialog<bool>(
    context: context,
    barrierColor: context.brand.overlay,
    builder: (context) => _ConfirmDialog(
      title: title,
      paragraphs: paragraphs,
      action: action,
      onConfirm: onConfirm,
      busyLabel: busyLabel,
      kind: kind,
      cancel: cancel,
      typedWord: typedWord,
      typedLabel: typedLabel,
      needsConnection: needsConnection,
    ),
  );
  return done ?? false;
}

class DialogFrame extends StatelessWidget {
  const DialogFrame({required this.title, required this.children, super.key});

  final String title;
  final List<Widget> children;

  @override
  Widget build(BuildContext context) => Dialog(
    backgroundColor: const Color(0x00000000),
    elevation: 0,
    insetPadding: const EdgeInsets.all(16),
    insetAnimationDuration: Duration.zero,
    child: ConstrainedBox(
      constraints: const BoxConstraints(maxWidth: 480),
      child: DecoratedBox(
        decoration: BoxDecoration(
          color: context.colors.surfaceContainerHigh,
          borderRadius: BorderRadius.circular(14),
          border: Border.all(color: context.brand.hairline),
          boxShadow: context.brand.shadowDialog,
        ),
        child: Material(
          type: MaterialType.transparency,
          child: SingleChildScrollView(
            padding: const EdgeInsets.all(24),
            child: Column(
              mainAxisSize: MainAxisSize.min,
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                Semantics(
                  header: true,
                  namesRoute: true,
                  child: Text(title, style: context.text.titleLarge),
                ),
                const SizedBox(height: 12),
                ...children,
              ],
            ),
          ),
        ),
      ),
    ),
  );
}

class _ConfirmDialog extends StatefulWidget {
  const _ConfirmDialog({
    required this.title,
    required this.paragraphs,
    required this.action,
    required this.onConfirm,
    required this.busyLabel,
    required this.kind,
    required this.cancel,
    required this.typedWord,
    required this.typedLabel,
    required this.needsConnection,
  });

  final String title;
  final List<String> paragraphs;
  final String action;
  final Future<ActionResult> Function() onConfirm;
  final String? busyLabel;
  final ButtonKind kind;
  final String? cancel;
  final String? typedWord;
  final String? typedLabel;
  final bool needsConnection;

  @override
  State<_ConfirmDialog> createState() => _ConfirmDialogState();
}

class _ConfirmDialogState extends State<_ConfirmDialog> {
  final FocusNode _cancel = FocusNode();
  bool _isBusy = false;
  ActionFailed? _failure;
  String _typed = '';

  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addPostFrameCallback((_) {
      if (mounted && widget.typedWord == null) _cancel.requestFocus();
    });
  }

  @override
  void dispose() {
    _cancel.dispose();
    super.dispose();
  }

  Future<void> _confirm() async {
    setState(() {
      _isBusy = true;
      _failure = null;
    });
    var result = await widget.onConfirm();
    if (!mounted) return;
    if (result case ActionNeedsReauth(:final resend)
        when ModalRoute.isCurrentOf(context) ?? false) {
      final isConfirmed = await showReauth(context);
      if (!mounted) return;
      if (!isConfirmed) return setState(() => _isBusy = false);
      result = await resend();
      if (!mounted) return;
    }
    setState(() => _isBusy = false);
    switch (result) {
      case ActionDone():
        leaveRoute(context, true);
      case final ActionFailed failed:
        setState(() => _failure = failed);
      case ActionNeedsReauth():
        setState(
          () => _failure = ActionFailed(Messages.of(context).reauthFailed),
        );
    }
  }

  @override
  Widget build(BuildContext context) {
    final messages = Messages.of(context);
    final word = widget.typedWord;
    final failure = _failure;
    final isFinal = failure?.isFinal ?? false;
    final isReady = !_isBusy && (word == null || isTyped(word, _typed));
    return PopScope(
      canPop: !_isBusy,
      child: DialogFrame(
        title: widget.title,
        children: [
          for (final paragraph in widget.paragraphs)
            Padding(
              padding: const EdgeInsets.only(bottom: 12),
              child: Text(paragraph, style: context.text.bodyMedium),
            ),
          if (word != null)
            FieldBlock(
              label: widget.typedLabel ?? word,
              child: Semantics(
                label: widget.typedLabel,
                child: TextField(
                  autocorrect: false,
                  enableSuggestions: false,
                  enabled: !_isBusy,
                  keyboardType: TextInputType.visiblePassword,
                  textCapitalization: TextCapitalization.characters,
                  style: context.text.bodyLarge,
                  onChanged: (value) => setState(() => _typed = value),
                ),
              ),
            ),
          if (failure != null)
            Padding(
              padding: const EdgeInsets.only(bottom: 12),
              child: StatusBanner(
                title: failure.message,
                kind: BannerKind.error,
              ),
            ),
          const SizedBox(height: 4),
          ButtonGroup(
            children: [
              if (!isFinal)
                AppButton(
                  label: _isBusy
                      ? widget.busyLabel ?? widget.action
                      : failure?.nextAction ?? widget.action,
                  kind: widget.kind,
                  onPressed: isReady ? _confirm : null,
                  needsConnection: widget.needsConnection,
                  isOffline: context.watch<AppState>().isOffline,
                ),
              AppButton(
                label: isFinal
                    ? messages.commonClose
                    : widget.cancel ?? messages.commonCancel,
                kind: ButtonKind.outline,
                focusNode: _cancel,
                onPressed: _isBusy
                    ? null
                    : () => Navigator.of(context).pop(false),
              ),
            ],
          ),
        ],
      ),
    );
  }
}

const String deleteWord = 'DELETE';

bool isTyped(String word, String typed) => typed.trim().toUpperCase() == word;

typedef Send<T> = Future<Outcome<T>> Function({bool isResend});

Future<Outcome<T>?> sendConfirmed<T>(BuildContext context, Send<T> send) async {
  final outcome = await send();
  if (outcome case Failed(failure: Failure(kind: FailureKind.reauthRequired))
      when context.mounted) {
    return await showReauth(context) ? send(isResend: true) : null;
  }
  return outcome;
}

Future<bool> showReauth(BuildContext context) async {
  final session = context.read<AppState>().session;
  final account = session.accountId;
  final done = await showAppSheet<bool>(
    context,
    title: Messages.of(context).reauthTitle,
    builder: (context) => const _Reauth(),
  );
  return (done ?? false) && account != null && session.accountId == account;
}

class _Reauth extends StatefulWidget {
  const _Reauth();

  @override
  State<_Reauth> createState() => _ReauthState();
}

class _ReauthState extends State<_Reauth> {
  bool _isWaiting = false;
  String? _error;

  Future<void> _open() async {
    final state = context.read<AppState>();
    final messages = Messages.of(context);
    setState(() {
      _isWaiting = true;
      _error = null;
    });
    final outcome = await SheetGuard.run(
      context,
      () => state.session.confirmIdentity(language: state.language.name),
    );
    if (!mounted) return;
    if (outcome == ReauthOutcome.done) return leaveRoute(context, true);
    setState(() {
      _isWaiting = false;
      _error = switch (outcome) {
        ReauthOutcome.cancelled => messages.startCancelled,
        ReauthOutcome.offline => messages.commonNeedsConnection,
        ReauthOutcome.refused => messages.reauthWrongAccount,
        _ => messages.reauthFailed,
      };
    });
  }

  @override
  Widget build(BuildContext context) {
    final messages = Messages.of(context);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Text(messages.reauthBody, style: context.text.bodyMedium),
        const SizedBox(height: 16),
        if (_error case final String error) ...[
          StatusBanner(title: error, kind: BannerKind.error),
          const SizedBox(height: 16),
        ],
        ButtonGroup(
          children: [
            AppButton(
              label: _isWaiting
                  ? messages.startWaiting
                  : messages.reauthContinue,
              onPressed: _isWaiting ? null : () => unawaited(_open()),
            ),
            AppButton(
              label: messages.commonCancel,
              kind: ButtonKind.outline,
              onPressed: _isWaiting
                  ? null
                  : () => Navigator.of(context).pop(false),
            ),
          ],
        ),
      ],
    );
  }
}

Future<void> copyText(
  BuildContext context,
  String text, {
  String? message,
}) async {
  await Clipboard.setData(ClipboardData(text: text));
  if (context.mounted) {
    showNotice(context, message ?? Messages.of(context).commonCopied);
  }
}
