import 'package:material_ui/material_ui.dart';

import '../../../document/json.dart';
import '../../../l10n/generated/messages.dart';
import '../../core/chips.dart';
import '../../core/colors.dart';
import '../../core/formats.dart';
import '../../core/marked_values.dart';
import '../../core/page.dart';
import '../../core/rich_text_view.dart';
import '../../core/value_compare.dart';
import '../../history/widgets/document_outline.dart';
import '../../proposals/widgets/change_part.dart';
import '../../resume/field_labels.dart';
import '../project_conflict_screen.dart';

const List<String> _textFields = [
  'name',
  'role',
  'summary',
  'outcome',
  'description',
];

class ProjectChange {
  const ProjectChange(this.heading, this.body);

  final String heading;
  final Widget body;
}

List<ProjectChange> projectChanges(
  Formats formats,
  Json current,
  Json proposed, {
  bool isProposedOnly = false,
}) => _Comparison(formats, current, proposed, isProposedOnly).changes;

class _Comparison {
  _Comparison(this.formats, this.current, this.proposed, this.isProposedOnly)
    : before = asJson(current['text']),
      after = asJson(proposed['text']);

  final Formats formats;
  final Json current;
  final Json proposed;
  final bool isProposedOnly;
  final Json before;
  final Json after;

  Messages get messages => formats.messages;

  List<ProjectChange> get changes {
    final languages = {...before.keys, ...after.keys};
    return [
      for (final language in languages)
        if (after.containsKey(language) && before.containsKey(language))
          ..._fields(language, languages.length > 1),
      ?_plain(
        messages.fieldsDatesDateRange,
        dateRangeText(formats, current['dates']),
        dateRangeText(formats, proposed['dates']),
      ),
      ?_plain(
        messages.projectsRepositoryUrl,
        _string(current['repositoryUrl']),
        _string(proposed['repositoryUrl']),
      ),
      ?_plain(
        messages.projectsDemoUrl,
        _string(current['demoUrl']),
        _string(proposed['demoUrl']),
      ),
      ?_technologies(),
      for (final language in languages)
        if (!before.containsKey(language))
          ProjectChange(
            messages.projectProposalsLanguageAdded(
              formats.languageName(language),
            ),
            _LanguageText(text: asJson(after[language]), language: language),
          )
        else if (!after.containsKey(language))
          ProjectChange(
            messages.projectProposalsLanguageRemoved(
              formats.languageName(language),
            ),
            const SizedBox.shrink(),
          ),
      ?_plain(
        messages.projectProposalsDefaultLanguage,
        formats.languageName(_string(current['defaultLanguage'])),
        formats.languageName(_string(proposed['defaultLanguage'])),
      ),
      ?_plain(
        messages.projectsAddressLabel,
        _string(current['slug']),
        _string(proposed['slug']),
      ),
    ];
  }

  static String _string(Object? value) => value is String ? value : '';

  Iterable<ProjectChange> _fields(String language, bool isNamed) sync* {
    final from = asJson(before[language]);
    final to = asJson(after[language]);
    final locale = Locale(language);
    for (final field in _textFields) {
      final old = _string(from[field]);
      final next = _string(to[field]);
      if (old == next) continue;
      final label = projectTextLabel(messages, field);
      yield ProjectChange(
        isNamed ? '${formats.languageName(language)} · $label' : label,
        field == 'description'
            ? isProposedOnly
                  ? RichTextView(next, locale: locale, showsAddresses: true)
                  : RichCompare(current: old, proposed: next, locale: locale)
            : isProposedOnly
            ? _Value(next)
            : WordCompare(current: old, proposed: next, locale: locale),
      );
    }
  }

  ProjectChange? _plain(String heading, String from, String to) {
    if (from == to) return null;
    return ProjectChange(
      heading,
      isProposedOnly
          ? _Value(to)
          : ShortRow(
              current: from.isEmpty ? messages.proposalsEmpty : from,
              proposed: to.isEmpty ? messages.proposalsEmpty : to,
            ),
    );
  }

  ProjectChange? _technologies() {
    List<String> names(Json content) => content['technologies'] == null
        ? const []
        : readStrings(content, 'technologies');
    final from = names(current);
    final to = names(proposed);
    if (from.join('\n') == to.join('\n')) return null;
    return ProjectChange(
      messages.projectsTechnologies,
      isProposedOnly
          ? _TagList(to)
          : MarkedPair(
              current: _TagList(
                from,
                marked: {...from}.difference({...to}),
                isRemoved: true,
              ),
              proposed: _TagList(to, marked: {...to}.difference({...from})),
            ),
    );
  }
}

class ProjectChangeParts extends StatelessWidget {
  const ProjectChangeParts(this.changes, {super.key});

  final List<ProjectChange> changes;

  @override
  Widget build(BuildContext context) => Column(
    crossAxisAlignment: CrossAxisAlignment.stretch,
    children: [
      for (final change in changes) ...[
        PartHeading(change.heading),
        change.body,
      ],
    ],
  );
}

class _Value extends StatelessWidget {
  const _Value(this.text);

  final String text;

  @override
  Widget build(BuildContext context) => text.isEmpty
      ? MutedText(
          Messages.of(context).proposalsEmpty,
          style: context.text.bodyLarge,
        )
      : Text(text, style: context.text.bodyLarge);
}

class _TagList extends StatelessWidget {
  const _TagList(this.names, {this.marked = const {}, this.isRemoved = false});

  final List<String> names;
  final Set<String> marked;
  final bool isRemoved;

  @override
  Widget build(BuildContext context) {
    if (names.isEmpty) return const _Value('');
    return Wrap(
      spacing: 6,
      runSpacing: 6,
      children: [
        for (final name in names)
          if (!marked.contains(name))
            Tag(name)
          else if (isRemoved)
            Text(
              name,
              style: context.text.bodyMedium?.copyWith(
                decoration: TextDecoration.lineThrough,
              ),
            )
          else
            MarkedRow(mark: BlockMark.changed, child: Text(name)),
      ],
    );
  }
}

class _LanguageText extends StatelessWidget {
  const _LanguageText({required this.text, required this.language});

  final Json text;
  final String language;

  @override
  Widget build(BuildContext context) {
    final messages = Messages.of(context);
    final locale = Locale(language);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        for (final field in _textFields)
          if (text[field] case final String value when value.isNotEmpty)
            field == 'description'
                ? LabelledValue(
                    label: projectTextLabel(messages, field),
                    richText: value,
                    locale: locale,
                  )
                : LabelledValue(
                    label: projectTextLabel(messages, field),
                    value: value,
                    locale: locale,
                  ),
      ],
    );
  }
}
