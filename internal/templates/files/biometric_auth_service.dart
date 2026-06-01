import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:local_auth/local_auth.dart';

final biometricAuthProvider = Provider<BiometricAuthService>((ref) {
  return BiometricAuthService();
});

class BiometricAuthService {
  final LocalAuthentication _auth = LocalAuthentication();

  Future<bool> get canAuthenticate async {
    final available = await _auth.canCheckBiometrics;
    return available && (await _auth.isDeviceSupported());
  }

  Future<List<BiometricType>> get availableBiometrics async {
    return await _auth.getAvailableBiometrics();
  }

  Future<bool> authenticate({
    String reason = 'Authenticate to continue',
  }) async {
    try {
      return await _auth.authenticate(
        localizedReason: reason,
      );
    } on LocalAuthException catch (e) {
      if (e.code == LocalAuthExceptionCode.noCredentialsSet) return false;
      if (e.code == LocalAuthExceptionCode.noBiometricsEnrolled) return false;
      rethrow;
    }
  }
}
