import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import '../../../core/services/logger_service.dart';
import '../providers/{{featureName}}_provider.dart';

class {{className}}Screen extends ConsumerWidget {
  const {{className}}Screen({super.key});

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final state = ref.watch({{featureName}}Provider);
    final logger = ref.read(loggerProvider('{{className}}Screen'));
    logger.i('Built {{className}}Screen');

    return Scaffold(
      appBar: AppBar(
        title: const Text('{{className}}'),
      ),
      body: switch (state.status) {
        {{className}}Status.initial || {{className}}Status.loading => const Center(
          child: CircularProgressIndicator(),
        ),
        {{className}}Status.error => Center(
          child: Text('Error: ${state.errorMessage}'),
        ),
        {{className}}Status.loaded => ListView.builder(
          itemCount: state.items.length,
          itemBuilder: (context, index) => ListTile(
            title: Text('${state.items[index].id}'),
          ),
        ),
      },
      floatingActionButton: FloatingActionButton(
        onPressed: () => ref.read({{featureName}}Provider.notifier).load(),
        child: const Icon(Icons.refresh),
      ),
    );
  }
}
