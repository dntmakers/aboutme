import '../../l10n/generated/messages.dart';
import '../../repositories/track.dart';

String trackKindLabel(Messages messages, TrackKind kind) => switch (kind) {
  TrackKind.learning => messages.tracksKindLearning,
  TrackKind.work => messages.tracksKindWork,
  TrackKind.project => messages.tracksKindProject,
  TrackKind.achievement => messages.tracksKindAchievement,
  TrackKind.note => messages.tracksKindNote,
};

String trackLinkText(TrackLink link) =>
    link.label.isEmpty ? Uri.parse(link.url).host : link.label;
