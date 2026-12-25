import 'package:characters/characters.dart';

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

final RegExp _hidden = RegExp(
  r'[\p{Cc}\u00AD\u200B\u200C\u200E\u200F\u202A-\u202E\u2066-\u2069\uFEFF]',
  unicode: true,
);

final RegExp _emoji = RegExp(
  r'^(\p{Extended_Pictographic}|\p{Regional_Indicator}{2}$)',
  unicode: true,
);

int publicTitleLength(String value) => value.trim().characters.length;

PublicTitleProblem? publicTitleProblem(String value) {
  if (_hidden.hasMatch(value.trim())) {
    return PublicTitleProblem.invalidCharacters;
  }
  return publicTitleLength(value) > maxPublicTitleLength
      ? PublicTitleProblem.tooLong
      : null;
}

bool isPublicIcon(String value) {
  final icon = value.trim();
  return icon.isEmpty || icon.characters.length == 1 && _emoji.hasMatch(icon);
}
