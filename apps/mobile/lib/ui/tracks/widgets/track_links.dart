import 'dart:async';

import 'package:material_ui/material_ui.dart';
import 'package:provider/provider.dart';

import '../../../document/fields.dart';
import '../../../l10n/generated/messages.dart';
import '../../../repositories/track.dart';
import '../../core/buttons.dart';
import '../../core/colors.dart';
import '../../core/device_services.dart';
import '../../core/fields.dart';
import '../track_form_view_model.dart';

class TrackLinksField extends StatelessWidget {
  const TrackLinksField({required this.error, super.key});

  final String? error;

  @override
  Widget build(BuildContext context) {
    final messages = Messages.of(context);
    final model = context.watch<TrackFormViewModel>();
    return Padding(
      padding: const EdgeInsets.only(bottom: 16),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Text(messages.trackLinks, style: context.text.labelMedium),
          const SizedBox(height: 6),
          for (final (index, link) in model.links.indexed)
            _LinkRow(
              key: ValueKey('${model.generation}-$index'),
              index: index,
              link: link,
            ),
          if (error case final String error) FieldError(error),
          if (model.links.length < maxTrackLinks)
            Align(
              alignment: AlignmentDirectional.centerStart,
              child: AppButton(
                label: messages.trackAddLink,
                icon: Icons.add,
                kind: ButtonKind.outline,
                onPressed: model.addLink,
              ),
            ),
        ],
      ),
    );
  }
}

class _LinkRow extends StatelessWidget {
  const _LinkRow({required this.index, required this.link, super.key});

  final int index;
  final TrackLink link;

  @override
  Widget build(BuildContext context) {
    final messages = Messages.of(context);
    final model = context.read<TrackFormViewModel>();
    final number = index + 1;
    final address = link.url.trim();
    return Row(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Expanded(
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              CommitField(
                label: messages.trackLinkAddress(number),
                value: link.url,
                keyboardType: TextInputType.url,
                error: model.isBadAddress(link)
                    ? messages.trackLinkHttps
                    : null,
                onChanged: (value) => model.setLink(index, url: value),
                onCommit: (_) {},
              ),
              CommitField(
                label: messages.trackLinkLabelName(number),
                value: link.label,
                error: model.isLongLabel(link)
                    ? messages.projectsErrorsTooLong(maxTrackLinkLabelLength)
                    : null,
                onChanged: (value) => model.setLink(index, label: value),
                onCommit: (_) {},
              ),
            ],
          ),
        ),
        Column(
          children: [
            const SizedBox(height: 20),
            NamedIconButton(
              icon: Icons.open_in_new,
              name: messages.trackOpenLink(number),
              onPressed: isHttpsLink(address)
                  ? () => unawaited(
                      context.read<DeviceServices>().openInBrowser(
                        Uri.parse(address),
                      ),
                    )
                  : null,
            ),
            NamedIconButton(
              icon: Icons.close,
              name: messages.trackRemoveLink(number),
              onPressed: () => model.removeLink(index),
            ),
          ],
        ),
      ],
    );
  }
}
