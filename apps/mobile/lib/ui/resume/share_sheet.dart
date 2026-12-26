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

enum _PdfTask { share, save }

class _ShareRowsState extends State<_ShareRows> {
  _PdfTask? _running;
  bool _asksAboutSaved = false;
  _PdfTask _asked = _PdfTask.share;
  String? _error;

  String get _id => widget.metadata.id;

  Uri get _address =>
      context.read<AppState>().info.publicAddress(widget.metadata.slug!);

  Rect? _origin(BuildContext context) {
    final box = context.findRenderObject();
    return box is RenderBox ? box.localToGlobal(Offset.zero) & box.size : null;
  }

  Future<void> _run(
    _PdfTask task,
    Rect? origin, {
    bool acceptsSaved = false,
  }) async {
    final messages = Messages.of(context);
    final resumes = context.read<ResumeRepository>();
    final pdfs = context.read<PdfRepository>();
    final device = context.read<DeviceServices>();
    setState(() {
      _running = task;
      _asksAboutSaved = false;
      _asked = task;
      _error = null;
    });
    final opened = await resumes.open(_id);
    if (opened case Done(:final value)) {
      final settled = acceptsSaved || await value.settle();
      if (!mounted) return;
      if (!settled) {
        setState(() {
          _running = null;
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
    String? problem;
    switch (outcome) {
      case Failed(:final failure):
        problem = failureText(
          messages,
          failure,
          fallback: messages.sharePdfFailed,
        );
      case Done(:final value) when task == _PdfTask.save:
        problem = await _saveFile(device, value.file, messages);
      case Done(:final value):
        problem = await _shareFile(device, value.file, origin, messages);
    }
    if (!mounted) return;
    setState(() {
      _running = null;
      _error = problem;
    });
  }

  static Future<String?> _shareFile(
    DeviceServices device,
    File file,
    Rect? origin,
    Messages messages,
  ) async {
    try {
      await device.shareFile(file, origin: origin);
      return null;
    } on Object {
      return messages.sharePdfFailed;
    }
  }

  Future<String?> _saveFile(
    DeviceServices device,
    File file,
    Messages messages,
  ) async {
    try {
      final isSaved = await device.saveFile(file);
      if (!mounted || !isSaved) return null;
      final messenger = ScaffoldMessenger.of(context);
      leaveRoute(context);
      tellWith(messenger, messages.sharePdfSaveDone);
      return null;
    } on Object {
      return messages.sharePdfSaveFailed;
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
            title: _running == _PdfTask.share
                ? messages.sharePreparingPdf
                : messages.sharePdf,
            icon: Icons.picture_as_pdf_outlined,
            onPressed: _running != null
                ? null
                : () => unawaited(_run(_PdfTask.share, _origin(context))),
          ),
        ),
        AppRow(
          title: _running == _PdfTask.save
              ? messages.sharePreparingPdf
              : messages.sharePdfSave,
          icon: Icons.save_alt,
          onPressed: _running != null
              ? null
              : () => unawaited(_run(_PdfTask.save, null)),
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
              onPressed: () =>
                  unawaited(_run(_asked, _origin(context), acceptsSaved: true)),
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
