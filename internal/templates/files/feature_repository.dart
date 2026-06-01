import 'package:dio/dio.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_awesome_logger/flutter_awesome_logger.dart';
import '../../../core/network/dio_client.dart';
import '../../../core/services/logger_service.dart';
import '../models/{{featureName}}_model.dart';

final {{featureName}}RepositoryProvider = Provider<{{className}}Repository>((ref) {
  return {{className}}Repository(ref.read(dioProvider), ref.read(loggerProvider('{{className}}Repository')));
});

class {{className}}Repository {
  final Dio _dio;
  final ScopedLogger _logger;

  {{className}}Repository(this._dio, this._logger);

  Future<List<{{className}}Model>> fetchAll() async {
    _logger.i('Fetching all {{featureName}}');
    final response = await _dio.get('/{{featureName}}');
    return (response.data as List).map((e) => {{className}}Model.fromJson(e)).toList();
  }
}
