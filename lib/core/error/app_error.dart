import 'package:dio/dio.dart';

enum AppErrorType { network, auth, validation, notFound, timeout, cancelled, unknown }

class AppError {
  final String message;
  final AppErrorType type;
  final Object? originalError;

  const AppError(this.message, {this.type = AppErrorType.unknown, this.originalError});

  factory AppError.network(String message, {Object? error}) =>
      AppError(message, type: AppErrorType.network, originalError: error);

  factory AppError.auth(String message, {Object? error}) =>
      AppError(message, type: AppErrorType.auth, originalError: error);

  factory AppError.validation(String message, {Object? error}) =>
      AppError(message, type: AppErrorType.validation, originalError: error);

  factory AppError.notFound(String message, {Object? error}) =>
      AppError(message, type: AppErrorType.notFound, originalError: error);

  factory AppError.timeout(String message, {Object? error}) =>
      AppError(message, type: AppErrorType.timeout, originalError: error);

  factory AppError.cancelled(String message, {Object? error}) =>
      AppError(message, type: AppErrorType.cancelled, originalError: error);

  factory AppError.fromDioException(DioException e) {
    switch (e.type) {
      case DioExceptionType.connectionTimeout:
      case DioExceptionType.sendTimeout:
      case DioExceptionType.receiveTimeout:
        return AppError.timeout('Connection timed out', error: e);
      case DioExceptionType.connectionError:
        return AppError.network('No internet connection', error: e);
      case DioExceptionType.badResponse:
        final code = e.response?.statusCode ?? 0;
        if (code == 401) return AppError.auth('Unauthorized', error: e);
        if (code == 404) return AppError.notFound('Resource not found', error: e);
        if (code >= 400 && code < 500) {
          return AppError.validation('Invalid request', error: e);
        }
        return AppError.network('Server error ($code)', error: e);
      case DioExceptionType.cancelled:
        return AppError.cancelled('Request cancelled', error: e);
      default:
        return AppError.unknown('Something went wrong', error: e);
    }
  }

  @override
  String toString() => 'AppError($type): $message';
}
