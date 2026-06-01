class AppConfig {
  AppConfig._();

  static const String appName = 'Flutter Enterprise App';
  static const String flavor = String.fromEnvironment('FLAVOR', defaultValue: 'development');

  static const String _devApiBaseUrl = '{{devUrl}}';
  static const String _stagingApiBaseUrl = '{{stagingUrl}}';
  static const String _prodApiBaseUrl = '{{prodUrl}}';

  static String get apiBaseUrl => switch (flavor) {
    'production' => _prodApiBaseUrl,
    'staging' => _stagingApiBaseUrl,
    _ => _devApiBaseUrl,
  };

  static const Duration connectTimeout = Duration(seconds: 10);
  static const Duration receiveTimeout = Duration(seconds: 10);
  static bool get enableLogging => flavor != 'production';
  static bool get enableCrashReport => flavor == 'production';
}
