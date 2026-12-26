import 'dart:async';

import 'package:flutter/services.dart';
import 'package:flutter_quill/flutter_quill.dart' as quill;
import 'package:material_ui/material_ui.dart';

import '../../document/fields.dart';
import '../../document/rich_text.dart';
import '../../l10n/generated/messages.dart';
import '../core/buttons.dart';
import '../core/clamped_text.dart';
import '../core/colors.dart';
import '../core/fields.dart';
import '../core/notices.dart';
import '../core/page.dart';
import '../core/pinned.dart';
import '../core/rich_text_view.dart';
import '../core/sheets.dart';

const Duration textPause = Duration(milliseconds: 400);
const double _toolbarHeight = 57;

class TextTarget {
  const TextTarget({
    required this.label,
    required this.source,
    required this.onCommit,
    required this.onEditOnWeb,
    this.locale,
    this.mark,
    this.maxBytes = maxRichTextBytes,
  });

  final String label;
  final String source;
  final bool Function(String? value) onCommit;
  final VoidCallback onEditOnWeb;
  final Locale? locale;
  final Widget? mark;
  final int maxBytes;
}

Future<void> showTextEditor(BuildContext context, TextTarget target) =>
    Navigator.of(context, rootNavigator: true).push(
      MaterialPageRoute<void>(
        fullscreenDialog: true,
        builder: (_) => TextScreen(target: target),
      ),
    );

class TextScreen extends StatefulWidget {
  const TextScreen({required this.target, super.key});

  final TextTarget target;

  @override
  State<TextScreen> createState() => _TextScreenState();
}

class _TextScreenState extends State<TextScreen> {
  late final RichTextDocument _stored = RichTextDocument.parse(
    widget.target.source,
  );
  late final Set<String> _newTabLinks = _stored.newTabLinks;
  late final quill.Document _document = quill.Document.fromJson(
    _stored.toDelta(),
  );
  late final quill.QuillController _editor = quill.QuillController(
    document: _document,
    selection: TextSelection.collapsed(offset: _document.length - 1),
    config: const quill.QuillControllerConfig(
      // ignore: experimental_member_use
      clipboardConfig: quill.QuillClipboardConfig(
        // ignore: experimental_member_use
        enableExternalRichPaste: false,
      ),
    ),
  );
  final FocusNode _focus = FocusNode();
  final ScrollController _scroll = ScrollController();
  StreamSubscription<quill.DocChange>? _changes;
  late final AppLifecycleListener _lifecycle;
  Timer? _pause;
  late String? _committed = richTextValue(_stored);
  bool _isTooLong = false;
  bool _isRefused = false;

  bool get _isUnsaved => _isTooLong || _isRefused;

  @override
  void initState() {
    super.initState();
    _changes = _editor.document.changes.listen((_) => _changed());
    _editor.addListener(_redraw);
    _lifecycle = AppLifecycleListener(onInactive: _commit);
  }

  @override
  void dispose() {
    _lifecycle.dispose();
    _pause?.cancel();
    unawaited(_changes?.cancel());
    _editor
      ..removeListener(_redraw)
      ..dispose();
    _focus.dispose();
    _scroll.dispose();
    super.dispose();
  }

  void _redraw() => setState(() {});

  void _changed() {
    _pause?.cancel();
    _pause = Timer(textPause, _commit);
  }

  void _commit() {
    _pause?.cancel();
    _pause = null;
    if (!_stored.isExact) return;
    final value = richTextValue(
      RichTextDocument.fromDelta(
        _editor.document.toDelta().toJson(),
        newTabLinks: _newTabLinks,
      ),
    );
    final isTooLong =
        value != null && richTextBytes(value) > widget.target.maxBytes;
    final isTaken =
        !isTooLong && (value == _committed || widget.target.onCommit(value));
    if (isTaken) _committed = value;
    final isRefused = !isTooLong && !isTaken;
    if (mounted && (isTooLong != _isTooLong || isRefused != _isRefused)) {
      setState(() {
        _isTooLong = isTooLong;
        _isRefused = isRefused;
      });
    }
  }

