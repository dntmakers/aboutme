import 'dart:convert';

import 'package:aboutme/document/json.dart';

import 'fake_server.dart';
import 'samples.dart';

class FakeResumes {
  FakeResumes(this._server);

  final FakeServer _server;
  final Map<String, Json> items = {};
  final Map<String, List<Json>> checkpoints = {};
  final Map<String, List<Json>> proposals = {};
  int _created = 0;

  late final Map<String, Handler> handlers = {
    'listResumes': (_) => Reply.data([
      for (final resume in items.values) withoutKey(resume, 'document'),
    ]),
    'createResume': _create,
    'getResume': _read,
    'updateResumeMetadata': (call) =>
        _change(call, (resume) => resume.addAll(call.body)),
    'deleteResume': (call) {
      if (!items.containsKey(call.id)) return _missing;
      items.remove(call.id);
      return const Reply(204);
    },
    'publishResume': _publish,
    'upsertResumeEntry': (call) => _change(call, (resume) {
      final entries = _entries(resume, call.path['sectionKey']!);
      final entry = asJson(call.body['entry']);
      final at = entries.indexWhere((item) => _idOf(item) == entry['id']);
      if (at < 0) {
        entries.add(entry);
      } else {
        entries[at] = entry;
      }
    }),
    'deleteResumeEntry': (call) => _change(
      call,
      (resume) => _entries(
        resume,
        call.path['sectionKey']!,
      ).removeWhere((item) => _idOf(item) == call.path['entryId']),
      isChild: true,
    ),
    'updateResumeSection': (call) => _change(call, (resume) {
      final section = _section(resume, call.path['sectionKey']!);
      for (final MapEntry(:key, :value) in call.body.entries) {
        if (key == 'entryOrder') {
          final entries = asList(section['entries']);
          section['entries'] = [
            for (final id in asList(value))
              entries.firstWhere((item) => _idOf(item) == id),
          ];
        } else if (value == null) {
          section.remove(key);
        } else {
          section[key] = value;
        }
      }
    }),
    'updateResumeStructure': (call) => _change(call, (resume) {
      for (final command in asList(call.body['commands'])) {
        _restructure(resume, asJson(command));
      }
    }),
    'updateResumePersonalDetails': (call) => _change(call, (resume) {
      final document = asJson(resume['document']);
      final photo = asJson(document['personalDetails'])['photo'];
      document['personalDetails'] = {...call.body, 'photo': ?photo};
    }),
    'updateResumePhotoCrop': (call) => _change(call, (resume) {
      final personal = asJson(asJson(resume['document'])['personalDetails']);
      final photo = asJson(personal['photo']);
      final crop = call.body['crop'];
      if (crop == null) {
        photo.remove('crop');
      } else {
        photo['crop'] = crop;
      }
    }),
    'uploadResumePhoto': (call) => _change(call, (resume) {
      asJson(asJson(resume['document'])['personalDetails'])['photo'] = {
        'key': 'photo-${resume['revision']}',
      };
    }),
    'deleteResumePhoto': (call) => _change(
      call,
      (resume) =>
          asJson(asJson(resume['document'])['personalDetails']).remove('photo'),
      isChild: true,
    ),
    'getResumePhoto': (_) => Reply(200, bytes: tinyPng),
    'downloadResumePDF': (call) => Reply(
      200,
      bytes: utf8.encode('%PDF-1.7 ${items[call.id]!['revision']}'),
      headers: const {
        'content-type': 'application/pdf',
        'content-disposition':
            "attachment; filename=\"CV.pdf\"; filename*=UTF-8''"
            'CV%20Minh%20Ch%C3%A2u.pdf',
      },
    ),
    'linkResumeProject': _link,
    'refreshResumeProjectEntry': (call) => _change(call, (_) {}),
    'listResumeCheckpoints': (call) => Reply.data([
      for (final item in checkpoints[call.id] ?? const <Json>[])
        withoutKey(
          withoutKey(withoutKey(item, 'document'), 'lng'),
          'schemaVersion',
        ),
    ]),
    'getResumeCheckpoint': (call) {
      final found = _checkpoint(call);
      return found == null
          ? Reply.error(404, 'checkpoint_not_found')
          : Reply.data(found);
    },
    'restoreResumeCheckpoint': (call) {
      final found = _checkpoint(call);
      if (found == null) return Reply.error(404, 'checkpoint_not_found');
      return _change(call, (resume) {
        checkpoints[call.id]!.insert(0, {
          ...checkpoint(document: copyOf(asJson(resume['document']))),
          'id':
              '80000000-0000-4000-8000-9${resume['revision'].toString().padLeft(11, '0')}',
          'cause': 'restore',
          'title': resume['title'],
        });
        resume['document'] = copyOf(asJson(found['document']));
        resume['title'] = found['title'];
      });
    },
    'deleteResumeCheckpoint': (call) {
      checkpoints[call.id]?.removeWhere(
        (item) => item['id'] == call.path['checkpointId'],
      );
      return const Reply(204);
    },
    'clearResumeCheckpoints': (call) {
      checkpoints.remove(call.id);
      return const Reply(204);
    },
    'getResumeViewCounts': (call) => Reply.data({
      for (final name in ['id', 'title', 'slug', 'live'])
        name: items[call.id]![name],
      'today': '2026-03-01',
      'days': [
        {
          'date': '2026-03-01',
          'real': 7,
          'bot': 2,
          'datacenter': 1,
          'anomaly': 0,
          'invalid': 0,
          'crawler': 0,
        },
      ],
      'months': [
        {'month': '2026-02', 'real': 40, 'filtered': 12},
      ],
      'previews': [
        {'platform': 'zalo', 'fetches': 3},
      ],
    }),
    'listResumeProposals': (call) => Reply.data({
      'revision': items[call.id]!['revision'],
      'proposals': proposals[call.id] ?? const <Json>[],
    }),
    'acceptResumeProposal': (call) => _decide(call, (item) {
      final document = asJson(items[call.id]!['document']);
      if (item['kind'] == 'headline') {
        asJson(document['personalDetails'])['headline'] = item['proposed'];
      }
    }, isAccepted: true),
    'rejectResumeProposal': (call) => _decide(call, (_) {}, isAccepted: false),
  };

