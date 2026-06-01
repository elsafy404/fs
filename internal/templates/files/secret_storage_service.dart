import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_secure_storage/flutter_secure_storage.dart';

final secretStorageProvider = Provider<SecretStorage>((ref) {
  return SecretStorage();
});

class SecretStorage {
  final FlutterSecureStorage _storage;
  final Map<String, String> _cache = {};

  SecretStorage()
      : _storage = const FlutterSecureStorage(
          aOptions: AndroidOptions(),
        );

  Future<void> write(String key, String value) async {
    _cache[key] = value;
    await _storage.write(key: key, value: value);
  }

  Future<String?> read(String key) async {
    if (_cache.containsKey(key)) return _cache[key];
    final value = await _storage.read(key: key);
    if (value != null) _cache[key] = value;
    return value;
  }

  Future<void> delete(String key) async {
    _cache.remove(key);
    await _storage.delete(key: key);
  }

  Future<void> clear() async {
    _cache.clear();
    await _storage.deleteAll();
  }

  void clearCache() => _cache.clear();

  static const String accessTokenKey = 'access_token';
  static const String refreshTokenKey = 'refresh_token';

  Future<void> saveTokens(String access, String refresh) async {
    await write(accessTokenKey, access);
    await write(refreshTokenKey, refresh);
  }

  Future<String?> get accessToken => read(accessTokenKey);
  Future<String?> get refreshToken => read(refreshTokenKey);

  Future<void> clearTokens() async {
    await delete(accessTokenKey);
    await delete(refreshTokenKey);
  }
}
