import 'package:characters/characters.dart';

import 'hidden_characters.dart';

const int maxPublicTitleLength = 70;

const List<String> suggestedIcons = [
  '📄',
  '💼',
  '🚀',
  '⭐',
  '🎓',
  '💻',
  '🌱',
  '✨',
];

enum PublicTitleProblem { tooLong, invalidCharacters }

// ignore: valid_regexps
final RegExp _picture = RegExp(r'^\p{Extended_Pictographic}', unicode: true);

final RegExp _flag = RegExp(r'^\p{Regional_Indicator}{2}$', unicode: true);

final RegExp _edgeSpace = RegExp(r'^\s+|\s+$');

String defaultPublicTitle(String fullName, String lng) {
  final word = lng.split('-').first.toLowerCase() == 'vi' ? 'CV' : 'Resume';
  final name = fullName.replaceAll(_edgeSpace, '');
  return name.isEmpty ? word : '$name — $word';
}

int publicTitleLength(String value) => value.trim().characters.length;

PublicTitleProblem? publicTitleProblem(String value) {
  if (hasHiddenCharacters(value.trim())) {
    return PublicTitleProblem.invalidCharacters;
  }
  return publicTitleLength(value) > maxPublicTitleLength
      ? PublicTitleProblem.tooLong
      : null;
}

bool isPublicIcon(String value) {
  final icon = value.trim();
  return icon.isEmpty ||
      icon.characters.length == 1 &&
          (_picture.hasMatch(icon) || _flag.hasMatch(icon));
}
