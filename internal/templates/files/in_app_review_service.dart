import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:in_app_review/in_app_review.dart';

final inAppReviewProvider = Provider<InAppReviewService>((ref) {
  return InAppReviewService();
});

class InAppReviewService {
  final InAppReview _review = InAppReview.instance;

  Future<bool> get isAvailable async {
    return await _review.isAvailable();
  }

  Future<void> requestReview() async {
    if (await _review.isAvailable()) {
      await _review.requestReview();
    }
  }
}
