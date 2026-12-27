import 'dart:typed_data';

import 'package:material_ui/material_ui.dart';
import 'package:provider/provider.dart';

import '../../../document/json.dart';
import '../../../document/photo_crop.dart';
import '../../../l10n/generated/messages.dart';
import '../../../repositories/proposals.dart';
import '../../core/dashed_box.dart';
import '../../core/page.dart';
import '../../core/value_compare.dart';
import '../../resume/photo_view_model.dart';
import '../../resume/resume_view_model.dart';
import '../../resume/widgets/photo_block.dart';

class _WithPhoto extends StatelessWidget {
  const _WithPhoto({required this.builder});

  final Widget Function(BuildContext context, PhotoViewModel photo) builder;

  @override
  Widget build(BuildContext context) => ChangeNotifierProvider(
    create: (context) => PhotoViewModel(
      context.read<ResumeViewModel>(),
      context.read(),
      context.read(),
    ),
    child: Consumer<PhotoViewModel>(
      builder: (context, photo, _) => builder(context, photo),
    ),
  );
}

class PhotoCropPart extends StatelessWidget {
  const PhotoCropPart({
    required this.item,
    this.isProposedOnly = false,
    super.key,
  });

  final ProposalItem item;
  final bool isProposedOnly;

  @override
  Widget build(BuildContext context) {
    final messages = Messages.of(context);
    PhotoCrop? crop(Object? value) =>
        value == null ? null : PhotoCrop.fromJson(asJson(value));
    return _WithPhoto(
      builder: (context, photo) {
        final bytes = photo.bytes;
        Widget side(PhotoCrop? crop) => Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            _Thumbnail(bytes: bytes, crop: crop),
            if (crop == null) MutedText(messages.proposalsNoCrop),
          ],
        );
        return Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            if (isProposedOnly)
              side(crop(item.proposed))
            else
              ValueCompare(
                firstLabel: messages.proposalsCurrent,
                first: side(crop(item.current)),
                secondLabel: messages.proposalsProposed,
                second: side(crop(item.proposed)),
              ),
            if (photo.isMissing)
              MutedText(
                isProposedOnly
                    ? messages.proposalsPhotoCurrentUnavailable
                    : messages.proposalsPhotoUnavailable,
              ),
          ],
        );
      },
    );
  }
}

class PhotoRemovalPart extends StatelessWidget {
  const PhotoRemovalPart({this.isProposedOnly = false, super.key});

  final bool isProposedOnly;

  @override
  Widget build(BuildContext context) {
    final messages = Messages.of(context);
    if (isProposedOnly) return Text(messages.proposalsPhotoDeleteNote);
    return _WithPhoto(
      builder: (context, photo) => Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          ValueCompare(
            firstLabel: messages.proposalsCurrent,
            first: Align(
              alignment: AlignmentDirectional.centerStart,
              child: _Thumbnail(
                bytes: photo.bytes,
                crop: photo.photo == null ? null : cropOf(photo.photo!),
              ),
            ),
            secondLabel: messages.proposalsProposed,
            second: Align(
              alignment: AlignmentDirectional.centerStart,
              child: _Thumbnail(label: messages.proposalsNoPhoto),
            ),
          ),
          if (photo.isMissing)
            MutedText(messages.proposalsPhotoCurrentUnavailable),
          const SizedBox(height: 8),
          Text(messages.proposalsPhotoDeleteNote),
        ],
      ),
    );
  }
}

class _Thumbnail extends StatelessWidget {
  const _Thumbnail({this.bytes, this.crop, this.label});

  final Uint8List? bytes;
  final PhotoCrop? crop;
  final String? label;

  @override
  Widget build(BuildContext context) {
    final bytes = this.bytes;
    final child = bytes == null
        ? Center(child: MutedText(label ?? ''))
        : CroppedPhoto(bytes: bytes, crop: crop);
    return SizedBox.square(
      dimension: 80,
      child: bytes == null
          ? DashedBox(padding: const EdgeInsets.all(4), child: child)
          : Semantics(
              image: true,
              label: Messages.of(context).controlsPhoto,
              child: ClipRRect(
                borderRadius: BorderRadius.circular(10),
                child: child,
              ),
            ),
    );
  }
}
