import 'package:flutter/foundation.dart';
import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:package_info_plus/package_info_plus.dart';
import 'package:url_launcher/url_launcher.dart';

final appUpdateProvider = Provider<AppUpdateService>((ref) {
  return AppUpdateService();
});

class AppUpdateService {
  Future<String> getCurrentVersion() async {
    final info = await PackageInfo.fromPlatform();
    return info.version;
  }

  bool isNewer(String latest, String current) {
    List<int> toInts(String s) => s.split('.').map(int.tryParse).where((e) => e != null).cast<int>().toList();
    final l = toInts(latest);
    final c = toInts(current);
    final len = l.length > c.length ? l.length : c.length;
    for (var i = 0; i < len; i++) {
      final lv = i < l.length ? l[i] : 0;
      final cv = i < c.length ? c[i] : 0;
      if (lv != cv) return lv > cv;
    }
    return false;
  }

  Future<bool> checkUpdate({
    required String latestVersion,
  }) async {
    final current = await getCurrentVersion();
    return isNewer(latestVersion, current);
  }

  Future<void> openStore({
    required String androidPackage,
    String? iosAppId,
  }) async {
    if (defaultTargetPlatform == TargetPlatform.android) {
      final uri = Uri.parse('market://details?id=$androidPackage');
      if (await canLaunchUrl(uri)) {
        await launchUrl(uri, mode: LaunchMode.externalApplication);
        return;
      }
      final fallback = Uri.parse('https://play.google.com/store/apps/details?id=$androidPackage');
      await launchUrl(fallback, mode: LaunchMode.externalApplication);
    } else if (defaultTargetPlatform == TargetPlatform.iOS && iosAppId != null) {
      final uri = Uri.parse('https://apps.apple.com/app/$iosAppId');
      await launchUrl(uri, mode: LaunchMode.externalApplication);
    }
  }

  Future<void> showUpdateDialog(
    BuildContext context, {
    required String latestVersion,
    required String androidPackage,
    String? iosAppId,
    bool isRequired = false,
    String? releaseNotes,
  }) async {
    await showDialog<void>(
      context: context,
      barrierDismissible: !isRequired,
      builder: (ctx) => AlertDialog(
        title: const Text('Update Available'),
        content: Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text('Version $latestVersion is available.'),
            if (releaseNotes != null) ...[
              const SizedBox(height: 12),
              Text(releaseNotes, style: Theme.of(ctx).textTheme.bodySmall),
            ],
          ],
        ),
        actions: [
          if (!isRequired)
            TextButton(
              onPressed: () => Navigator.pop(ctx),
              child: const Text('Later'),
            ),
          FilledButton(
            onPressed: () {
              openStore(androidPackage: androidPackage, iosAppId: iosAppId);
              if (isRequired) Navigator.pop(ctx);
            },
            child: const Text('Update'),
          ),
        ],
      ),
    );
  }
}
