final RegExp _hidden = RegExp(
  r'[\p{Cc}\u00AD\u200B\u200C\u200E\u200F\u202A-\u202E\u2066-\u2069\uFEFF]',
  unicode: true,
);

bool hasHiddenCharacters(String value) => _hidden.hasMatch(value);

String withoutHiddenCharacters(String value) => value.replaceAll(_hidden, '');