  Reply get _missing => Reply.error(404, 'resume_not_found');

  void add(Json resume) => items[resume['id']! as String] = copyOf(resume);

  void editElsewhere(String id, void Function(Json document) change) {
    final resume = items[id]!;
    change(asJson(resume['document']));
    _bump(resume);
  }

  Reply _full(Json resume, {int status = 200}) => Reply.data(
    copyOf(resume),
    status: status,
    revision: resume['revision']! as String,
  );

  Reply _create(Call call) {
    _created += 1;
    final id = '21000000-0000-4000-8000-${'$_created'.padLeft(12, '0')}';
    final resume = resumeJson(
      id: id,
      title: call.body['title']! as String,
      lng: call.body['lng'] as String? ?? 'vi',
      live: false,
      slug: null,
      revision: 1,
      document: minimalDocument(),
    );
    items[id] = resume;
    return _full(resume, status: 201);
  }

  Reply _read(Call call) {
    final resume = items[call.id];
    if (resume == null) return _missing;
    if (call.headers['if-none-match'] == '"r${resume['revision']}"') {
      return const Reply(304);
    }
    return _full(resume);
  }

  Reply _publish(Call call) {
    final slug = call.body['slug'];
    if (slug == 'da-co-nguoi') return Reply.error(409, 'slug_taken');
    return _change(call, (resume) {
      resume.addAll({
        for (final MapEntry(:key, :value) in call.body.entries)
          if (key != 'showcaseEnabled' && key != 'showcaseRole') key: value,
      });
    });
  }

  Reply _link(Call call) {
    final projectId = call.body['projectId']! as String;
    final project = _server.library.projects[projectId];
    if (project == null) return Reply.error(404, 'project_not_found');
    return _change(call, (resume) {
      final document = asJson(resume['document']);
      final content = asJson(document['content']);
      final section = asJson(
        content.putIfAbsent(
          'project',
          () => <String, Object?>{
            'sectionType': 'project',
            'entries': <Object?>[],
          },
        ),
      );
      final entries = asList(section['entries']);
      final entryId = call.body['entryId'];
      if (entryId == null) {
        entries.add({
          'id':
              '60000000-0000-4000-8000-${'${entries.length}'.padLeft(12, '0')}',
          'title': 'Dự án',
          'projectId': projectId,
        });
      } else {
        asJson(
          entries.firstWhere((item) => _idOf(item) == entryId),
        )['projectId'] = projectId;
      }
      _server.library.noteLink(projectId, call.id);
    });
  }