  Future<void> _leave() async {
    _commit();
    final navigator = Navigator.of(context);
    if (_isUnsaved) {
      final isDiscarded = await _askToDiscard();
      if (!isDiscarded || !mounted) return;
    }
    navigator.pop();
  }

  Future<bool> _askToDiscard() async {
    final messages = Messages.of(context);
    final isDiscarded = await showDialog<bool>(
      context: context,
      barrierColor: context.brand.overlay,
      builder: (dialog) => DialogFrame(
        title: _isTooLong
            ? messages.textTooLongTitle
            : messages.resumeJournalFull,
        children: [
          Text(messages.textTooLongBody, style: context.text.bodyMedium),
          const SizedBox(height: 16),
          ButtonGroup(
            children: [
              AppButton(
                label: messages.trackKeepEditing,
                onPressed: () => Navigator.of(dialog).pop(false),
              ),
              AppButton(
                label: messages.textCopyAll,
                kind: ButtonKind.outline,
                onPressed: () => unawaited(
                  copyText(context, _editor.document.toPlainText().trim()),
                ),
              ),
              AppButton(
                label: messages.textDiscard,
                kind: ButtonKind.destructive,
                onPressed: () => Navigator.of(dialog).pop(true),
              ),
            ],
          ),
        ],
      ),
    );
    return isDiscarded ?? false;
  }

  @override
  Widget build(BuildContext context) {
    final messages = Messages.of(context);
    final isEditable = _stored.isExact;
    final barHeight = widget.target.mark == null
        ? 56.0
        : titleBarHeight(context);
    final view = MediaQuery.of(context);
    final hidesBar = isCramped(
      context,
      view.size.height - view.padding.top - barHeight - _toolbarHeight,
    );
    return PopScope(
      canPop: false,
      onPopInvokedWithResult: (didPop, _) {
        if (!didPop) unawaited(_leave());
      },
      child: Scaffold(
        appBar: hidesBar
            ? null
            : AppBar(
                leading: BackButton(
                  onPressed: () => Navigator.of(context).maybePop(),
                ),
                toolbarHeight: barHeight,
                title: MediaQuery.withClampedTextScaling(
                  maxScaleFactor: 1.5,
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Semantics(
                        header: true,
                        child: ClampedText(
                          widget.target.label,
                          style: context.text.titleMedium,
                        ),
                      ),
                      ?widget.target.mark,
                    ],
                  ),
                ),
                actions: [
                  BarAction(
                    child: AppButton(
                      label: messages.commonDone,
                      kind: ButtonKind.text,
                      onPressed: () => Navigator.of(context).maybePop(),
                    ),
                  ),
                ],
              ),
        body: SafeArea(
          child: isEditable ? _editing(messages) : _readOnly(messages),
        ),
      ),
    );
  }

  Widget _readOnly(Messages messages) => ListView(
    padding: const EdgeInsets.all(16),
    children: [
      StatusBanner(
        title: messages.textReadOnlyTitle,
        body: messages.textReadOnlyBody,
      ),
      const SizedBox(height: 8),
      WebLinkRow(
        title: messages.textEditOnWeb,
        onPressed: widget.target.onEditOnWeb,
      ),
      const SizedBox(height: 8),
      RichTextView(
        widget.target.source,
        locale: widget.target.locale,
        showsAddresses: true,
      ),
    ],
  );

  Widget _editing(Messages messages) => Column(
    children: [
      Expanded(
        child: Semantics(
          label: widget.target.label,
          child: quill.QuillEditor(
            controller: _editor,
            focusNode: _focus,
            scrollController: _scroll,
            config: quill.QuillEditorConfig(
              autoFocus: true,
              expands: true,
              padding: const EdgeInsets.all(16),
              onLaunchUrl: (_) {},
              linkActionPickerDelegate: (_, _, _) async =>
                  quill.LinkMenuAction.none,
              customStyles: _styles(context),
              customShortcuts: const {},
            ),
          ),
        ),
      ),
      if (_isUnsaved)
        Padding(
          padding: const EdgeInsets.symmetric(horizontal: 16),
          child: FieldError(
            _isTooLong
                ? messages.fieldsSectionRichTextTooLong
                : messages.resumeJournalFull,
          ),
        ),
      _Toolbar(editor: _editor, onLink: () => unawaited(_link())),
    ],
  );

  quill.DefaultStyles _styles(BuildContext context) {
    final body = context.text.bodyLarge!;
    const spacing = quill.HorizontalSpacing.zero;
    const vertical = quill.VerticalSpacing(0, 6);
    return quill.DefaultStyles(
      paragraph: quill.DefaultTextBlockStyle(
        body,
        spacing,
        vertical,
        quill.VerticalSpacing.zero,
        null,
      ),
      lists: quill.DefaultListBlockStyle(
        body,
        spacing,
        vertical,
        quill.VerticalSpacing.zero,
        null,
        null,
      ),
      bold: const TextStyle(
        fontWeight: FontWeight.w700,
        fontVariations: [FontVariation('wght', 700)],
      ),
      link: TextStyle(
        color: context.brand.link,
        decoration: TextDecoration.underline,
      ),
    );
  }

  Future<void> _link() async {
    final messages = Messages.of(context);
    final current =
        _editor.getSelectionStyle().attributes[quill.Attribute.link.key]?.value
            as String? ??
        '';
    final chosen = await showAppSheet<({String? href})>(
      context,
      title: messages.richTextLink,
      builder: (_) => _LinkSheet(href: current),
    );
    if (chosen == null) return;
    final href = chosen.href;
    if (href != null && _editor.selection.isCollapsed && current.isEmpty) {
      final at = _editor.selection.baseOffset;
      _editor
        ..replaceText(
          at,
          0,
          href,
          TextSelection(baseOffset: at, extentOffset: at + href.length),
        )
        ..formatText(at, href.length, quill.LinkAttribute(href));
      return;
    }
    if (_editor.selection.isCollapsed) _selectLink();
    _editor.formatSelection(quill.LinkAttribute(href));
  }

  void _selectLink() {
    final range = quill.QuillTextLink.prepare(_editor);
    final text = range.text;
    if (text.isEmpty) return;
    final whole = _editor.document.toPlainText();
    final at = _editor.selection.baseOffset;
    final start = whole.lastIndexOf(text, at);
    if (start < 0 || start + text.length < at) return;
    _editor.updateSelection(
      TextSelection(baseOffset: start, extentOffset: start + text.length),
      quill.ChangeSource.local,
    );
  }
}

