import 'dart:convert';

import 'json.dart';
import 'project.dart';

const int maxProjectDescriptionBytes = 16384;

const HtmlEscape _escape = HtmlEscape(HtmlEscapeMode.element);

final RegExp _edges = RegExp(r'^(?:[ \t]*\n)+|(?:\n[ \t]*)+$');
final RegExp _gap = RegExp(r'\n(?:[ \t]*\n)+');

String descriptionFromText(String text) => text
    .replaceAll(RegExp(r'\r\n?'), '\n')
    .replaceAll(_edges, '')
    .split(_gap)
    .where((paragraph) => paragraph.trim().isNotEmpty)
    .map((paragraph) {
      final lines = paragraph.split('\n').map(_escaped).join('<br>');
      return '<p>$lines</p>';
    })
    .join();

String _escaped(String line) =>
    _escape.convert(line).replaceAll('"', '&quot;').replaceAll("'", '&#39;');

bool descriptionFits(String description) =>
    utf8.encode(description).length <= maxProjectDescriptionBytes;

List<String> missingTechnologies(
  LibraryProject project,
  List<String> technologies,
) {
  final known = {for (final item in project.technologies) item.toLowerCase()};
  return [
    for (final item in technologies)
      if (!known.contains(item.toLowerCase())) item,
  ];
}

Json projectFromText({
  required String name,
  required String language,
  required List<String> technologies,
  required String text,
  required String repositoryUrl,
  required String demoUrl,
}) {
  final description = descriptionFromText(text);
  return {
    if (repositoryUrl.isNotEmpty) 'repositoryUrl': repositoryUrl,
    if (demoUrl.isNotEmpty) 'demoUrl': demoUrl,
    if (technologies.isNotEmpty) 'technologies': technologies,
    'defaultLanguage': language,
    'text': {
      language: {
        'name': name.trim(),
        if (description.isNotEmpty) 'description': description,
      },
    },
  };
}
