import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_awesome_logger/flutter_awesome_logger.dart';

final logger = FlutterAwesomeLogger.loggingUsingLogger;

final loggerProvider = Provider.family<ScopedLogger, String>((ref, tag) {
  return logger.scoped(tag);
});
