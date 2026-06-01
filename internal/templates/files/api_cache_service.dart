import 'package:flutter_riverpod/flutter_riverpod.dart';

final apiCacheProvider = Provider<ApiCacheService>((ref) {
  return ApiCacheService();
});

class ApiCacheService {
  final Map<String, _CacheEntry> _store = {};
  final Duration _defaultTtl;

  ApiCacheService({Duration? defaultTtl}) : _defaultTtl = defaultTtl ?? const Duration(minutes: 5);

  void set(String key, dynamic data, {Duration? ttl}) {
    _store[key] = _CacheEntry(data, DateTime.now().add(ttl ?? _defaultTtl));
  }

  dynamic get(String key) {
    final entry = _store[key];
    if (entry == null) return null;
    if (DateTime.now().isAfter(entry.expiresAt)) {
      _store.remove(key);
      return null;
    }
    return entry.data;
  }

  bool has(String key) => get(key) != null;

  void remove(String key) => _store.remove(key);

  void clear() => _store.clear();

  int get count => _store.length;
}

class _CacheEntry {
  final dynamic data;
  final DateTime expiresAt;
  _CacheEntry(this.data, this.expiresAt);
}
