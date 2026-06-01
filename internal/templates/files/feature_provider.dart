import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_awesome_logger/flutter_awesome_logger.dart';
import '../../../core/services/logger_service.dart';
import '../models/{{featureName}}_model.dart';
import '../repositories/{{featureName}}_repository.dart';

enum {{className}}Status { initial, loading, loaded, error }

class {{className}}State {
  final {{className}}Status status;
  final List<{{className}}Model> items;
  final String? errorMessage;

  const {{className}}State({
    this.status = {{className}}Status.initial,
    this.items = const [],
    this.errorMessage,
  });

  {{className}}State copyWith({
    {{className}}Status? status,
    List<{{className}}Model>? items,
    String? errorMessage,
  }) {
    return {{className}}State(
      status: status ?? this.status,
      items: items ?? this.items,
      errorMessage: errorMessage ?? this.errorMessage,
    );
  }
}

final {{featureName}}Provider = StateNotifierProvider<{{className}}Notifier, {{className}}State>((ref) {
  return {{className}}Notifier(ref.read({{featureName}}RepositoryProvider), ref.read(loggerProvider('{{className}}Notifier')));
});

class {{className}}Notifier extends StateNotifier<{{className}}State> {
  final {{className}}Repository _repository;
  final ScopedLogger _logger;

  {{className}}Notifier(this._repository, this._logger) : super(const {{className}}State());

  Future<void> load() async {
    _logger.i('Loading {{featureName}}');
    state = state.copyWith(status: {{className}}Status.loading);
    try {
      final items = await _repository.fetchAll();
      state = state.copyWith(status: {{className}}Status.loaded, items: items);
    } catch (e) {
      _logger.e('Failed to load {{featureName}}', error: e);
      state = state.copyWith(status: {{className}}Status.error, errorMessage: e.toString());
    }
  }
}
