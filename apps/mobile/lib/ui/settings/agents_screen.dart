import 'dart:async';

import 'package:material_ui/material_ui.dart';
import 'package:provider/provider.dart';

import '../../l10n/generated/messages.dart';
import '../../repositories/account_repository.dart';
import '../../repositories/outcome.dart';
import '../core/app_state.dart';
import '../core/buttons.dart';
import '../core/colors.dart';
import '../core/device_services.dart';
import '../core/failure_text.dart';
import '../core/formats.dart';
import '../core/notices.dart';
import '../core/page.dart';
import '../core/sheets.dart';
import '../core/view_model.dart';

class AgentsViewModel extends ViewModel {
  AgentsViewModel(this._accounts) {
    unawaited(load());
  }

  final AccountRepository _accounts;
  List<ConnectedAgent>? _agents;
  Failure? _failure;

  List<ConnectedAgent>? get agents => _agents;

  Failure? get failure => _failure;

  Future<void> load() async {
    final outcome = await _accounts.agents();
    if (isDisposed) return;
    switch (outcome) {
      case Done(:final value):
        _agents = value;
        _failure = null;
      case Failed(:final failure):
        _failure = failure;
    }
    changed();
  }

  Future<ActionResult> revoke(Messages messages, ConnectedAgent agent) async {
    final outcome = await _accounts.revokeAgent(agent.id);
    if (outcome case Failed(:final failure)
        when failure.kind != FailureKind.notFound) {
      return ActionFailed(failureText(messages, failure));
    }
    _agents = [
      for (final item in _agents ?? const <ConnectedAgent>[])
        if (item.id != agent.id) item,
    ];
    changed();
    return const ActionDone();
  }
}

class AgentsScreen extends StatelessWidget {
  const AgentsScreen({super.key});

  @override
  Widget build(BuildContext context) => ChangeNotifierProvider(
    create: (context) => AgentsViewModel(context.read()),
    child: const _Agents(),
  );
}

class _Agents extends StatelessWidget {
  const _Agents();

  @override
  Widget build(BuildContext context) {
    final messages = Messages.of(context);
    final model = context.watch<AgentsViewModel>();
    final agents = model.agents;
    final failure = model.failure;
    return AppPage(
      title: messages.agentsTitle,
      onRefresh: model.load,
      children: [
        if (agents == null)
          failure == null
              ? SkeletonList(
                  count: 2,
                  height: 96,
                  label: messages.agentsLoading,
                )
              : ErrorState(
                  message: failureText(
                    messages,
                    failure,
                    fallback: messages.agentsUnavailable,
                  ),
                  action: messages.commonTryAgain,
                  onAction: () => unawaited(model.load()),
                )
        else if (agents.isEmpty)
          EmptyState(
            title: messages.agentsEmptyTitle,
            body: messages.agentsEmptyDescription,
          )
        else
          for (final agent in agents) ...[
            _AgentRow(agent: agent),
            const Divider(height: 24),
          ],
        WebLinkRow(
          title: messages.agentsGuideLink,
          onPressed: () => unawaited(
            context.read<DeviceServices>().openInBrowser(
              context.read<AppState>().info.web('/guide/mcp'),
            ),
          ),
        ),
      ],
    );
  }
}

String _scopeName(Messages messages, String scope) => switch (scope) {
  'resumes:read' => messages.agentsScopesResumesRead,
  'resumes:write' => messages.agentsScopesResumesWrite,
  'projects:read' => messages.agentsScopesProjectsRead,
  'projects:write' => messages.agentsScopesProjectsWrite,
  'tracks:read' => messages.agentsScopesTracksRead,
  'tracks:write' => messages.agentsScopesTracksWrite,
  _ => scope,
};

class _AgentRow extends StatelessWidget {
  const _AgentRow({required this.agent});

  final ConnectedAgent agent;

  @override
  Widget build(BuildContext context) {
    final messages = Messages.of(context);
    final formats = Formats.of(context);
    final state = context.watch<AppState>();
    final model = context.read<AgentsViewModel>();
    final host = agent.host;
    final used = agent.lastUsedAt;
    final action = agent.isConnected
        ? messages.agentsRevoke
        : messages.agentsWithdraw;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Text(
          host == null
              ? agent.name
              : '${agent.name} ${messages.agentsHost(host)}',
          style: context.text.titleMedium,
        ),
        MutedText(
          agent.scopes.map((scope) => _scopeName(messages, scope)).join(' · '),
        ),
        MutedText(
          '${messages.agentsCreated} ${formats.time(agent.createdAt)}',
          style: context.text.bodySmall,
        ),
        MutedText(
          used == null
              ? messages.agentsNeverUsed
              : '${messages.agentsLastUsed} ${formats.time(used)}',
          style: context.text.bodySmall,
        ),
        if (!agent.isConnected)
          MutedText(messages.agentsDisconnected, style: context.text.bodySmall),
        const SizedBox(height: 8),
        AppButton(
          label: action,
          semanticLabel: '$action: ${agent.name}',
          kind: ButtonKind.destructive,
          needsConnection: true,
          isOffline: state.isOffline,
          onPressed: () => unawaited(
            showConfirm(
              context,
              title: agent.isConnected
                  ? messages.agentsRevokeTitle
                  : messages.agentsWithdrawTitle,
              paragraphs: [
                if (!agent.isConnected)
                  messages.agentsWithdrawDescription(agent.name)
                else if (state.offers.changeReview)
                  messages.agentsRevokeDescriptionReview(agent.name)
                else
                  messages.agentsRevokeDescription(agent.name),
              ],
              action: agent.isConnected
                  ? messages.agentsRevokeConfirm
                  : messages.agentsWithdraw,
              kind: ButtonKind.destructive,
              onConfirm: () => model.revoke(messages, agent),
            ),
          ),
        ),
      ],
    );
  }
}
