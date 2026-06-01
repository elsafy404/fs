import 'package:dio/dio.dart';
import '../auth/auth_service.dart';

class AuthInterceptor extends Interceptor {
  final AuthService _auth;
  final Dio Function() _dioFactory;

  AuthInterceptor(this._auth, {Dio Function()? dioFactory})
      : _dioFactory = dioFactory ?? (() => Dio(BaseOptions()));

  @override
  void onRequest(RequestOptions options, RequestInterceptorHandler handler) async {
    final token = await _auth.accessToken;
    if (token != null) {
      options.headers['Authorization'] = 'Bearer $token';
    }
    handler.next(options);
  }

  @override
  void onError(DioException err, ErrorInterceptorHandler handler) async {
    if (err.response?.statusCode == 401) {
      final refresh = await _auth.refreshToken;
      if (refresh != null) {
        final refreshDio = _dioFactory();
        try {
          final res = await refreshDio.post(
            '/auth/refresh',
            data: {'refreshToken': refresh},
          );
          final newAccess = res.data['accessToken'] as String;
          final newRefresh = res.data['refreshToken'] as String?;
          await _auth.setTokens(newAccess, newRefresh ?? refresh);
          err.requestOptions.headers['Authorization'] = 'Bearer $newAccess';
          final response = await refreshDio.fetch(err.requestOptions);
          return handler.resolve(response);
        } catch (_) {
          await _auth.logout();
        }
      } else {
        await _auth.logout();
      }
    }
    handler.next(err);
  }
}
