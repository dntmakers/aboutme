import '../document/json.dart';
import '../document/rich_text.dart';
import '../editing/commands.dart';
import '../editing/intents.dart';
import '../editing/project_merge.dart';

String unsentText(String title, Iterable<EditCommand> commands) => [
  title,
  for (final command in commands) ..._linesOf(command.intent),
].where((line) => line.trim().isNotEmpty).join('\n\n');

String unsentProjectText(String title, Iterable<ProjectEdit> edits) => [
  title,
  for (final edit in edits) ..._texts(edit.value.value),
].where((line) => line.trim().isNotEmpty).join('\n\n');

List<String> _linesOf(EditIntent intent) => switch (intent) {
  MetadataField(:final value) => [value],
  PersonalField(:final value) => _texts(value.value),
  EntryFieldEdit(:final value) => _texts(value.value),
  EntryUpsert(:final entry) => _texts(withoutKey(entry, 'id')),
  SectionMetadata(:final field, :final value) =>
    field == 'displayName' ? [?value] : const [],
  _ => const [],
};

List<String> _texts(Object? value) => switch (value) {
  final String text => [readableText(text)],
  final Map<Object?, Object?> fields => [
    for (final MapEntry(:key, :value) in fields.entries)
      if (!const {'id', 'projectId', 'isHidden', 'type'}.contains(key))
        ..._texts(value),
  ],
  final List<Object?> items => [for (final item in items) ..._texts(item)],
  final int number => ['$number'],
  _ => const [],
};

String readableText(String value) =>
    value.startsWith('<') ? RichTextDocument.parse(value).plainText : value;
