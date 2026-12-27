import 'package:go_router/go_router.dart';
import 'package:material_ui/material_ui.dart';
import 'package:provider/provider.dart';

import '../l10n/generated/messages.dart';
import '../ui/core/app_state.dart';
import '../ui/core/colors.dart';
import '../ui/core/logo.dart';
import '../ui/core/page.dart';

const double _barHeight = 64;
const double _railWidth = 80;

class _Destination {
  const _Destination(this.branch, this.label, this.icon, this.selectedIcon);

  final int branch;
  final String label;
  final IconData icon;
  final IconData selectedIcon;
}

class AppShell extends StatelessWidget {
  const AppShell({required this.shell, super.key});

  final StatefulNavigationShell shell;

  @override
  Widget build(BuildContext context) {
    final messages = Messages.of(context);
    final hasTracks = context.select<AppState, bool>(
      (state) => state.offers.tracks,
    );
    final destinations = [
      _Destination(
        0,
        messages.shellResumes,
        Icons.description_outlined,
        Icons.description,
      ),
      _Destination(
        1,
        messages.shellProjects,
        Icons.folder_outlined,
        Icons.folder,
      ),
      if (hasTracks)
        _Destination(
          2,
          messages.tracksTitle,
          Icons.menu_book_outlined,
          Icons.menu_book,
        ),
      _Destination(
        3,
        messages.shellSettings,
        Icons.settings_outlined,
        Icons.settings,
      ),
    ];
    final current = destinations.indexWhere(
      (item) => item.branch == shell.currentIndex,
    );
    final selected = current < 0 ? 0 : current;
    final isWide = MediaQuery.sizeOf(context).width >= wideLayout;
    void choose(int index) {
      final branch = destinations[index].branch;
      shell.goBranch(branch, initialLocation: branch == shell.currentIndex);
    }

    final page = ScaffoldMessenger(child: shell);
    return PopScope(
      canPop: shell.currentIndex == 0,
      onPopInvokedWithResult: (didPop, _) {
        if (!didPop) shell.goBranch(0);
      },
      child: Scaffold(
        body: isWide
            ? Row(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  Semantics(
                    label: messages.shellPrimaryNavigation,
                    container: true,
                    explicitChildNodes: true,
                    child: NavigationRail(
                      minWidth: _railWidth,
                      labelType: NavigationRailLabelType.all,
                      selectedIndex: selected,
                      onDestinationSelected: choose,
                      destinations: [
                        for (final item in destinations)
                          NavigationRailDestination(
                            icon: Icon(item.icon),
                            selectedIcon: Icon(item.selectedIcon),
                            label: Text(item.label),
                          ),
                      ],
                    ),
                  ),
                  VerticalDivider(
                    width: 1,
                    color: context.colors.outlineVariant,
                  ),
                  Expanded(child: page),
                ],
              )
            : page,
        bottomNavigationBar: isWide
            ? null
            : Semantics(
                label: messages.shellPrimaryNavigation,
                container: true,
                explicitChildNodes: true,
                child: DecoratedBox(
                  decoration: BoxDecoration(
                    border: Border(
                      top: BorderSide(color: context.colors.outlineVariant),
                    ),
                  ),
                  child: NavigationBar(
                    height:
                        _barHeight +
                        (MediaQuery.textScalerOf(context)
                                .clamp(maxScaleFactor: 1.3)
                                .scale(16) -
                            16),
                    backgroundColor: context.colors.surface,
                    selectedIndex: selected,
                    onDestinationSelected: choose,
                    destinations: [
                      for (final item in destinations)
                        NavigationDestination(
                          icon: Icon(item.icon),
                          selectedIcon: Icon(item.selectedIcon),
                          label: item.label,
                        ),
                    ],
                  ),
                ),
              ),
      ),
    );
  }
}

class LaunchScreen extends StatelessWidget {
  const LaunchScreen({super.key});

  @override
  Widget build(BuildContext context) =>
      const Scaffold(body: Center(child: LogoMark(size: 72)));
}
