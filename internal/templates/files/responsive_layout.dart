import 'package:flutter/material.dart';

class ResponsiveMainLayout extends StatelessWidget {
  final int currentIndex;
  final ValueChanged<int> onDestinationSelected;
  final List<NavigationItem> navigationItems;
  final Widget body;

  const ResponsiveMainLayout({
    super.key,
    required this.currentIndex,
    required this.onDestinationSelected,
    required this.navigationItems,
    required this.body,
  });

  @override
  Widget build(BuildContext context) {
    return LayoutBuilder(
      builder: (context, constraints) {
        if (constraints.maxWidth < 600) {
          return _MobileLayout(
            currentIndex: currentIndex,
            onDestinationSelected: onDestinationSelected,
            navigationItems: navigationItems,
            body: body,
          );
        }
        return _TabletDesktopLayout(
          currentIndex: currentIndex,
          onDestinationSelected: onDestinationSelected,
          navigationItems: navigationItems,
          body: body,
        );
      },
    );
  }
}

class NavigationItem {
  final Widget icon;
  final Widget? activeIcon;
  final String label;

  const NavigationItem({
    required this.icon,
    this.activeIcon,
    required this.label,
  });
}

class _MobileLayout extends StatelessWidget {
  final int currentIndex;
  final ValueChanged<int> onDestinationSelected;
  final List<NavigationItem> navigationItems;
  final Widget body;

  const _MobileLayout({
    required this.currentIndex,
    required this.onDestinationSelected,
    required this.navigationItems,
    required this.body,
  });

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      body: body,
      bottomNavigationBar: NavigationBar(
        selectedIndex: currentIndex,
        onDestinationSelected: onDestinationSelected,
        destinations: navigationItems
            .map(
              (item) => NavigationDestination(
                icon: item.icon,
                selectedIcon: item.activeIcon,
                label: item.label,
              ),
            )
            .toList(),
      ),
    );
  }
}

class _TabletDesktopLayout extends StatelessWidget {
  final int currentIndex;
  final ValueChanged<int> onDestinationSelected;
  final List<NavigationItem> navigationItems;
  final Widget body;

  const _TabletDesktopLayout({
    required this.currentIndex,
    required this.onDestinationSelected,
    required this.navigationItems,
    required this.body,
  });

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      body: Row(
        children: [
          NavigationRail(
            selectedIndex: currentIndex,
            onDestinationSelected: onDestinationSelected,
            labelType: NavigationRailLabelType.all,
            leading: Padding(
              padding: const EdgeInsets.symmetric(vertical: 8),
              child: Icon(
                Icons.flutter_dash,
                size: 32,
                color: Theme.of(context).colorScheme.primary,
              ),
            ),
            destinations: navigationItems
                .map(
                  (item) => NavigationRailDestination(
                    icon: item.icon,
                    selectedIcon: item.activeIcon,
                    label: Text(item.label),
                  ),
                )
                .toList(),
          ),
          const VerticalDivider(width: 1),
          Expanded(child: body),
        ],
      ),
    );
  }
}
