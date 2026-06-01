import 'package:flutter_cache_manager/flutter_cache_manager.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

final imageCacheServiceProvider = Provider<ImageCacheService>((ref) {
  return ImageCacheService._(DefaultCacheManager());
});

class ImageCacheService {
  final DefaultCacheManager _cacheManager;

  ImageCacheService._(this._cacheManager);

  static ImageCacheService? _instance;
  static ImageCacheService get instance {
    _instance ??= ImageCacheService._(DefaultCacheManager());
    return _instance!;
  }

  Future<void> precacheImages(List<String> urls) async {
    for (final url in urls) {
      await precacheSingleImage(url);
    }
  }

  Future<void> precacheSingleImage(String url) async {
    await _cacheManager.downloadFile(url);
  }

  Future<void> clearAll() async {
    await _cacheManager.emptyCache();
  }

  Future<void> removeImage(String url) async {
    await _cacheManager.removeFile(url);
  }

  Stream<FileResponse> getImageFile(String url) {
    return _cacheManager.getFileStream(url);
  }
}