  Reply _change(
    Call call,
    void Function(Json resume) change, {
    bool isChild = false,
  }) {
    final resume = items[call.id];
    if (resume == null) return _missing;
    if ('${call.revision}' != resume['revision']) {
      return Reply.error(
        412,
        'revision_mismatch',
        details: copyOf({
          'document': resume['document'],
          'revision': resume['revision'],
        }),
      );
    }
    change(resume);
    _bump(resume);
    return isChild
        ? Reply(204, headers: {'etag': '"r${resume['revision']}"'})
        : _full(resume);
  }

  void _bump(Json resume) {
    final next = int.parse(resume['revision']! as String) + 1;
    resume['revision'] = '$next';
    _server.noteChange(resume['id']! as String, next);
  }

  Reply _decide(
    Call call,
    void Function(Json item) apply, {
    required bool isAccepted,
  }) {
    final waiting = proposals[call.id] ?? const <Json>[];
    final proposal = waiting
        .where((item) => item['id'] == call.path['proposalId'])
        .firstOrNull;
    if (proposal == null) return Reply.error(404, 'proposal_not_found');
    final changes = asList(proposal['changes']).cast<Json>();
    for (final sent in asList(call.body['changes'])) {
      final known = changes
          .where((item) => item['id'] == asJson(sent)['id'])
          .firstOrNull;
      if (known == null) return Reply.error(404, 'proposal_not_found');
      if (known['sequence'] != asJson(sent)['sequence']) {
        return Reply.error(409, 'proposal_changed');
      }
    }
    void finish() {
      for (final sent in asList(call.body['changes'])) {
        final known = changes.firstWhere(
          (item) => item['id'] == asJson(sent)['id'],
        );
        for (final item in asList(known['items'])) {
          apply(asJson(item));
        }
        changes.remove(known);
      }
      proposal['changes'] = changes;
      if (changes.isEmpty) waiting.remove(proposal);
      items[call.id]!['pendingChangeCount'] = [
        for (final item in waiting) ...asList(item['changes']),
      ].length;
    }

    if (isAccepted) return _change(call, (_) => finish());
    finish();
    return const Reply(204);
  }

  Json? _checkpoint(Call call) => checkpoints[call.id]
      ?.where((item) => item['id'] == call.path['checkpointId'])
      .firstOrNull;

  static Object? _idOf(Object? item) => asJson(item)['id'];

  static Json _section(Json resume, String key) =>
      asJson(asJson(asJson(resume['document'])['content'])[key]);

  static List<Object?> _entries(Json resume, String key) =>
      asList(_section(resume, key)['entries']);

  static void _restructure(Json resume, Json command) {
    final document = asJson(resume['document']);
    final content = asJson(document['content']);
    final layout = asJson(asJson(document['customization'])['layout']);
    final placement = asJson(layout['sections']);
    final key = command['key'];
    void remove() {
      for (final column in const ['main', 'sidebar']) {
        placement[column] = [
          for (final item in asList(placement[column]))
            if (item != key) item,
        ];
      }
    }

    void insert() {
      final column = command['column']! as String;
      final keys = [...asList(placement[column])];
      final index = (command['index']! as int).clamp(0, keys.length);
      placement[column] = keys..insert(index, key);
    }

    switch (command['op']) {
      case 'createSection':
        content[key! as String] = <String, Object?>{
          'sectionType': command['sectionType'],
          'entries': <Object?>[],
          'displayName': ?command['displayName'],
          'iconKey': ?command['iconKey'],
        };
        insert();
      case 'deleteSection':
        content.remove(key);
        remove();
      case 'moveSection':
        remove();
        insert();
      case 'reorderColumn':
        placement[command['column']! as String] = command['keys'];
    }
  }
}

final List<int> tinyPng = base64Decode(
  'iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNk+M9QDwADhgGA'
  'WjR9awAAAABJRU5ErkJggg==',
);
