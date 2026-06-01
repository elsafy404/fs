import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'permission_manager.dart';

class PermissionState {
  final List<AppPermission> permissions;
  final int currentIndex;
  final Map<PermissionType, bool> results;

  const PermissionState({
    required this.permissions,
    this.currentIndex = 0,
    this.results = const {},
  });

  bool get isComplete => currentIndex >= permissions.length;
  AppPermission? get current => isComplete ? null : permissions[currentIndex];
  bool get allGranted => permissions.every((p) => results[p.type] == true);
  int get grantedCount => results.values.where((r) => r).length;
  int get totalCount => permissions.length;
}

final permissionProvider =
    NotifierProvider<PermissionNotifier, PermissionState>(
  PermissionNotifier.new,
);

class PermissionNotifier extends Notifier<PermissionState> {
  @override
  PermissionState build() {
    return const PermissionState(permissions: []);
  }

  void initialize(List<AppPermission> perms) {
    if (state.permissions.isEmpty) {
      state = PermissionState(permissions: perms);
    }
  }

  Future<void> requestCurrent() async {
    final p = state.current;
    if (p == null) return;

    final granted = await p.request();
    final results = Map<PermissionType, bool>.from(state.results);
    results[p.type] = granted;

    state = PermissionState(
      permissions: state.permissions,
      currentIndex: state.currentIndex + 1,
      results: results,
    );
  }

  Future<void> skip() async {
    final p = state.current;
    if (p == null) return;

    final results = Map<PermissionType, bool>.from(state.results);
    results[p.type] = false;

    state = PermissionState(
      permissions: state.permissions,
      currentIndex: state.currentIndex + 1,
      results: results,
    );
  }

  void reset() {
    state = PermissionState(permissions: state.permissions);
  }
}
