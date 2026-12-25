import 'package:material_ui/material_ui.dart';

import '../../editing/resume_queue.dart';
import '../../l10n/generated/messages.dart';
import 'clamped_text.dart';
import 'colors.dart';
import 'logo.dart';

enum StateMarkKind { saved, unsaved, saving, retrying, failed, draft }

StateMarkKind markOf(SaveState state) => switch (state) {
  SaveState.saved => StateMarkKind.saved,
  SaveState.recording || SaveState.unsaved => StateMarkKind.unsaved,
  SaveState.saving => StateMarkKind.saving,
  SaveState.retrying => StateMarkKind.retrying,
  SaveState.error ||
  SaveState.conflict ||
  SaveState.storageFailed => StateMarkKind.failed,
  SaveState.sessionLost => StateMarkKind.unsaved,
};

String markLabel(Messages messages, StateMarkKind kind) => switch (kind) {
  StateMarkKind.saved => messages.stateSaved,
  StateMarkKind.unsaved => messages.stateUnsaved,
  StateMarkKind.saving => messages.stateSaving,
  StateMarkKind.retrying => messages.stateRetrying,
  StateMarkKind.failed => messages.stateFailed,
  StateMarkKind.draft => messages.stateDraft,
};

class StateMark extends StatelessWidget {
  const StateMark(this.kind, {this.onPaper = false, super.key});

  final StateMarkKind kind;
  final bool onPaper;

  @override
  Widget build(BuildContext context) {
    final messages = Messages.of(context);
    final label = markLabel(messages, kind);
    final isFailed = kind == StateMarkKind.failed;
    final color = onPaper
        ? (isFailed ? AboutmeStatusColors.paperError : context.brand.paperMuted)
        : (isFailed ? context.colors.error : context.colors.onSurfaceVariant);
    return Semantics(
      label: kind == StateMarkKind.draft
          ? label
          : messages.commonSaveState(label),
      excludeSemantics: true,
      child: Row(
        mainAxisSize: MainAxisSize.min,
        children: [
          Icon(
            switch (kind) {
              StateMarkKind.saved => Icons.edit_note,
              StateMarkKind.unsaved => Icons.more_horiz,
              StateMarkKind.saving => Icons.sync,
              StateMarkKind.retrying => Icons.sync_problem_outlined,
              StateMarkKind.failed => Icons.error_outline,
              StateMarkKind.draft => Icons.edit_outlined,
            },
            size: 16,
            color: color,
          ),
          const SizedBox(width: 4),
          Flexible(
            child: Text(
              label,
              style: context.text.labelMedium?.copyWith(color: color),
            ),
          ),
        ],
      ),
    );
  }
}

abstract final class AboutmeStatusColors {
  static const Color paperError = Color(0xFF914D00);
}

class PublicLink extends StatelessWidget {
  const PublicLink({
    required this.slug,
    this.onPaper = false,
    this.onPressed,
    super.key,
  });

  final String slug;
  final bool onPaper;
  final VoidCallback? onPressed;

  @override
  Widget build(BuildContext context) {
    final row = Row(
      mainAxisSize: MainAxisSize.min,
      children: [
        DecoratedBox(
          decoration: BoxDecoration(
            color: context.brand.seal,
            borderRadius: BorderRadius.circular(6),
          ),
          child: SizedBox(
            width: 20,
            height: 20,
            child: Icon(Icons.check, size: 14, color: context.brand.onSeal),
          ),
        ),
        const SizedBox(width: 8),
        Flexible(
          child: ClampedText(
            'aboutme.vn/$slug',
            style: context.text.labelMedium?.copyWith(
              color: onPaper
                  ? context.brand.paperSealInk
                  : context.brand.sealText,
            ),
          ),
        ),
      ],
    );
    return Semantics(
      label: Messages.of(context).statePublicAt('/$slug'),
      excludeSemantics: true,
      child: row,
    );
  }
}

class CoinBadge extends StatelessWidget {
  const CoinBadge(this.count, {super.key});

  final int count;

  @override
  Widget build(BuildContext context) => ExcludeSemantics(
    child: DecoratedBox(
      decoration: ShapeDecoration(
        color: context.brand.coin,
        shape: StadiumBorder(side: BorderSide(color: context.brand.coinEdge)),
      ),
      child: ConstrainedBox(
        constraints: const BoxConstraints(minWidth: 18, minHeight: 18),
        child: Padding(
          padding: const EdgeInsets.symmetric(horizontal: 5),
          child: Center(
            widthFactor: 1,
            heightFactor: 1,
            child: Text(
              count > 9 ? '9+' : '$count',
              style: context.text.labelSmall?.copyWith(
                color: context.brand.coinInk,
                fontWeight: FontWeight.w700,
                fontVariations: const [FontVariation('wght', 700)],
              ),
            ),
          ),
        ),
      ),
    ),
  );
}

class PaperCard extends StatelessWidget {
  const PaperCard({
    required this.child,
    this.onPressed,
    this.minHeight = 0,
    super.key,
  });

  final Widget child;
  final VoidCallback? onPressed;
  final double minHeight;

  @override
  Widget build(BuildContext context) => DecoratedBox(
    decoration: BoxDecoration(boxShadow: context.brand.shadowPaper),
    child: Material(
      color: context.brand.paper,
      borderRadius: BorderRadius.circular(2),
      clipBehavior: Clip.antiAlias,
      child: InkWell(
        onTap: onPressed,
        highlightColor: context.brand.paperPressed,
        child: ConstrainedBox(
          constraints: BoxConstraints(minHeight: minHeight),
          child: Padding(padding: const EdgeInsets.all(16), child: child),
        ),
      ),
    ),
  );
}

class SealTicket extends StatelessWidget {
  const SealTicket({required this.slug, super.key});

  final String slug;

  @override
  Widget build(BuildContext context) {
    final brand = context.brand;
    final word = Localizations.localeOf(context).languageCode == 'vi'
        ? 'CÔNG KHAI'
        : 'PUBLIC';
    TextStyle style(double size, int weight) => TextStyle(
      fontFamily: 'Be Vietnam Pro',
      fontSize: size,
      height: 1.4,
      fontVariations: [FontVariation('wght', weight.toDouble())],
      fontWeight: FontWeight(weight),
      color: brand.sealText,
    );
    return Semantics(
      label: Messages.of(context).statePublicAt('/$slug'),
      excludeSemantics: true,
      child: Transform.rotate(
        angle: -0.10472,
        child: DecoratedBox(
          decoration: BoxDecoration(
            color: brand.sealTint,
            borderRadius: BorderRadius.circular(6),
            border: Border.all(color: brand.sealText, width: 2.5),
          ),
          child: ConstrainedBox(
            constraints: const BoxConstraints(
              minWidth: 156,
              maxWidth: 260,
              minHeight: 72,
            ),
            child: Padding(
              padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 8),
              child: IntrinsicWidth(
                child: Column(
                  mainAxisAlignment: MainAxisAlignment.center,
                  children: [
                    Row(
                      mainAxisSize: MainAxisSize.min,
                      children: [
                        LogoMark(size: 22, color: brand.sealText),
                        const SizedBox(width: 8),
                        Flexible(child: Text(word, style: style(16, 800))),
                      ],
                    ),
                    Divider(color: brand.sealText, height: 8),
                    ClampedText('aboutme.vn/$slug', style: style(12, 600)),
                  ],
                ),
              ),
            ),
          ),
        ),
      ),
    );
  }
}
