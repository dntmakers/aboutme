import 'dart:async';

import 'package:material_ui/material_ui.dart';
import 'package:provider/provider.dart';

import '../../../document/document_view.dart';
import '../../../document/fields.dart';
import '../../../document/ids.dart';
import '../../../document/json.dart';
import '../../../editing/intents.dart';
import '../../../l10n/generated/messages.dart';
import '../../core/app_state.dart';
import '../../core/buttons.dart';
import '../../core/chips.dart';
import '../../core/choices.dart';
import '../../core/colors.dart';
import '../../core/fields.dart';
import '../../core/notices.dart';
import '../../core/page.dart';
import '../../core/sheets.dart';
import '../field_labels.dart';
import '../resume_view_model.dart';

class ContactList extends StatefulWidget {
  const ContactList({super.key});

  @override
  State<ContactList> createState() => _ContactListState();
}

class _ContactListState extends State<ContactList> {
  static bool _owns(EditIntent intent) =>
      intent is PersonalField && intent.path == 'details';

  String _holdAs(ResumeViewModel model, String id, String type) =>
      '${model.resumeId}.contact.$id.$type';

  bool _write(ResumeViewModel model, List<Json> contacts) => model.edit(
    PersonalField(
      'details',
      contacts.isEmpty ? const Presence.absent() : Presence.of(contacts),
    ),
  );

  bool _change(ResumeViewModel model, String id, Json Function(Json) change) =>
      _write(model, [
        for (final contact in contactsOf(model.document))
          contact['id'] == id ? change(contact) : contact,
      ]);

  Future<void> _setType(ResumeViewModel model, Json contact) async {
    final messages = Messages.of(context);
    final id = contact['id']! as String;
    final type = await showChoices<String>(
      context,
      title: messages.fieldsPersonalType,
      selected: contact['type']! as String,
      choices: [
        for (final type in contactTypes)
          Choice(type, contactTypeName(messages, type)),
      ],
    );
    if (type == null) return;
    if (!mounted) return;
    final held = context.read<AppState>().held;
    final last = _holdAs(model, id, contact['type']! as String);
    final typed = held.read<String>(last) ?? contact['value'] as String? ?? '';
    final value = contactNeedsHttps(type) ? withScheme(typed) : typed.trim();
    final fits = !contactNeedsHttps(type) || isHttpsLink(value);
    held.release(last);
    if (!fits) held.hold(_holdAs(model, id, type), typed);
    _change(
      model,
      id,
      (item) => {...item, 'type': type, 'value': fits ? value : ''},
    );
  }

  Future<void> _setDisplay(ResumeViewModel model, Json contact) async {
    final messages = Messages.of(context);
    final chosen = await showChoices<String>(
      context,
      title: messages.fieldsPersonalShowAs,
      selected: contact['display'] as String? ?? 'short',
      choices: [
        Choice('short', messages.fieldsPersonalShortAddress),
        Choice('full', messages.fieldsPersonalFullAddress),
        Choice('label', messages.fieldsPersonalLabelDisplay),
      ],
    );
    if (chosen == null) return;
    _change(
      model,
      contact['id']! as String,
      (item) => chosen == 'short'
          ? withoutKey(item, 'display')
          : {...item, 'display': chosen},
    );
  }

  void _move(ResumeViewModel model, int from, int to) {
    final contacts = contactsOf(model.document);
    final contact = contacts.removeAt(from);
    contacts.insert(to, contact);
    _write(model, contacts);
    final messages = Messages.of(context);
    announce(
      context,
      messages.reorderMoved(
        contactTypeName(messages, contact['type']! as String),
        to + 1,
        contacts.length,
      ),
    );
  }

  Future<void> _more(ResumeViewModel model, List<Json> contacts, int index) {
    final messages = Messages.of(context);
    final contact = contacts[index];
    final id = contact['id']! as String;
    final isHidden = contact['isHidden'] == true;
    return showRowMenu(
      context,
      title: contactTypeName(messages, contact['type']! as String),
      items: [
        MenuItem(
          label: messages.fieldsPersonalHideDetail,
          name:
              '${messages.fieldsPersonalHideDetail}, '
              '${isHidden ? messages.proposalsHidden : messages.proposalsShown}',
          icon: isHidden ? Icons.check_box : Icons.check_box_outline_blank,
          onSelected: () =>
              _change(model, id, (item) => {...item, 'isHidden': !isHidden}),
        ),
        if (index > 0)
          MenuItem(
            label: messages.fieldsPersonalMoveUp,
            icon: Icons.arrow_upward,
            onSelected: () => _move(model, index, index - 1),
          ),
        if (index < contacts.length - 1)
          MenuItem(
            label: messages.fieldsPersonalMoveDown,
            icon: Icons.arrow_downward,
            onSelected: () => _move(model, index, index + 1),
          ),
        MenuItem(
          label: messages.fieldsPersonalRemoveDetail,
          icon: Icons.delete_outline,
          isDestructive: true,
          onSelected: () => _write(model, [
            for (final item in contacts)
              if (item['id'] != id) item,
          ]),
        ),
      ],
    );
  }