class _Toolbar extends StatelessWidget {
  const _Toolbar({required this.editor, required this.onLink});

  final quill.QuillController editor;
  final VoidCallback onLink;

  bool _has(quill.Attribute<Object?> attribute) =>
      editor.getSelectionStyle().attributes[attribute.key]?.value ==
      attribute.value;

  void _toggle(quill.Attribute<Object?> attribute) => editor.formatSelection(
    _has(attribute) ? quill.Attribute.clone(attribute, null) : attribute,
  );

  @override
  Widget build(BuildContext context) {
    final messages = Messages.of(context);
    final isLinked = editor.getSelectionStyle().attributes.containsKey(
      quill.Attribute.link.key,
    );
    Widget toggle(
      IconData icon,
      String name,
      quill.Attribute<Object?> attribute,
    ) => NamedIconButton(
      icon: icon,
      name: name,
      isSelected: _has(attribute),
      onPressed: () {
        unawaited(HapticFeedback.selectionClick());
        _toggle(attribute);
      },
    );
    return DecoratedBox(
      decoration: BoxDecoration(
        color: context.colors.surface,
        border: Border(top: BorderSide(color: context.colors.outlineVariant)),
      ),
      child: Semantics(
        label: messages.richTextToolbar,
        container: true,
        explicitChildNodes: true,
        child: SingleChildScrollView(
          scrollDirection: Axis.horizontal,
          padding: const EdgeInsets.symmetric(horizontal: 4, vertical: 4),
          child: Row(
            spacing: 8,
            children: [
              toggle(
                Icons.format_bold,
                messages.richTextBold,
                quill.Attribute.bold,
              ),
              toggle(
                Icons.format_italic,
                messages.richTextItalic,
                quill.Attribute.italic,
              ),
              toggle(
                Icons.format_underlined,
                messages.richTextUnderline,
                quill.Attribute.underline,
              ),
              toggle(
                Icons.format_list_bulleted,
                messages.richTextBulletList,
                quill.Attribute.ul,
              ),
              toggle(
                Icons.format_list_numbered,
                messages.richTextOrderedList,
                quill.Attribute.ol,
              ),
              NamedIconButton(
                icon: Icons.link,
                name: messages.richTextLink,
                isSelected: isLinked,
                onPressed: onLink,
              ),
              NamedIconButton(
                icon: Icons.link_off,
                name: messages.richTextUnlink,
                onPressed: isLinked
                    ? () => editor.formatSelection(
                        const quill.LinkAttribute(null),
                      )
                    : null,
              ),
            ],
          ),
        ),
      ),
    );
  }
}

