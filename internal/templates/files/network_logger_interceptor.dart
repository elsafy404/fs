import 'package:dio/dio.dart';
import 'package:flutter/foundation.dart';
import '../services/logger_service.dart';

final _netLogger = logger.scoped('NET');

class NetworkLoggerInterceptor extends Interceptor {
  @override
  void onRequest(RequestOptions options, RequestInterceptorHandler handler) {
    if (kDebugMode) {
      _netLogger.d('${options.method} ${options.path}');
      _netLogger.d('Headers: ${options.headers}');
      if (options.data != null) {
        _netLogger.d('Body: ${options.data}');
      }
    }
    handler.next(options);
  }

  @override
  void onResponse(Response response, ResponseInterceptorHandler handler) {
    if (kDebugMode) {
      _netLogger.d('${response.statusCode} ${response.requestOptions.path}');
      _netLogger.d('Response: ${response.data}');
    }
    handler.next(response);
  }

  @override
  void onError(DioException err, ErrorInterceptorHandler handler) {
    if (kDebugMode) {
      _netLogger.e('${err.type} ${err.message}', error: err);
    }
    handler.next(err);
  }
}
