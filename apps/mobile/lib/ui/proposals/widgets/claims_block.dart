import 'package:material_ui/material_ui.dart';

import '../../../l10n/generated/messages.dart';
import '../../../repositories/proposals.dart';
import '../../core/buttons.dart';
import '../../core/colors.dart';
import '../../core/dashed_box.dart';
import '../../core/page.dart';

const int _claimsShown = 5;

const String _firstStrongIsolate = '\u2068';
const String _popIsolate = '\u2069';

String? _sourceText(Messages messages, ClaimSource source) {
  final note = '$_firstStrongIsolate${source.note}$_popIsolate';
  return switch (source.kind) {
    ClaimSourceKind.owner => messages.proposalsSourceOwner,
    ClaimSourceKind.document => messages.proposalsSourceDocument(note),
    ClaimSourceKind.resume => messages.proposalsSourceResume(note),
    ClaimSourceKind.project => messages.proposalsSourceProject(note),
    ClaimSourceKind.unknown => source.note.isEmpty ? null : note,
  };
}

class ClaimsBlock extends StatefulWidget {
  const ClaimsBlock(this.claims, {super.key});

  final List<ProposalClaim> claims;

  @override
  State<ClaimsBlock> createState() => _ClaimsBlockState();
}

class _ClaimsBlockState extends State<ClaimsBlock> {
  final FocusNode _firstAdded = FocusNode();
  bool _showsAll = false;

  @override
  void dispose() {
    _firstAdded.dispose();
    super.dispose();
  }

  void _showAll() {
    setState(() => _showsAll = true);
    WidgetsBinding.instance.addPostFrameCallback((_) {
      if (mounted) _firstAdded.requestFocus();
    });
  }

  @override
  Widget build(BuildContext context) {
    final messages = Messages.of(context);
    final unsourced = [
      for (final claim in widget.claims)
        if (claim.source == null) claim,
    ];
    final ordered = [
      ...unsourced,
      for (final claim in widget.claims)
        if (claim.source != null) claim,
    ];
    final shown = _showsAll ? ordered : ordered.take(_claimsShown).toList();
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        const Divider(height: 24),
        Semantics(
          header: true,
          child: Text(
            messages.proposalsNewContent,
            style: context.text.labelMedium,
          ),
        ),
        if (unsourced.isNotEmpty) MutedText(messages.proposalsNoSourceHelp),
        for (final (index, claim) in shown.indexed)
          Padding(
            padding: const EdgeInsets.only(top: 12),
            child: index == _claimsShown
                ? Focus(focusNode: _firstAdded, child: _Claim(claim))
                : _Claim(claim),
          ),
        if (shown.length < ordered.length)
          AppButton(
            label: messages.proposalsMoreClaims(ordered.length - shown.length),
            kind: ButtonKind.text,
            onPressed: _showAll,
          ),
      ],
    );
  }
}

class _Claim extends StatelessWidget {
  const _Claim(this.claim);

  final ProposalClaim claim;

  @override
  Widget build(BuildContext context) {
    final messages = Messages.of(context);
    final source = claim.source;
    final text = source == null ? null : _sourceText(messages, source);
    return MergeSemantics(
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          if (source == null)
            Wrap(
              spacing: 8,
              runSpacing: 4,
              crossAxisAlignment: WrapCrossAlignment.center,
              children: [
                const _NoSourceTag(),
                if (claim.numbers.isNotEmpty)
                  Text(
                    claim.numbers.join(', '),
                    style: context.text.labelSmall,
                  ),
              ],
            ),
          Text(claim.line, style: context.text.bodyMedium),
          if (source != null)
            MutedText(
              text == null
                  ? messages.proposalsSourceLabel
                  : '${messages.proposalsSourceLabel}: $text',
              maxLines: 3,
            ),
        ],
      ),
    );
  }
}

class _NoSourceTag extends StatelessWidget {
  const _NoSourceTag();

  @override
  Widget build(BuildContext context) => DashedBox(
    radius: 100,
    strokeWidth: 1,
    padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 3),
    child: Row(
      mainAxisSize: MainAxisSize.min,
      children: [
        const Icon(Icons.help_outline, size: 14),
        const SizedBox(width: 4),
        Flexible(
          child: Text(
            Messages.of(context).proposalsNoSource,
            style: context.text.labelSmall,
          ),
        ),
      ],
    ),
  );
}
