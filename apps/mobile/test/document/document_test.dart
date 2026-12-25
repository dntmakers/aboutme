import 'dart:io';

import 'package:aboutme/document/difference.dart';
import 'package:aboutme/document/document_view.dart';
import 'package:aboutme/document/ids.dart';
import 'package:aboutme/document/json.dart';
import 'package:aboutme/document/photo_crop.dart';
import 'package:aboutme/document/project.dart';
import 'package:aboutme/document/project_additions.dart';
import 'package:aboutme/document/project_from_entry.dart';
import 'package:aboutme/document/public_page.dart';
import 'package:aboutme/document/resume.dart';
import 'package:aboutme/document/revision.dart';
import 'package:aboutme/document/rich_text.dart';
import 'package:flutter_test/flutter_test.dart';

import '../support/samples.dart';

void main() {
  group('the document', () {
    test('reads every valid fixture and keeps unknown fields', () {
      final files = Directory(fixtures).listSync().whereType<File>().where(
        (file) =>
            file.path.endsWith('.json') && !file.path.contains('invalid-'),
      );
      expect(files, isNotEmpty);
      for (final file in files) {
        final source = readJsonFile(file.path)..['later'] = {'kept': true};
        expect(jsonEquals(parseDocument(source), source), isTrue);
      }
    });

    test('refuses a later schema version', () {
      expect(
        () => parseDocument(minimalDocument()..['schemaVersion'] = 7),
        throwsA(isA<UnknownDocumentVersion>()),
      );
    });

    test('places sections by column', () {
      final sections = placedSections(fullDocument());
      expect(sections.map((section) => section.key).take(4), [
        'profile',
        'work',
        'education',
        'skill',
      ]);
    });
  });

  group('revisions', () {
    test('compare as numbers beyond a double', () {
      expect(compareRevision('9', '10'), -1);
      expect(compareRevision('9007199254740993', '9007199254740992'), 1);
      expect(parseRevisionTag(revisionTag('12')), '12');
    });

    test('refuse other shapes', () {
      for (final value in ['0', '01', '-1', '', '9223372036854775808', 4]) {
        expect(() => parseRevision(value), throwsA(isA<JsonShapeException>()));
      }
      expect(
        () => parseRevisionTag('W/"r1"'),
        throwsA(isA<JsonShapeException>()),
      );
    });

    test('new ids are version 4', () {
      final ids = {for (var index = 0; index < 50; index += 1) newUuid()};
      expect(ids, hasLength(50));
      expect(ids.every(isUuid), isTrue);
      expect(ids.every((id) => id[14] == '4'), isTrue);
    });
  });

  group('differences', () {
    test('mark the changed words on both sides', () {
      final difference = compareWords('Tôi viết Go mỗi ngày', 'Tôi viết Rust')!;
      expect(
        difference.current.where((part) => part.isMarked).map((p) => p.text),
        ['Go mỗi ngày'],
      );
      expect(
        difference.proposed.where((part) => part.isMarked).map((p) => p.text),
        ['Rust'],
      );
      expect(difference.added, 1);
      expect(difference.removed, 3);
      expect(
        difference.proposed.map((part) => part.text).join(),
        'Tôi viết Rust',
      );
    });

    test('leave long texts unmarked', () {
      expect(compareWords('từ ' * 500, 'chữ ' * 500), isNull);
    });

    test('count changed, added and removed rows', () {
      final rows = compareRows(['a', 'b', 'c'], ['a', 'x', 'c', 'd']);
      expect((rows.changed, rows.added, rows.removed), (1, 1, 0));
      expect(rows.markedRows, {1, 3});
      expect(rows.removedRows, isEmpty);
    });
  });

  group('the public page', () {
    test('counts characters as people do', () {
      expect(publicTitleLength('  Kỹ sư 👩‍💻 '), 7);
      expect(publicTitleProblem('a' * 70), isNull);
      expect(publicTitleProblem('a' * 71), PublicTitleProblem.tooLong);
      expect(
        publicTitleProblem('a\u202Eb'),
        PublicTitleProblem.invalidCharacters,
      );
    });

    test('takes one emoji or none', () {
      for (final icon in ['', '📄', '👩‍💻', '🇻🇳', ...suggestedIcons]) {
        expect(isPublicIcon(icon), isTrue, reason: icon);
      }
      for (final icon in ['a', '📄📄', 'ab', '1']) {
        expect(isPublicIcon(icon), isFalse, reason: icon);
      }
    });
  });

  group('projects', () {
    test('start from an entry without inventing text', () {
      final project = projectFromEntry(
        {
          'id': 'a',
          'title': 'Sổ tay',
          'subtitle': 'Người viết',
          'description': '<p>Dòng <strong>một</strong></p><p>Hai</p>',
          'link': 'https://github.com/example/so-tay',
        },
        lng: 'vi-VN',
        fallback: 'en',
      )!;
      expect(project['defaultLanguage'], 'vi');
      expect(project['repositoryUrl'], 'https://github.com/example/so-tay');
      expect(asJson(project['text'])['vi'], {
        'name': 'Sổ tay',
        'role': 'Người viết',
        'summary': 'Dòng một Hai',
      });
    });

    test('need a name', () {
      expect(
        projectFromEntry({'title': '  '}, lng: 'vi', fallback: 'vi'),
        isNull,
      );
    });

    test('turn a track note into safe paragraphs', () {
      const note = '\n\nMột <b>\nhai\n \n\nBa & "bốn"\n';
      final description = descriptionFromText(note);
      expect(
        description,
        '<p>Một &lt;b&gt;<br>hai</p><p>Ba &amp; &quot;bốn&quot;</p>',
      );
      expect(RichTextDocument.parse(description).isExact, isTrue);
      expect(descriptionFits('ă' * 8192), isTrue);
      expect(descriptionFits('ă' * 8193), isFalse);
    });

    test('offer only technologies they do not have', () {
      expect(
        missingTechnologies(LibraryProject(projectJson()), [
          'go',
          'SQL',
          'PostgreSQL',
        ]),
        ['SQL'],
      );
    });
  });

  group('the photo crop', () {
    test('starts square, nearer the top of a tall picture', () {
      final crop = PhotoCrop.initial(900, 1600);
      expect(crop.width * 900, closeTo(crop.height * 1600, 0.01));
      expect(crop.y, lessThan((1 - crop.height) / 2));
    });

    test('never leaves the picture', () {
      final crop = PhotoCrop.initial(900, 1600).withZoom(900, 1600, 9);
      expect(crop.zoom(900, 1600), closeTo(maxCropZoom, 0.001));
      final moved = crop.movedBy(5, -5);
      expect(moved.x + moved.width, lessThanOrEqualTo(1.000001));
      expect(moved.y, 0);
    });
  });
}