class _LinkSheet extends StatefulWidget {
  const _LinkSheet({required this.href});

  final String href;

  @override
  State<_LinkSheet> createState() => _LinkSheetState();
}

class _LinkSheetState extends State<_LinkSheet> {
  late final TextEditingController _href = TextEditingController(
    text: widget.href,
  );
  bool _isInvalid = false;

  @override
  void dispose() {
    _href.dispose();
    super.dispose();
  }

  void _apply() {
    final href = withScheme(_href.text);
    if (!isRichTextLink(href)) {
      setState(() => _isInvalid = true);
      return;
    }
    Navigator.of(context).pop((href: href));
  }

  @override
  Widget build(BuildContext context) {
    final messages = Messages.of(context);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        FieldBlock(
          label: messages.richTextLinkUrl,
          error: _isInvalid ? messages.fieldsLinksInvalid : null,
          child: Semantics(
            label: messages.richTextLinkUrl,
            child: TextField(
              controller: _href,
              autofocus: true,
              autocorrect: false,
              keyboardType: TextInputType.url,
              textInputAction: TextInputAction.done,
              style: context.text.bodyLarge,
              onSubmitted: (_) => _apply(),
            ),
          ),
        ),
        ButtonGroup(
          children: [
            AppButton(label: messages.textLinkApply, onPressed: _apply),
            if (widget.href.isNotEmpty)
              AppButton(
                label: messages.richTextUnlink,
                kind: ButtonKind.outline,
                onPressed: () => Navigator.of(context).pop((href: null)),
              ),
          ],
        ),
      ],
    );
  }
}

class RichTextField extends StatelessWidget {
  const RichTextField({
    required this.target,
    this.isMarked = false,
    this.error,
    super.key,
  });

  final TextTarget target;
  final bool isMarked;
  final String? error;

  @override
  Widget build(BuildContext context) => FieldBlock(
    label: target.label,
    error: error,
    child: Semantics(
      button: true,
      label: target.label,
      child: Material(
        color: context.colors.surface,
        shape: RoundedRectangleBorder(
          borderRadius: BorderRadius.circular(10),
          side: BorderSide(
            color: isMarked ? context.colors.error : context.colors.outline,
            width: isMarked ? 2 : 1,
          ),
        ),
        clipBehavior: Clip.antiAlias,
        child: InkWell(
          onTap: () => unawaited(showTextEditor(context, target)),
          child: ConstrainedBox(
            constraints: const BoxConstraints(minHeight: 72),
            child: Padding(
              padding: const EdgeInsets.all(12),
              child: Row(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Expanded(
                    child: target.source.isEmpty
                        ? MutedText(
                            Messages.of(context).conflictEmptyValue,
                            style: context.text.bodyLarge,
                          )
                        : RichTextView(
                            target.source,
                            locale: target.locale,
                            maxLines: 6,
                          ),
                  ),
                  const Icon(Icons.edit_outlined),
                ],
              ),
            ),
          ),
        ),
      ),
    ),
  );
}
