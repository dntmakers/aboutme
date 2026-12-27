import 'package:aboutme/document/json.dart';
import 'package:aboutme/repositories/proposals.dart';
import 'package:aboutme/ui/proposals/part_forms.dart';
import 'package:flutter_test/flutter_test.dart';

import '../support/samples.dart';

bool _shows(
  String kind, {
  Object? current,
  Object? proposed,
  String type = 'work',
  String? field,
}) => canShowItem(
  ProposalItem.fromJson({
    'key': kind,
    'kind': kind,
    'target': {
      'section': {'key': type, 'sectionType': type, 'displayName': ''},
      'entry': {'id': 'e', 'label': ''},
      'field': ?field,
    },
    'current': current,
    'proposed': proposed,
  }),
);

void main() {
  final sections = asJson(fullDocument()['content']);

  for (final MapEntry(:key, :value) in sections.entries) {
    test('shows a new $key section and each of its entries', () {
      final section = {...asJson(value)}..remove('iconKey');
      final type = section['sectionType']! as String;
      expect(_shows('section', proposed: section), isTrue);
      for (final entry in asList(section['entries'])) {
        expect(_shows('entry', type: type, current: entry), isTrue);
      }
    });
  }

  test('refuses a section with another icon or an unknown field', () {
    final section = asJson(sections['work']);
    expect(
      _shows('section', proposed: {...section, 'iconKey': 'rocket'}),
      isFalse,
    );
    expect(_shows('section', proposed: {...section, 'color': 'red'}), isFalse);
    expect(_shows('section', current: {...section, 'color': 'red'}), isFalse);
  });

  test('refuses an entry or a contact row with an unknown field', () {
    final section = asJson(sections['work']);
    final entry = asJson(asList(section['entries']).first);
    final odd = {...entry, 'salary': '1'};
    expect(_shows('entry', proposed: odd), isFalse);
    expect(
      _shows(
        'section',
        proposed: {
          ...section,
          'entries': [entry, odd],
        },
      ),
      isFalse,
    );
    expect(_shows('entryField', field: 'salary', proposed: '1'), isFalse);
    expect(
      _shows(
        'details',
        proposed: [
          {'id': 'a', 'type': 'email', 'value': 'a@example.com', 'odd': 1},
        ],
      ),
      isFalse,
    );
  });

  test('refuses a style, a heading icon and a kind it does not know', () {
    for (final kind in ['customization', 'sectionIcon', 'somethingNew']) {
      expect(_shows(kind, proposed: 'x'), isFalse, reason: kind);
    }
  });

  test('refuses a value that does not have the type of its field', () {
    final section = asJson(sections['work']);
    final entry = asJson(asList(section['entries']).first);
    for (final odd in <Json>[
      {'jobTitle': 7},
      {'description': <Object?>[]},
      {'dates': 'soon'},
      {
        'dates': {'start': 2024},
      },
      {'isHidden': 'yes'},
    ]) {
      expect(_shows('entry', proposed: {...entry, ...odd}), isFalse);
      expect(
        _shows(
          'section',
          proposed: {
            ...section..remove('iconKey'),
            'entries': [
              {...entry, ...odd},
            ],
          },
        ),
        isFalse,
      );
      final field = odd.keys.single;
      expect(
        _shows('entryField', field: field, proposed: odd[field]),
        isFalse,
        reason: field,
      );
    }
    expect(_shows('section', proposed: {...section, 'entries': 1}), isFalse);
    expect(_shows('details', proposed: ['phone']), isFalse);
    expect(_shows('entryField', field: 'jobTitle'), isTrue);
  });
}