  @override
  Widget build(BuildContext context) {
    final messages = Messages.of(context);
    final model = context.watch<ResumeViewModel>();
    final contacts = contactsOf(model.document);
    final isMarked = model.conflictWhere(_owns) != null;
    final issue = model.issuesWhere(_owns).firstOrNull;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        if (issue != null) FieldError(issueText(messages, issue)),
        for (final (index, contact) in contacts.indexed)
          _ContactCard(
            key: ValueKey(contact['id']),
            contact: contact,
            holdAs: _holdAs(
              model,
              contact['id']! as String,
              contact['type']! as String,
            ),
            isMarked: isMarked,
            onType: () => unawaited(_setType(model, contact)),
            onValue: (value) => _change(
              model,
              contact['id']! as String,
              (item) => {...item, 'value': value},
            ),
            onLabel: (value) => _change(
              model,
              contact['id']! as String,
              (item) => value.trim().isEmpty
                  ? withoutKey(item, 'label')
                  : {...item, 'label': value.trim()},
            ),
            onDisplay: () => unawaited(_setDisplay(model, contact)),
            onMore: () => unawaited(_more(model, contacts, index)),
          ),
        if (contacts.length >= maxContacts)
          MutedText(messages.fieldsPersonalContactLimit)
        else
          Align(
            alignment: AlignmentDirectional.centerStart,
            child: AppButton(
              label: messages.fieldsPersonalAddDetail,
              icon: Icons.add,
              kind: ButtonKind.outline,
              onPressed: () => _write(model, [
                ...contacts,
                {
                  'id': newUuid(),
                  'type': contacts.any((item) => item['type'] == 'email')
                      ? 'phone'
                      : 'email',
                  'value': '',
                  'isHidden': false,
                },
              ]),
            ),
          ),
      ],
    );
  }
}

class _ContactCard extends StatelessWidget {
  const _ContactCard({
    required this.contact,
    required this.holdAs,
    required this.isMarked,
    required this.onType,
    required this.onValue,
    required this.onLabel,
    required this.onDisplay,
    required this.onMore,
    super.key,
  });

  final Json contact;
  final String holdAs;
  final bool isMarked;
  final VoidCallback onType;
  final bool Function(String value) onValue;
  final bool Function(String value) onLabel;
  final VoidCallback onDisplay;
  final VoidCallback onMore;

  static TextInputType _keyboard(String type) => switch (type) {
    'email' => TextInputType.emailAddress,
    'phone' => TextInputType.phone,
    'website' || 'linkedin' || 'github' || 'twitter' => TextInputType.url,
    _ => TextInputType.text,
  };

  @override
  Widget build(BuildContext context) {
    final messages = Messages.of(context);
    final type = contact['type']! as String;
    final display = contact['display'] as String? ?? 'short';
    final name = [
      contactTypeName(messages, type),
      contact['value'] as String? ?? '',
    ].where((part) => part.isNotEmpty).join(' ');
    return Container(
      margin: const EdgeInsets.only(bottom: 12),
      padding: const EdgeInsets.all(12),
      decoration: BoxDecoration(
        color: context.colors.surfaceContainerLow,
        borderRadius: BorderRadius.circular(10),
        border: Border.all(
          color: isMarked
              ? context.colors.error
              : context.colors.outlineVariant,
          width: isMarked ? 2 : 1,
        ),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Row(
            children: [
              Expanded(
                child: contact['isHidden'] == true
                    ? Align(
                        alignment: AlignmentDirectional.centerStart,
                        child: Tag(messages.fieldsEntryCardHidden),
                      )
                    : const SizedBox.shrink(),
              ),
              NamedIconButton(
                icon: moreIcon(context),
                name: messages.tracksOptions(name),
                onPressed: onMore,
              ),
            ],
          ),
          PickerField(
            label: messages.fieldsPersonalType,
            value: contactTypeName(messages, type),
            onPressed: onType,
          ),
          CommitField(
            key: ValueKey(type),
            label: messages.fieldsPersonalValue,
            value: contact['value'] as String? ?? '',
            keyboardType: _keyboard(type),
            maxLength: maxContactLength,
            holdAs: holdAs,
            normalize: contactNeedsHttps(type)
                ? withScheme
                : (value) => value.trim(),
            check: (value) => !contactNeedsHttps(type) || isHttpsLink(value)
                ? null
                : messages.fieldsPersonalUrlError,
            onCommit: onValue,
          ),
          if (type == 'custom' ||
              display == 'label' ||
              contact['label'] != null)
            CommitField(
              label: messages.fieldsPersonalLabel,
              value: contact['label'] as String? ?? '',
              maxLength: maxContactLabelLength,
              holdAs: '$holdAs.label',
              onCommit: onLabel,
            ),
          if (type != 'location')
            PickerField(
              label: messages.fieldsPersonalShowAs,
              value: switch (display) {
                'full' => messages.fieldsPersonalFullAddress,
                'label' => messages.fieldsPersonalLabelDisplay,
                _ => messages.fieldsPersonalShortAddress,
              },
              hint: display == 'label'
                  ? messages.fieldsPersonalLabelHint
                  : null,
              onPressed: onDisplay,
            ),
        ],
      ),
    );
  }
}
