import '../../../l10n/generated/messages.dart';

String publishIssueText(Messages messages, String code) => switch (code) {
  'required_for_live' => messages.publishIssueRequiredForLive,
  'requires_live' => messages.publishIssueRequiresLive,
  'requires_open_view' => messages.publishShowcaseIssueOpenView,
  'invalid_format' => messages.publishIssueInvalidFormat,
  'reserved' => messages.publishIssueReserved,
  'required' => messages.publishIssueRequired,
  'visible_entry_required' => messages.publishIssueVisibleEntryRequired,
  _ => messages.publishInvalid,
};
