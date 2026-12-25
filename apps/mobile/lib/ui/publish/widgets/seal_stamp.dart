import 'package:flutter/services.dart';
import 'package:material_ui/material_ui.dart';

import '../../core/status.dart';

const Duration sealLands = Duration(milliseconds: 180);
const Duration sealLifts = Duration(milliseconds: 120);

class SealStamp extends StatefulWidget {
  const SealStamp({required this.isShown, required this.slug, super.key});

  final bool isShown;
  final String slug;

  @override
  State<SealStamp> createState() => _SealStampState();
}

class _SealStampState extends State<SealStamp>
    with SingleTickerProviderStateMixin {
  late final AnimationController _press = AnimationController(
    vsync: this,
    duration: sealLands,
    reverseDuration: sealLifts,
    value: widget.isShown ? 1 : 0,
  )..addStatusListener((_) => setState(() {}));

  @override
  void didUpdateWidget(SealStamp old) {
    super.didUpdateWidget(old);
    if (old.isShown == widget.isShown) return;
    final isStill = MediaQuery.disableAnimationsOf(context);
    if (widget.isShown) {
      HapticFeedback.mediumImpact().ignore();
      isStill ? _press.value = 1 : _press.forward(from: 0).ignore();
    } else {
      isStill ? _press.value = 0 : _press.reverse().ignore();
    }
  }

  @override
  void dispose() {
    _press.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    if (_press.isDismissed) return const SizedBox.shrink();
    return Padding(
      padding: const EdgeInsets.symmetric(vertical: 16),
      child: Center(
        child: FadeTransition(
          opacity: _press,
          child: ScaleTransition(
            scale: Tween<double>(begin: 1.12, end: 1).animate(_press),
            child: SealTicket(slug: widget.slug),
          ),
        ),
      ),
    );
  }
}
