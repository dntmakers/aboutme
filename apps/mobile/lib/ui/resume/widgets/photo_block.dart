import 'dart:async';
import 'dart:typed_data';

import 'package:material_ui/material_ui.dart';
import 'package:provider/provider.dart';

import '../../../document/json.dart';
import '../../../document/photo_crop.dart';
import '../../../editing/intents.dart';
import '../../../l10n/generated/messages.dart';
import '../../../repositories/outcome.dart';
import '../../core/app_state.dart';
import '../../core/buttons.dart';
import '../../core/colors.dart';
import '../../core/failure_text.dart';
import '../../core/notices.dart';
import '../../core/page.dart';
import '../../core/sheets.dart';
import '../photo_crop_screen.dart';
import '../photo_view_model.dart';
import '../resume_view_model.dart';

class PhotoBlock extends StatelessWidget {
  const PhotoBlock({super.key});

  @override
  Widget build(BuildContext context) => ChangeNotifierProvider(
    create: (context) => PhotoViewModel(
      context.read<ResumeViewModel>(),
      context.read(),
      context.read(),
    ),
    child: const _PhotoBody(),
  );
}

class _PhotoBody extends StatelessWidget {
  const _PhotoBody();

  @override
  Widget build(BuildContext context) {
    final messages = Messages.of(context);
    final model = context.watch<PhotoViewModel>();
    final resume = context.watch<ResumeViewModel>();
    final isOffline = context.watch<AppState>().isOffline;
    final photo = model.photo;
    final bytes = model.bytes;
    final problem = _problem(messages, model);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Semantics(
          header: true,
          child: Text(messages.controlsPhoto, style: context.text.labelMedium),
        ),
        const SizedBox(height: 8),
        if (photo == null)
          MutedText(messages.controlsNoPhoto)
        else if (bytes != null)
          Align(
            alignment: AlignmentDirectional.centerStart,
            child: Semantics(
              image: true,
              label: messages.controlsPhoto,
              child: ClipRRect(
                borderRadius: BorderRadius.circular(10),
                child: SizedBox.square(
                  dimension: 72,
                  child: CroppedPhoto(bytes: bytes, crop: cropOf(photo)),
                ),
              ),
            ),
          )
        else
          MutedText(
            model.isLoading
                ? messages.controlsPhotoPreviewLoading
                : messages.controlsPhotoPreviewUnavailable,
          ),
        const SizedBox(height: 12),
        if (model.isUploading) ...[
          Text(messages.controlsPhotoUploading),
          const SizedBox(height: 8),
          const LinearProgressIndicator(),
        ] else
          Wrap(
            spacing: 8,
            runSpacing: 8,
            children: [
              AppButton(
                label: photo == null
                    ? messages.controlsUploadPhoto
                    : messages.controlsReplacePhoto,
                kind: ButtonKind.outline,
                needsConnection: true,
                isOffline: isOffline,
                onPressed: () => unawaited(_replace(context, model)),
              ),
              if (photo != null && bytes != null)
                AppButton(
                  label: messages.controlsCropPhoto,
                  kind: ButtonKind.outline,
                  onPressed: () => unawaited(_crop(context, resume, model)),
                ),
              if (photo != null)
                AppButton(
                  label: messages.controlsDeletePhoto,
                  kind: ButtonKind.destructive,
                  needsConnection: true,
                  isOffline: isOffline,
                  onPressed: () => unawaited(_delete(context, resume, model)),
                ),
            ],
          ),
        const SizedBox(height: 8),
        MutedText(messages.controlsPhotoUploadHint),
        if (resume.isPublic) MutedText(messages.photoPublicNote),
        if (problem != null) ...[
          const SizedBox(height: 12),
          StatusBanner(title: problem, kind: BannerKind.error),
        ],
      ],
    );
  }

  static String? _problem(Messages messages, PhotoViewModel model) =>
      switch (model.problem) {
        PhotoProblem.none => null,
        PhotoProblem.type => messages.controlsImageType,
        PhotoProblem.tooLarge => messages.controlsImageLarge,
        PhotoProblem.blocked => messages.publishBlockedSaving,
        PhotoProblem.failed => switch (model.failure) {
          null => messages.controlsImageInvalid,
          Failure(kind: FailureKind.changed) =>
            messages.controlsPhotoPrecondition,
          Failure(:final isUncertain) && final failure => failureText(
            messages,
            failure,
            fallback: isUncertain
                ? messages.controlsPhotoRequestUnknown
                : messages.controlsImageInvalid,
          ),
        },
      };

  static Future<void> _replace(
    BuildContext context,
    PhotoViewModel model,
  ) async {
    final resume = context.read<ResumeViewModel>();
    final isDone = await model.replace();
    if (isDone && context.mounted) await _crop(context, resume, model);
  }

  static Future<void> _crop(
    BuildContext context,
    ResumeViewModel resume,
    PhotoViewModel model,
  ) async {
    var bytes = model.bytes;
    for (var wait = 0; bytes == null && wait < 50; wait += 1) {
      await Future<void>.delayed(const Duration(milliseconds: 100));
      if (!context.mounted) return;
      bytes = model.bytes;
    }
    final photo = model.photo;
    if (bytes == null || photo == null || !context.mounted) return;
    final chosen = await showPhotoCrop(context, bytes, cropOf(photo));
    if (chosen != null) resume.edit(PhotoCropIntent(chosen.crop?.toJson()));
  }

  static Future<void> _delete(
    BuildContext context,
    ResumeViewModel resume,
    PhotoViewModel model,
  ) {
    final messages = Messages.of(context);
    return showConfirm(
      context,
      title: messages.controlsDeletePhotoTitle,
      paragraphs: [
        messages.controlsDeletePhotoDescription,
        if (resume.isPublic) messages.photoDeletePublic,
      ],
      action: messages.controlsDeletePhoto,
      kind: ButtonKind.destructive,
      onConfirm: () async => switch (await model.delete()) {
        Done() => const ActionDone(),
        Failed() => ActionFailed(
          _problem(messages, model) ?? messages.commonError,
        ),
      },
    );
  }
}

PhotoCrop? cropOf(Json photo) =>
    photo['crop'] == null ? null : PhotoCrop.fromJson(asJson(photo['crop']));

class CroppedPhoto extends StatelessWidget {
  const CroppedPhoto({required this.bytes, required this.crop, super.key});

  final Uint8List bytes;
  final PhotoCrop? crop;

  @override
  Widget build(BuildContext context) {
    final crop = this.crop;
    if (crop == null) return Image.memory(bytes, fit: BoxFit.cover);
    return LayoutBuilder(
      builder: (context, constraints) {
        final width = constraints.maxWidth / crop.width;
        final height = constraints.maxHeight / crop.height;
        return ClipRect(
          child: OverflowBox(
            alignment: Alignment.topLeft,
            minWidth: width,
            maxWidth: width,
            minHeight: height,
            maxHeight: height,
            child: Transform.translate(
              offset: Offset(-crop.x * width, -crop.y * height),
              child: Image.memory(bytes, fit: BoxFit.fill),
            ),
          ),
        );
      },
    );
  }
}
