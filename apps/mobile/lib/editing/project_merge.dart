import '../document/json.dart';
import 'intents.dart';

class ProjectEdit {
  const ProjectEdit({
    required this.path,
    required this.base,
    required this.value,
    required this.madeAt,
  });

  factory ProjectEdit.fromJson(Json value) => ProjectEdit(
    path: readStrings(value, 'path'),
    base: Presence.fromJson(value['base']),
    value: Presence.fromJson(value['value']),
    madeAt: readTime(value, 'madeAt'),
  );

  final List<String> path;
  final Presence base;
  final Presence value;
  final DateTime madeAt;

  String get key => path.join('.');

  ProjectEdit withBase(Presence next) =>
      ProjectEdit(path: path, base: next, value: value, madeAt: madeAt);

  Json toJson() => {
    'path': path,
    'base': base.toJson(),
    'value': value.toJson(),
    'madeAt': madeAt.toIso8601String(),
  };
}

class ProjectConflict {
  const ProjectConflict({required this.edit, required this.latest});

  final ProjectEdit edit;
  final Presence latest;

  String get key => edit.key;
}

Presence projectValue(Json content, List<String> path) {
  Object? current = content;
  for (final part in path) {
    if (current is! Map || !current.containsKey(part)) {
      return const Presence.absent();
    }
    current = current[part];
  }
  return Presence.of(current);
}

Json applyProjectEdit(Json content, ProjectEdit edit) =>
    _set(content, edit.path, edit.value);

Json applyProjectEdits(Json content, Iterable<ProjectEdit> edits) =>
    edits.fold(content, applyProjectEdit);

Json _set(Json value, List<String> path, Presence next) {
  final head = path.first;
  if (path.length == 1) {
    return next.present
        ? {...value, head: next.value}
        : withoutKey(value, head);
  }
  final child = value[head];
  if (child is! Map && !next.present) return value;
  return {
    ...value,
    head: _set(child is Map ? asJson(child) : const {}, path.sublist(1), next),
  };
}

class ProjectMerge {
  const ProjectMerge({required this.edits, required this.conflicts});

  final List<ProjectEdit> edits;
  final List<ProjectConflict> conflicts;
}

ProjectMerge mergeProject(Json winner, Iterable<ProjectEdit> edits) {
  final kept = <ProjectEdit>[];
  final conflicts = <ProjectConflict>[];
  for (final edit in edits) {
    final latest = projectValue(winner, edit.path);
    if (latest == edit.value) continue;
    kept.add(edit);
    if (latest != edit.base) {
      conflicts.add(ProjectConflict(edit: edit, latest: latest));
    }
  }
  return ProjectMerge(edits: kept, conflicts: conflicts);
}
