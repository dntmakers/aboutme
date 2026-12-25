import 'dart:async';
import 'dart:io';

import 'package:go_router/go_router.dart';
import 'package:material_ui/material_ui.dart';
import 'package:provider/provider.dart';

import '../../document/resume.dart';
import '../../l10n/generated/messages.dart';
import '../../repositories/outcome.dart';
import '../../repositories/pdf_repository.dart';
import '../../repositories/resume_repository.dart';
import '../core/app_state.dart';
import '../core/buttons.dart';
import '../core/device_services.dart';
import '../core/failure_text.dart';
import '../core/notices.dart';
import '../core/page.dart';
import '../core/sheets.dart';

Future<void> showShareSheet(BuildContext context, ResumeMetadata metadata) =>
    showAppSheet<void>(
      context,
      title: Messages.of(context).shareTitle,
      builder: (context) => _ShareRows(metadata: metadata),
    );

class _ShareRows extends StatefulWidget {
  const _ShareRows({required this.metadata});

  final ResumeMetadata metadata;

  @override
  State<_ShareRows> createState() => _ShareRowsState();
}

class _ShareRowsState extends State<_ShareRows> {
  bool _isPreparing = false;
  bool _asksAboutSaved = false;
  bool _savesFile = false;
  String? _error;

  String get _id => widget.metadata.id;

  Uri get _address =>
      context.read<AppState>().info.publicAddress(widget.metadata.slug!);

  Rect? _origin(BuildContext context) {
    final box = context.findRenderObject();
    return box is RenderBox ? box.localToGlobal(Offset.zero) & box.size : null;
  }

  Future<void> _sharePdf(
    Rect? origin, {
    bool acceptsSaved = false,
    bool savesFile = false,
  }) async {
    final messages = Messages.of(context);
    final resumes = context.read<ResumeRepository>();
    final pdfs = context.read<PdfRepository>();
    final device = context.read<DeviceServices>();
    setState(() {
      _isPreparing = true;
      _asksAboutSaved = false;
      _savesFile = savesFile;
      _error = null;
    });
    final opened = await resumes.open(_id);
    if (opened case Done(:final value)) {
      final settled = acceptsSaved || await value.settle();
      if (!mounted) return;
      if (!settled) {
        setState(() {
          _isPreparing = false;
          _asksAboutSaved = true;
        });
        return;
      }
    }
    final revision = resumes.queueOf(_id)?.accepted.revision;
    final Outcome<ResumePdf> outcome = switch (opened) {
      Done(:final value) => await pdfs.load(
        _id,
        revision ?? value.accepted.revision,
      ),
      Failed(:final failure) => Failed(failure),
    };
    if (!mounted) return;
    setState(() {
      _isPreparing = false;
      if (outcome case Failed(:final failure)) {
        _error = failureText(
          messages,
          failure,
          fallback: messages.sharePdfFailed,
        );
      }
    });
    if (outcome case Done(:final value)) {
      if (savesFile) {
        await _saveFile(device, value.file, messages);
      } else {
        await device.shareFile(value.file, origin: origin);
      }
    }
  }

  Future<void> _saveFile(
    DeviceServices device,
    File file,
    Messages messages,
  ) async {
    try {
      final isSaved = await device.saveFile(file);
      if (!mounted || !isSaved) return;
      final messenger = ScaffoldMessenger.of(context);
      Navigator.of(context).pop();
      tellWith(messenger, messages.sharePdfSaveDone);
    } on Object {
      if (mounted) setState(() => _error = messages.sharePdfSaveFailed);
    }
  }

  @override
  Widget build(BuildContext context) {
    final messages = Messages.of(context);
    final metadata = widget.metadata;
    final device = context.read<DeviceServices>();
    if (_asksAboutSaved) return _askAboutSaved(messages);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        if (metadata.isPublic) ...[
          AppRow(
            title: messages.shareOpenPage,
            icon: Icons.open_in_new,
            onPressed: () => unawaited(device.openInBrowser(_address)),
          ),
          AppRow(
            title: messages.publishCopyLink,
            icon: Icons.copy,
            onPressed: () => unawaited(
              copyText(
                context,
                _address.toString(),
                message: messages.shareLinkCopied,
              ),
            ),
          ),
          Builder(
            builder: (context) => AppRow(
              title: messages.shareLink,
              icon: shareIcon(context),
              onPressed: () => unawaited(
                device.shareLink(
                  _address,
                  title: metadata.title,
                  origin: _origin(context),
                ),
              ),
            ),
          ),
          if (metadata.signInToView) MutedText(messages.shareSignInNote),
        ] else ...[
          StatusBanner(
            title: messages.shareNotPublicTitle,
            body: messages.shareNotPublicBody,
            action: messages.shareGoPublish,
            onAction: () {
              final router = GoRouter.of(context);
              Navigator.of(context).pop();
              router.go('/resumes/$_id/publish');
            },
          ),
          const SizedBox(height: 8),
        ],
        Builder(
          builder: (context) => AppRow(
            title: _isPreparing
                ? messages.sharePreparingPdf
                : messages.sharePdf,
            icon: Icons.picture_as_pdf_outlined,
            onPressed: _isPreparing
                ? null
                : () => unawaited(_sharePdf(_origin(context))),
          ),
        ),
        AppRow(
          title: messages.sharePdfSave,
          icon: Icons.save_alt,
          onPressed: _isPreparing
              ? null
              : () => unawaited(_sharePdf(null, savesFile: true)),
        ),
        if (!metadata.isPublic) MutedText(messages.shareDraftPdfNote),
        if (_error case final String error) ...[
          const SizedBox(height: 12),
          StatusBanner(title: error, kind: BannerKind.error),
        ],
      ],
    );
  }

  Widget _askAboutSaved(Messages messages) => Column(
    crossAxisAlignment: CrossAxisAlignment.stretch,
    children: [
      StatusBanner(
        title: messages.sharePdfNotLatestTitle,
        body: messages.sharePdfNotLatestBody,
      ),
      const SizedBox(height: 16),
      ButtonGroup(
        children: [
          Builder(
            builder: (context) => AppButton(
              label: messages.sharePdfSaved,
              onPressed: () => unawaited(
                _sharePdf(
                  _origin(context),
                  acceptsSaved: true,
                  savesFile: _savesFile,
                ),
              ),
            ),
          ),
          AppButton(
            label: messages.commonCancel,
            kind: ButtonKind.outline,
            onPressed: () => setState(() => _asksAboutSaved = false),
          ),
        ],
      ),
    ],
  );
}
