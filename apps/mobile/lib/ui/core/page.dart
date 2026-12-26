import 'dart:async';
import 'dart:math' as math;

import 'package:go_router/go_router.dart';
import 'package:material_ui/material_ui.dart';
import 'package:provider/provider.dart';

import '../../l10n/generated/messages.dart';
import 'app_state.dart';
import 'buttons.dart';
import 'clamped_text.dart';
import 'colors.dart';
import 'notices.dart';
import 'pinned.dart';

const double wideLayout = 840;
const double _mediumLayout = 600;
const double _formExtent = 20000;

double contentWidth(double available) {
  if (available >= wideLayout - 80) return 640;
  return available >= _mediumLayout ? 560 : double.infinity;
}

double titleBarHeight(BuildContext context) => math.max(
  56,
  MediaQuery.textScalerOf(context).clamp(maxScaleFactor: 1.5).scale(46) + 8,
);

IconData shareIcon(BuildContext context) =>
    context.read<AppState>().info.isApple
    ? Icons.ios_share
    : Icons.share_outlined;

IconData moreIcon(BuildContext context) =>
    context.read<AppState>().info.isApple ? Icons.more_horiz : Icons.more_vert;

String withOrigin(BuildContext context, String path) => Uri(
  path: path,
  queryParameters: {'from': GoRouterState.of(context).uri.path},
).toString();

String? originOf(BuildContext context) {
  final from = GoRouterState.of(context).uri.queryParameters['from'];
  return from != null && from.startsWith('/') && !from.startsWith('//')
      ? from
      : null;
}

class AppPage extends StatefulWidget {
  const AppPage({
    this.children = const [],
    this.body,
    this.title,
    this.titleDetail,
    this.result,
    this.resultId,
    this.backTo,
    this.actions = const [],
    this.bottom,
    this.onRefresh,
    this.leading,
    this.canPop = true,
    this.isForm = false,
    this.onBlockedPop,
    super.key,
  });

  final String? title;
  final Widget? titleDetail;
  final List<Widget> actions;
  final List<Widget> children;
  final Widget? body;
  final Widget? result;
  final Object? resultId;
  final String? backTo;
  final Widget? bottom;
  final Future<void> Function()? onRefresh;
  final Widget? leading;
  final bool canPop;
  final bool isForm;
  final VoidCallback? onBlockedPop;

  @override
  State<AppPage> createState() => _AppPageState();
}

class _AppPageState extends State<AppPage> {
  final ScrollController _scroll = ScrollController();
  bool _isScrolled = false;

  @override
  void didUpdateWidget(AppPage old) {
    super.didUpdateWidget(old);
    if (old.result == null && widget.result != null) _closeKeyboard();
    final id = widget.resultId;
    if (id == null || id == old.resultId) return;
    WidgetsBinding.instance.addPostFrameCallback((_) => _showTop());
  }

  @override
  void dispose() {
    _scroll.dispose();
    super.dispose();
  }

  void _closeKeyboard() {
    final focus = FocusManager.instance.primaryFocus;
    if (focus?.context?.findAncestorStateOfType<_AppPageState>() == this) {
      focus?.unfocus();
    }
  }

  void _showTop() {
    if (!mounted || !_scroll.hasClients) return;
    if (MediaQuery.disableAnimationsOf(context)) return _scroll.jumpTo(0);
    unawaited(
      _scroll.animateTo(
        0,
        duration: const Duration(milliseconds: 250),
        curve: Curves.easeOut,
      ),
    );
  }

  void _onPop() {
    if (!widget.canPop) {
      widget.onBlockedPop?.call();
    } else if (widget.backTo case final String origin) {
      context.go(origin);
    }
  }

  bool _onScroll(ScrollNotification notification) {
    final isScrolled = notification.metrics.extentBefore > 0;
    if (notification.metrics.axis == Axis.vertical &&
        isScrolled != _isScrolled) {
      setState(() => _isScrolled = isScrolled);
    }
    return false;
  }

  @override
  Widget build(BuildContext context) {
    final title = widget.title;
    final isOffline = context.select<AppState, bool>(
      (state) => state.isOffline,
    );
    return PopScope(
      canPop: widget.canPop && widget.backTo == null,
      onPopInvokedWithResult: (didPop, _) {
        if (!didPop) _onPop();
      },
      child: LayoutBuilder(
        builder: (context, constraints) => _page(
          context,
          title,
          height: constraints.maxHeight,
          isOffline: isOffline,
        ),
      ),
    );
  }

