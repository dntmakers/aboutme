import 'dart:async';
import 'dart:math' as math;

import 'package:material_ui/material_ui.dart';
import 'package:provider/provider.dart';

import '../../l10n/generated/messages.dart';
import '../../repositories/outcome.dart';
import '../../repositories/views_repository.dart';
import '../core/colors.dart';
import '../core/failure_text.dart';
import '../core/formats.dart';
import '../core/notices.dart';
import '../core/page.dart';
import '../core/view_model.dart';
import '../resume/resume_view_model.dart';

class ViewsViewModel extends ViewModel {
  ViewsViewModel(this._views, this._resumeId) {
    unawaited(load());
  }

  final ViewsRepository _views;
  final String _resumeId;

  ViewCounts? _counts;
  Failure? _failure;

  ViewCounts? get counts => _counts;

  Failure? get failure => _failure;

  Future<void> load() async {
    _failure = null;
    changed();
    final outcome = await _views.read(_resumeId);
    if (isDisposed) return;
    switch (outcome) {
      case Done(:final value):
        _counts = value;
      case Failed(:final failure):
        _failure = failure;
    }
    changed();
  }
}

class ViewsScreen extends StatelessWidget {
  const ViewsScreen({super.key});

  @override
  Widget build(BuildContext context) => ChangeNotifierProvider(
    create: (context) => ViewsViewModel(
      context.read<ViewsRepository>(),
      context.read<ResumeViewModel>().resumeId,
    ),
    child: const _Views(),
  );
}

class _Views extends StatelessWidget {
  const _Views();

  @override
  Widget build(BuildContext context) {
    final messages = Messages.of(context);
    final model = context.watch<ViewsViewModel>();
    final counts = model.counts;
    final failure = model.failure;
    return AppPage(
      title: messages.shellViews,
      onRefresh: model.load,
      children: [
        if (counts != null)
          _Counts(counts: counts)
        else if (failure == null)
          SkeletonList(count: 3, height: 96, label: messages.viewsLoading)
        else if (failure.kind == FailureKind.notFound)
          ErrorState(
            title: messages.viewsNotFoundTitle,
            message: messages.viewsNotFoundDescription,
          )
        else
          ErrorState(
            message: failureText(
              messages,
              failure,
              fallback: messages.viewsUnavailable,
            ),
            action: messages.commonTryAgain,
            onAction: () => unawaited(model.load()),
          ),
      ],
    );
  }
}

class _Counts extends StatelessWidget {
  const _Counts({required this.counts});

  final ViewCounts counts;

  @override
  Widget build(BuildContext context) {
    final messages = Messages.of(context);
    final formats = Formats.of(context);
    final real = counts.days.fold(0, (sum, day) => sum + day.real);
    int filtered(int Function(ViewDay day) of) =>
        counts.days.fold(0, (sum, day) => sum + of(day));
    final reasons = [
      (messages.viewsFilteredLabelsBot, filtered((day) => day.bot)),
      (
        messages.viewsFilteredLabelsDatacenter,
        filtered((day) => day.datacenter),
      ),
      (messages.viewsFilteredLabelsAnomaly, filtered((day) => day.anomaly)),
      (messages.viewsFilteredLabelsInvalid, filtered((day) => day.invalid)),
      (messages.viewsFilteredLabelsCrawler, filtered((day) => day.crawler)),
    ];
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        if (!counts.live && real == 0) ...[
          MutedText(messages.viewsEmptyDescription),
          const SizedBox(height: 16),
        ],
        MergeSemantics(
          child: Wrap(
            crossAxisAlignment: WrapCrossAlignment.end,
            spacing: 8,
            children: [
              Text(formats.number(real), style: context.text.displaySmall),
              Padding(
                padding: const EdgeInsets.only(bottom: 6),
                child: Text(
                  messages.viewsHeadlineRest(
                    real,
                    filtered((day) => day.filtered),
                  ),
                  style: context.text.bodyLarge,
                ),
              ),
            ],
          ),
        ),
        MutedText(messages.viewsDefinition),
        GroupTitle(messages.viewsChartHeading),
        if (real == 0)
          MutedText(messages.viewsChartEmpty)
        else
          DailyChart(days: counts.days),
        if (counts.months.isNotEmpty) ...[
          GroupTitle(messages.viewsMonthlyHeading),
          for (final month in counts.months)
            _Line(
              label: formats.month(month.month),
              value: messages.viewsRealCount(month.real),
            ),
        ],
        GroupTitle(messages.viewsFilteredHeading),
        for (final (label, count) in reasons)
          _Line(label: label, value: formats.number(count)),
        if (counts.previews.isNotEmpty) ...[
          GroupTitle(messages.viewsPreviewsHeading),
          for (final preview in counts.previews)
            Padding(
              padding: const EdgeInsets.symmetric(vertical: 6),
              child: Text(
                messages.viewsPreviewLine(
                  preview.platform,
                  formats.number(preview.fetches),
                ),
                style: context.text.bodyLarge,
              ),
            ),
          MutedText(messages.viewsPreviewsNote),
        ],
        const SizedBox(height: 24),
        MutedText(messages.viewsHonestLimit),
      ],
    );
  }
}

class _Line extends StatelessWidget {
  const _Line({required this.label, required this.value});

  final String label;
  final String value;

  @override
  Widget build(BuildContext context) => MergeSemantics(
    child: Padding(
      padding: const EdgeInsets.symmetric(vertical: 6),
      child: Row(
        children: [
          Expanded(child: Text(label, style: context.text.bodyLarge)),
          const SizedBox(width: 12),
          Text(value, style: context.text.bodyLarge),
        ],
      ),
    ),
  );
}

class DailyChart extends StatelessWidget {
  const DailyChart({required this.days, super.key});

  final List<ViewDay> days;

  @override
  Widget build(BuildContext context) {
    final messages = Messages.of(context);
    final formats = Formats.of(context);
    final highest = days.fold(1, (most, day) => math.max(most, day.real));
    return Semantics(
      label: messages.viewsChartCaption,
      container: true,
      explicitChildNodes: true,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          MutedText(formats.number(highest)),
          SizedBox(
            height: 120,
            child: Row(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                for (final day in days)
                  Expanded(
                    child: Semantics(
                      container: true,
                      label: messages.viewsChartDay(
                        formats.day(day.date),
                        day.real,
                      ),
                      child: Align(
                        alignment: Alignment.bottomCenter,
                        child: FractionallySizedBox(
                          heightFactor: day.real / highest,
                          widthFactor: 0.7,
                          child: ColoredBox(color: context.brand.chartBar),
                        ),
                      ),
                    ),
                  ),
              ],
            ),
          ),
          const Divider(height: 1),
          if (days.isNotEmpty)
            Row(
              mainAxisAlignment: MainAxisAlignment.spaceBetween,
              children: [
                MutedText(formats.day(days.first.date)),
                MutedText(formats.day(days.last.date)),
              ],
            ),
        ],
      ),
    );
  }
}
