import 'package:characters/characters.dart';

import 'fields.dart';
import 'json.dart';
import 'project.dart';
import 'rich_text.dart';

const Set<String> _codeHosts = {
  'github.com',
  'gitlab.com',
  'bitbucket.org',
  'codeberg.org',
};

final RegExp _languageKey = RegExp(r'^[a-z]{2,8}$');
final RegExp _spaces = RegExp(r'\s+');

Json? projectFromEntry(
  Json entry, {
  required String lng,
  required String fallback,
}) {
  String text(String key) => (entry[key] as String? ?? '').trim();
  final name = text('title');
  final role = text('subtitle');
  if (name.isEmpty ||
      codePoints(name) > maxProjectNameLength ||
      codePoints(role) > maxProjectRoleLength) {
    return null;
  }
  final primary = lng.toLowerCase().split('-').first;
  final language = primary != 'und' && _languageKey.hasMatch(primary)
      ? primary
      : fallback;
  final summary = _cut(
    RichTextDocument.parse(text('description')).plainText
        .replaceAll(_spaces, ' ')
        .trim(),
    maxProjectSummaryLength,
  );
  final link = text('link');
  final host = isHttpsLink(link) ? Uri.tryParse(link)?.host : null;
  return {
    'defaultLanguage': language,
    'dates': ?entry['dates'],
    if (host != null)
      _codeHosts.contains(host) ? 'repositoryUrl' : 'demoUrl': link,
    'text': {
      language: {
        'name': name,
        if (role.isNotEmpty) 'role': role,
        if (summary.isNotEmpty) 'summary': summary,
      },
    },
  };
}

String _cut(String text, int limit) {
  if (codePoints(text) <= limit) return text;
  final kept = StringBuffer();
  var count = 0;
  for (final character in text.characters) {
    count += codePoints(character);
    if (count > limit) break;
    kept.write(character);
  }
  return kept.toString().trimRight();
}
