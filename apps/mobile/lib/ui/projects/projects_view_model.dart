import 'dart:async';

import '../../document/project.dart';
import '../../editing/resume_queue.dart';
import '../../repositories/outcome.dart';
import '../../repositories/project_repository.dart';
import '../core/view_model.dart';

class ProjectsViewModel extends ViewModel {
  ProjectsViewModel(this._projects) {
    watch(_projects);
    unawaited(refresh());
  }

  final ProjectRepository _projects;
  Failure? _failure;

  List<LibraryProject>? get projects => _projects.projects;

  Failure? get failure => _failure;

  Iterable<String> get unreadable => _projects.unreadable.ids;

  String? unreadableText(String projectId) =>
      _projects.unreadable.textOf(projectId);

  Future<void> dismissUnreadable(String projectId) =>
      _projects.dismissUnreadable(projectId);

  bool get isFull => (projects?.length ?? 0) >= maxProjects;

  SaveState saveStateOf(String projectId) =>
      _projects.queueOf(projectId)?.saveState ?? SaveState.saved;

  Future<void> refresh() async {
    final outcome = await _projects.load();
    if (isDisposed) return;
    _failure = switch (outcome) {
      Done() => null,
      Failed(:final failure) => failure,
    };
    changed();
  }
}
