import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_awesome_logger/flutter_awesome_logger.dart';
import 'app_router.dart';
import 'theme/app_theme.dart';
import '../core/services/logger_service.dart';

class MyApp extends ConsumerWidget {
  const MyApp({super.key});

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final router = ref.watch(appRouterProvider);
    final logger = ref.read(loggerProvider('App'));
    logger.i('App initialized');

    return FlutterAwesomeLogger(
      child: MaterialApp.router(
        title: 'Flutter Enterprise App',
        debugShowCheckedModeBanner: false,
        theme: AppTheme.light,
        darkTheme: AppTheme.dark,
        themeMode: ThemeMode.system,
        routerConfig: router,
      ),
    );
  }
}