  Widget _page(
    BuildContext context,
    String? title, {
    required double height,
    required bool isOffline,
  }) {
    final bottom = widget.bottom;
    final result = widget.result;
    final barHeight = widget.titleDetail == null
        ? 56.0
        : titleBarHeight(context);
    final top = MediaQuery.paddingOf(context).top;
    final hidesBar =
        title == null || isCramped(context, height - top - barHeight);
    return Scaffold(
      appBar: hidesBar
          ? null
          : AppBar(
              leading: widget.leading,
              toolbarHeight: barHeight,
              centerTitle: context.read<AppState>().info.isApple,
              title: MediaQuery.withClampedTextScaling(
                maxScaleFactor: 1.5,
                child: Column(
                  crossAxisAlignment: context.read<AppState>().info.isApple
                      ? CrossAxisAlignment.center
                      : CrossAxisAlignment.start,
                  children: [
                    Semantics(
                      header: true,
                      child: ClampedText(
                        title,
                        style: context.text.titleMedium,
                      ),
                    ),
                    ?widget.titleDetail,
                  ],
                ),
              ),
              actions: [
                for (final action in widget.actions) BarAction(child: action),
              ],
              shape: _isScrolled
                  ? Border(
                      bottom: BorderSide(color: context.colors.outlineVariant),
                    )
                  : null,
            ),
      bottomNavigationBar: bottom == null && result == null
          ? null
          : PinnedActions(
              taken:
                  top +
                  (hidesBar ? 0 : barHeight) +
                  (isOffline ? connectionLineHeight(context) : 0),
              result: result == null
                  ? null
                  : SafeArea(
                      top: false,
                      bottom: bottom == null,
                      child: _Result(result),
                    ),
              bottom: bottom == null ? null : BottomActions(child: bottom),
            ),
      body: SafeArea(
        top: hidesBar,
        child: Column(
          children: [
            if (title == null || !hidesBar)
              ConnectionLine(isOffline: isOffline),
            Expanded(
              child: NotificationListener<ScrollNotification>(
                onNotification: _onScroll,
                child: widget.body ?? _body(),
              ),
            ),
          ],
        ),
      ),
    );
  }

  Widget _body() {
    final list = LayoutBuilder(
      builder: (context, constraints) {
        final width = contentWidth(constraints.maxWidth);
        final margin = constraints.maxWidth >= _mediumLayout ? 24.0 : 16.0;
        return ListView(
          controller: _scroll,
          scrollCacheExtent: widget.isForm
              ? const ScrollCacheExtent.pixels(_formExtent)
              : null,
          keyboardDismissBehavior: ScrollViewKeyboardDismissBehavior.onDrag,
          padding: EdgeInsets.symmetric(vertical: 16, horizontal: margin),
          children: [
            for (final child in widget.children)
              Center(
                child: ConstrainedBox(
                  constraints: BoxConstraints(
                    maxWidth: width,
                    minWidth: width.isFinite ? width : double.infinity,
                  ),
                  child: child,
                ),
              ),
          ],
        );
      },
    );
    final refresh = widget.onRefresh;
    return refresh == null
        ? list
        : RefreshIndicator(onRefresh: refresh, child: list);
  }
}

class BarAction extends StatelessWidget {
  const BarAction({required this.child, super.key});

  final Widget child;

  @override
  Widget build(BuildContext context) =>
      MediaQuery.withClampedTextScaling(maxScaleFactor: 1.5, child: child);
}

class _Result extends StatelessWidget {
  const _Result(this.child);

  final Widget child;

  @override
  Widget build(BuildContext context) => ConstrainedBox(
    constraints: BoxConstraints(
      maxHeight: MediaQuery.sizeOf(context).height * 0.4,
    ),
    child: SingleChildScrollView(
      padding: const EdgeInsets.fromLTRB(16, 8, 16, 8),
      child: Center(
        heightFactor: 1,
        child: ConstrainedBox(
          constraints: const BoxConstraints(maxWidth: 640),
          child: SizedBox(width: double.infinity, child: child),
        ),
      ),
    ),
  );
}

class BottomActions extends StatelessWidget {
  const BottomActions({required this.child, super.key});

