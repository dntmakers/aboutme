enum FieldKind { text, link, richText, dateRange, yearMonth, level }

class EntryField {
  const EntryField(this.path, this.kind, {this.maxLength = 0});

  final String path;
  final FieldKind kind;
  final int maxLength;
}

const List<String> sectionTypes = [
  'profile',
  'work',
  'education',
  'skill',
  'language',
  'certificate',
  'project',
  'custom',
];

const int maxSections = 24;
const int maxEntries = 64;
const int maxContacts = 16;
const int maxNameLength = 160;
const int maxTitleLength = 160;
const int maxSectionNameLength = 80;
const int maxContactLength = 256;
const int maxContactLabelLength = 40;
const int maxLinkLength = 2048;
const int maxRichTextBytes = 16384;
const int maxLevel = 5;

const EntryField _description = EntryField('description', FieldKind.richText);
const EntryField _dates = EntryField('dates', FieldKind.dateRange);
const EntryField _city = EntryField('city', FieldKind.text, maxLength: 120);
const EntryField _country = EntryField(
  'country',
  FieldKind.text,
  maxLength: 120,
);
const EntryField _title = EntryField('title', FieldKind.text, maxLength: 160);
const EntryField _subtitle = EntryField(
  'subtitle',
  FieldKind.text,
  maxLength: 160,
);
const EntryField _titleLink = EntryField(
  'titleLink',
  FieldKind.link,
  maxLength: maxLinkLength,
);
const EntryField _name = EntryField('name', FieldKind.text, maxLength: 120);
const EntryField _level = EntryField('level', FieldKind.level);

const Map<String, List<EntryField>> entryFields = {
  'profile': [EntryField('text', FieldKind.richText)],
  'work': [
    EntryField('jobTitle', FieldKind.text, maxLength: 160),
    EntryField('employer', FieldKind.text, maxLength: 160),
    EntryField('employerLink', FieldKind.link, maxLength: maxLinkLength),
    _city,
    _country,
    _dates,
    _description,
  ],
  'education': [
    EntryField('degree', FieldKind.text, maxLength: 160),
    EntryField('school', FieldKind.text, maxLength: 160),
    EntryField('schoolLink', FieldKind.link, maxLength: maxLinkLength),
    _city,
    _country,
    _dates,
    _description,
  ],
  'skill': [_name, _level, EntryField('infoHtml', FieldKind.richText)],
  'language': [_name, _level],
  'certificate': [
    _title,
    _titleLink,
    EntryField('issuer', FieldKind.text, maxLength: 160),
    EntryField('date', FieldKind.yearMonth),
    _description,
  ],
  'project': [
    _title,
    _subtitle,
    EntryField('link', FieldKind.link, maxLength: maxLinkLength),
    _dates,
    _description,
  ],
  'custom': [_title, _titleLink, _subtitle, _city, _dates, _description],
};

const List<String> contactTypes = [
  'email',
  'phone',
  'location',
  'website',
  'linkedin',
  'github',
  'twitter',
  'custom',
];

const Set<String> _linkContacts = {'website', 'linkedin', 'github', 'twitter'};

const Map<String, ({String key, String icon})> _builtInSections = {
  'profile': (key: 'profile', icon: 'user'),
  'work': (key: 'work', icon: 'briefcase'),
  'education': (key: 'education', icon: 'graduation-cap'),
  'skill': (key: 'skill', icon: 'code'),
  'language': (key: 'language', icon: 'languages'),
  'certificate': (key: 'certificate', icon: 'award'),
  'project': (key: 'project', icon: 'folder'),
};

String? builtInSectionKey(String type) => _builtInSections[type]?.key;

String? builtInSectionIcon(String type) => _builtInSections[type]?.icon;

bool contactNeedsHttps(String type) => _linkContacts.contains(type);

final RegExp _link = RegExp(r'^(https://|mailto:|tel:)');

bool isDraftLink(String value) =>
    value.isEmpty ||
    (_link.hasMatch(value) &&
        value.length <= maxLinkLength &&
        !value.contains(RegExp(r'\s')) &&
        Uri.tryParse(value) != null &&
        (!value.startsWith('https://') || Uri.parse(value).host.isNotEmpty));

bool isHttpsLink(String value) =>
    value.isEmpty || (value.startsWith('https://') && isDraftLink(value));

final RegExp _bareAddress = RegExp(r'^[^\s/:@]+\.[^\s/:@]+(:\d+)?(/\S*)?$');

String withScheme(String value) {
  final text = value.trim();
  return _bareAddress.hasMatch(text) ? 'https://$text' : text;
}

final RegExp _languageTag = RegExp(r'^[A-Za-z]{2,8}(-[A-Za-z0-9]{1,8})*$');

bool isLanguageTag(String value) =>
    value.length <= 35 && _languageTag.hasMatch(value);

int codePoints(String value) => value.runes.length;
