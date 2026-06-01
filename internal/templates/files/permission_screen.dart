import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import '../../core/permissions/permission_manager.dart';
import '../../core/permissions/permission_provider.dart';

class PermissionScreen extends ConsumerStatefulWidget {
  final List<AppPermission> permissions;
  final VoidCallback onComplete;

  const PermissionScreen({
    super.key,
    this.permissions = AppPermission.common,
    required this.onComplete,
  });

  @override
  ConsumerState<PermissionScreen> createState() => _PermissionScreenState();
}

class _PermissionScreenState extends ConsumerState<PermissionScreen> {
  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addPostFrameCallback((_) {
      ref.read(permissionProvider.notifier).initialize(widget.permissions);
    });
  }

  @override
  Widget build(BuildContext context) {
    final notifier = ref.read(permissionProvider.notifier);
    final state = ref.watch(permissionProvider);

    if (state.isComplete) {
      return Scaffold(
        body: Center(
          child: Padding(
            padding: const EdgeInsets.all(32),
            child: Column(
              mainAxisSize: MainAxisSize.min,
              children: [
                Container(
                  padding: const EdgeInsets.all(20),
                  decoration: BoxDecoration(
                    color: Colors.green.withValues(alpha: 0.1),
                    shape: BoxShape.circle,
                  ),
                  child: const Icon(Icons.check_circle, size: 64, color: Colors.green),
                ),
                const SizedBox(height: 24),
                Text(
                  'Permissions Configured',
                  style: Theme.of(context).textTheme.headlineSmall,
                ),
                const SizedBox(height: 8),
                Text(
                  '${state.grantedCount} of ${state.totalCount} permissions granted',
                  style: Theme.of(context).textTheme.bodyLarge,
                ),
                const SizedBox(height: 32),
                FilledButton(
                  onPressed: widget.onComplete,
                  child: const Text('Continue'),
                ),
              ],
            ),
          ),
        ),
      );
    }

    final p = state.current!;

    return Scaffold(
      appBar: AppBar(
        title: Text('Permissions (${state.currentIndex + 1}/${state.permissions.length})'),
        leading: IconButton(
          icon: const Icon(Icons.close),
          onPressed: widget.onComplete,
        ),
      ),
      body: Padding(
        padding: const EdgeInsets.all(32),
        child: Column(
          children: [
            const SpinnerProgress(count: 5, current: 0),
            const Spacer(),
            Container(
              padding: const EdgeInsets.all(24),
              decoration: BoxDecoration(
                color: Theme.of(context).colorScheme.primaryContainer.withValues(alpha: 0.3),
                shape: BoxShape.circle,
              ),
              child: Icon(p.icon, size: 80, color: Theme.of(context).colorScheme.primary),
            ),
            const SizedBox(height: 32),
            Text(
              p.title,
              style: Theme.of(context).textTheme.headlineSmall,
            ),
            const SizedBox(height: 12),
            Text(
              p.description,
              textAlign: TextAlign.center,
              style: Theme.of(context).textTheme.bodyLarge?.copyWith(
                color: Theme.of(context).colorScheme.onSurfaceVariant,
              ),
            ),
            const Spacer(),
            SizedBox(
              width: double.infinity,
              child: FilledButton.icon(
                onPressed: () => notifier.requestCurrent(),
                icon: const Icon(Icons.check),
                label: const Text('Grant Permission'),
              ),
            ),
            if (!p.isRequired) ...[
              const SizedBox(height: 12),
              SizedBox(
                width: double.infinity,
                child: TextButton(
                  onPressed: () => notifier.skip(),
                  child: const Text('Skip'),
                ),
              ),
            ],
            const SizedBox(height: 16),
          ],
        ),
      ),
    );
  }
}

class SpinnerProgress extends StatelessWidget {
  final int count;
  final int current;

  const SpinnerProgress({super.key, required this.count, required this.current});

  @override
  Widget build(BuildContext context) {
    return Row(
      mainAxisAlignment: MainAxisAlignment.center,
      children: List.generate(count, (i) {
        final isActive = i == current;
        final isDone = i < current;
        return Container(
          margin: const EdgeInsets.symmetric(horizontal: 4),
          width: isActive ? 24 : 8,
          height: 8,
          decoration: BoxDecoration(
            borderRadius: BorderRadius.circular(4),
            color: isDone
                ? Theme.of(context).colorScheme.primary
                : Theme.of(context).colorScheme.primary.withValues(alpha: isActive ? 0.5 : 0.2),
          ),
        );
      }),
    );
  }
}
