import 'package:material_ui/material_ui.dart';

import 'buttons.dart';

bool hasLargeText(BuildContext context) =>
    MediaQuery.textScalerOf(context).scale(1) >= 1.3;

class ButtonPair extends StatelessWidget {
  const ButtonPair({required this.first, required this.second, super.key});

  final Widget first;
  final Widget second;

  @override
  Widget build(BuildContext context) => hasLargeText(context)
      ? ButtonGroup(children: [first, second])
      : Row(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Expanded(child: first),
            const SizedBox(width: 8),
            Expanded(child: second),
          ],
        );
}
