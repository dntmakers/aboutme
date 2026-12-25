import 'package:aboutme/document/json.dart';

import 'fake_server.dart';
import 'samples.dart';

class FakeLibrary {
  FakeLibrary(this._server);

  final FakeServer _server;
  final Map<String, Json> projects = {};
  final Map<String, List<Json>> proposals = {};
  final Map<String, Json> tracks = {};
  bool needsReauth = false;
  int _created = 0;

  late final Map<String, Handler> handlers = {
    'listProjects': (_) => Reply.data({
      'projects': [
        for (final project in projects.values)
          {
            ...withoutKey(project, 'evidence'),
            'pendingProposalCount': proposals[project['id']]?.length ?? 0,
          },
      ],
    }),
    'createProject': (call) {
      _created += 1;
      final id = '31000000-0000-4000-8000-${'$_created'.padLeft(12, '0')}';
      final now = '2026-03-01T08:00:0${_created % 10}Z';
      final project = {
        ...call.body,
        'id': id,
        'slug': 'du-an-$_created',
        'revision': '1',
        'linkedResumeIds': <Object?>[],
        'createdAt': now,
        'updatedAt': now,
      };
      projects[id] = project;
      return Reply.data(copyOf(project), status: 201);
    },
    'getProject': (call) {
      final project = projects[call.id];
      return project == null
          ? Reply.error(404, 'project_not_found')
          : Reply.data(copyOf(project));
    },
    'replaceProject': (call) => _changeProject(call, (project) {
      if (call.body['slug'] == 'da-co-du-an') {
        return Reply.error(409, 'project_slug_taken');
      }
      if (needsReauth && call.body['slug'] != project['slug']) {
        return Reply.error(403, 'reauth_required');
      }
      _replace(project, call.body);
      return null;
    }),
    'deleteProject': (call) => _changeProject(call, (project) {
      if (needsReauth) return Reply.error(403, 'reauth_required');
      return _delete(project);
    }),
    'listProjectProposals': (call) {
      final project = projects[call.id];
      if (project == null) return Reply.error(404, 'project_not_found');
      return Reply.data({
        'revision': project['revision'],
        'current': _content(project),
        'publishedResumeIds': [
          for (final id in asList(project['linkedResumeIds']))
            if (_server.resumes.items[id]?['live'] == true) id,
        ],
        'proposals': proposals[call.id] ?? const <Json>[],
      });
    },
    'acceptProjectProposal': (call) => _changeProject(call, (project) {
      final proposal = _take(call);
      if (proposal == null) return Reply.error(409, 'proposal_changed');
      if (proposal['kind'] == 'delete') return _delete(project);
      _replace(project, asJson(proposal['proposed']));
      return null;
    }),
    'rejectProjectProposal': (call) => _take(call) == null
        ? Reply.error(409, 'proposal_changed')
        : const Reply(204),
    'listTrackEntries': _listTracks,
    'createTrackEntry': (call) {
      final id =
          '41000000-0000-4000-8000-${'${tracks.length}'.padLeft(12, '0')}';
      final entry = _track(call.body, id, 1);
      tracks[id] = entry;
      return Reply.data(copyOf(entry), status: 201);
    },
    'getTrackEntry': (call) {
      final entry = tracks[call.id];
      return entry == null
          ? Reply.error(404, 'track_entry_not_found')
          : Reply.data(copyOf(entry));
    },
    'replaceTrackEntry': (call) => _changeTrack(call, (entry) {
      final next = _track(
        call.body,
        call.id,
        int.parse(entry['revision']! as String) + 1,
      );
      tracks[call.id] = next;
      return Reply.data(copyOf(next));
    }),
    'deleteTrackEntry': (call) => _changeTrack(call, (_) {
      tracks.remove(call.id);
      return Reply.data({'id': call.id, 'deleted': true});
    }),
  };

  void noteLink(String projectId, String resumeId) {
    final linked = asList(projects[projectId]!['linkedResumeIds']);
    if (!linked.contains(resumeId)) {
      projects[projectId]!['linkedResumeIds'] = [...linked, resumeId];
    }
  }

  static const List<String> _contentKeys = [
    'slug',
    'dates',
    'repositoryUrl',
    'demoUrl',
    'technologies',
    'defaultLanguage',
    'text',
  ];

  static Json _content(Json project) => copyOf({
    for (final key in _contentKeys)
      if (project.containsKey(key)) key: project[key],
  });

  static void _replace(Json project, Json content) {
    _contentKeys.forEach(project.remove);
    project.addAll(copyOf(content));
  }

  Reply _delete(Json project) {
    projects.remove(project['id']);
    return Reply.data({
      'project': null,
      'id': project['id'],
      'deleted': true,
      'changedResumes': project['linkedResumeIds'],
    });
  }

  Reply _changeProject(Call call, Reply? Function(Json project) change) {
    final project = projects[call.id];
    if (project == null) return Reply.error(404, 'project_not_found');
    if ('${call.revision}' != project['revision']) {
      return Reply.error(
        412,
        'revision_mismatch',
        details: {'project': copyOf(project)},
      );
    }
    final answer = change(project);
    if (answer != null) return answer;
    project['revision'] = '${call.revision + 1}';
    return Reply.data({
      'project': copyOf(project),
      'changedResumes': project['linkedResumeIds'],
    });
  }

  Json? _take(Call call) {
    final waiting = proposals[call.id];
    final proposal = waiting
        ?.where((item) => item['id'] == call.path['proposalId'])
        .firstOrNull;
    if (proposal == null || proposal['sequence'] != call.body['sequence']) {
      return null;
    }
    waiting!.remove(proposal);
    return proposal;
  }

  Reply _listTracks(Call call) {
    final query = call.query;
    final search = query['q']?.toLowerCase();
    final found = [
      for (final entry in tracks.values)
        if ((search == null ||
                '${entry['title']} ${entry['body']}'.toLowerCase().contains(
                  search,
                )) &&
            (query['kind'] == null || entry['kind'] == query['kind']) &&
            (query['projectId'] == null ||
                entry['projectId'] == query['projectId']) &&
            (query['technology'] == null ||
                asList(entry['technologies']).contains(query['technology'])))
          entry,
    ]..sort((left, right) => '${right['date']}'.compareTo('${left['date']}'));
    final start = int.parse(query['cursor'] ?? '0');
    final limit = int.parse(query['limit'] ?? '50');
    final end = (start + limit).clamp(0, found.length);
    return Reply.data({
      'entries': [for (final entry in found.sublist(start, end)) copyOf(entry)],
      'nextCursor': end < found.length ? '$end' : null,
      'total': tracks.length,
      'technologies': {
        for (final entry in tracks.values) ...asList(entry['technologies']),
      }.toList(),
    });
  }

  static Json _track(Json content, String id, int revision) => {
    ...trackJson(id: id, revision: revision),
    'body': '',
    'technologies': <Object?>[],
    'links': <Object?>[],
    'projectId': null,
    ...content,
  };

  Reply _changeTrack(Call call, Reply Function(Json entry) change) {
    final entry = tracks[call.id];
    if (entry == null) return Reply.error(404, 'track_entry_not_found');
    if ('${call.revision}' != entry['revision']) {
      return Reply.error(
        412,
        'revision_mismatch',
        details: {'revision': entry['revision'], 'entry': copyOf(entry)},
      );
    }
    return change(entry);
  }
}