  final Widget child;

  @override
  Widget build(BuildContext context) => DecoratedBox(
    decoration: BoxDecoration(
      color: context.colors.surface,
      border: Border(top: BorderSide(color: context.colors.outlineVariant)),
    ),
    child: SafeArea(
      top: false,
      child: Padding(
        padding: const EdgeInsets.all(16),
        child: Center(
          heightFactor: 1,
          child: ConstrainedBox(
            constraints: const BoxConstraints(maxWidth: 640),
            child: SizedBox(width: double.infinity, child: child),
          ),
        ),
      ),
    ),
  );
}

class RootHeader extends StatelessWidget {
  const RootHeader({required this.title, this.detail, this.action, super.key});

  final String title;
  final String? detail;
  final Widget? action;

  @override
  Widget build(BuildContext context) => Padding(
    padding: const EdgeInsets.only(bottom: 16),
    child: Wrap(
      alignment: WrapAlignment.spaceBetween,
      crossAxisAlignment: WrapCrossAlignment.center,
      spacing: 12,
      runSpacing: 8,
      children: [
        Wrap(
          crossAxisAlignment: WrapCrossAlignment.end,
          spacing: 8,
          children: [
            Semantics(
              header: true,
              namesRoute: true,
              child: Text(title, style: context.text.headlineSmall),
            ),
            if (detail case final String detail)
              Text(
                detail,
                style: context.text.bodyMedium?.copyWith(
                  color: context.colors.onSurfaceVariant,
                ),
              ),
          ],
        ),
        ?action,
      ],
    ),
  );
}

class GroupTitle extends StatelessWidget {
  const GroupTitle(this.title, {this.detail, super.key});

  final String title;
  final String? detail;

  @override
  Widget build(BuildContext context) => Padding(
    padding: const EdgeInsets.only(top: 24, bottom: 8),
    child: Row(
      children: [
        Expanded(
          child: Semantics(
            header: true,
            child: Text(title, style: context.text.titleLarge),
          ),
        ),
        if (detail case final String detail)
          Text(
            detail,
            style: context.text.bodyMedium?.copyWith(
              color: context.colors.onSurfaceVariant,
            ),
          ),
      ],
    ),
  );
}

class MutedText extends StatelessWidget {
  const MutedText(this.text, {this.style, this.name, this.maxLines, super.key});

  final String text;
  final TextStyle? style;
  final String? name;
  final int? maxLines;

  @override
  Widget build(BuildContext context) => Text(
    text,
    semanticsLabel: name,
    maxLines: maxLines,
    overflow: maxLines == null ? null : TextOverflow.ellipsis,
    style: (style ?? context.text.bodyMedium)?.copyWith(
      color: context.colors.onSurfaceVariant,
    ),
  );
}

class NotFoundPanel extends StatelessWidget {
  const NotFoundPanel({
    required this.title,
    this.body,
    required this.action,
    required this.onAction,
    super.key,
  });

  final String title;
  final String? body;
  final String action;
  final VoidCallback onAction;

  @override
  Widget build(BuildContext context) =>
      EmptyState(title: title, body: body, action: action, onAction: onAction);
}

class Disclosure extends StatefulWidget {
  const Disclosure({
    required this.label,
    required this.child,
    this.isOpen = false,
    super.key,
  });

  final String label;
  final Widget child;
  final bool isOpen;

  @override
  State<Disclosure> createState() => _DisclosureState();
}

class _DisclosureState extends State<Disclosure> {
  late bool _isOpen = widget.isOpen;

  @override
  Widget build(BuildContext context) => Column(
    crossAxisAlignment: CrossAxisAlignment.start,
    children: [
      Semantics(
        expanded: _isOpen,
        child: AppButton(
          label: widget.label,
          kind: ButtonKind.text,
          icon: _isOpen ? Icons.expand_less : Icons.expand_more,
          onPressed: () => setState(() => _isOpen = !_isOpen),
        ),
      ),
      if (_isOpen) widget.child,
    ],
  );
}

class CloseLeading extends StatelessWidget {
  const CloseLeading({this.name, super.key});

  final String? name;

  @override
  Widget build(BuildContext context) => NamedIconButton(
    icon: Icons.close,
    name: name ?? Messages.of(context).commonClose,
    onPressed: () => Navigator.of(context).maybePop(),
  );
}
