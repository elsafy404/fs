import 'dart:async';
import 'package:app_links/app_links.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

final deepLinkProvider = Provider<DeepLinkService>((ref) {
  final service = DeepLinkService();
  ref.onDispose(() => service.dispose());
  return service;
});

final deepLinkStreamProvider = StreamProvider<Uri?>((ref) {
  return ref.watch(deepLinkProvider).links;
});

class DeepLinkService {
  final AppLinks _appLinks = AppLinks();
  final StreamController<Uri> _controller = StreamController<Uri>.broadcast();
  StreamSubscription? _sub;

  DeepLinkService() {
    _init();
  }

  Future<void> _init() async {
    final initial = await _appLinks.getInitialLink();
    if (initial != null) {
      _controller.add(initial);
    }
    _sub = _appLinks.uriLinkStream.listen(_controller.add);
  }

  Stream<Uri> get links => _controller.stream;

  void dispose() {
    _sub?.cancel();
    _controller.close();
  }
}
