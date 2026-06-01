import 'package:flutter_riverpod/flutter_riverpod.dart';
import '../storage/secret_storage_service.dart';

final authProvider = AsyncNotifierProvider<AuthService, bool>(() => AuthService());

class AuthService extends AsyncNotifier<bool> {
  @override
  Future<bool> build() async {
    final storage = ref.read(secretStorageProvider);
    return (await storage.accessToken) != null;
  }

  Future<String?> get accessToken {
    final storage = ref.read(secretStorageProvider);
    return storage.accessToken;
  }

  Future<String?> get refreshToken {
    final storage = ref.read(secretStorageProvider);
    return storage.refreshToken;
  }

  Future<void> setTokens(String access, String refresh) async {
    final storage = ref.read(secretStorageProvider);
    await storage.saveTokens(access, refresh);
    state = const AsyncData(true);
  }

  Future<void> logout() async {
    final storage = ref.read(secretStorageProvider);
    await storage.clearTokens();
    state = const AsyncData(false);
  }
}
