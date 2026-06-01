import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:share_plus/share_plus.dart';

final shareServiceProvider = Provider<ShareService>((ref) {
  return ShareService();
});

class ShareService {
  Future<void> shareText(String text, {String? subject}) async {
    await SharePlus.instance.share(ShareParams(text: text, subject: subject));
  }

  Future<void> shareFiles(List<String> paths, {String? text}) async {
    final files = paths.map((p) => XFile(p)).toList();
    await SharePlus.instance.share(ShareParams(files: files, text: text));
  }
}
