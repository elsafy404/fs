import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';

class SplashScreen extends StatefulWidget {
  final Future<void> Function()? onInit;
  final String? redirectTo;

  const SplashScreen({super.key, this.onInit, this.redirectTo});

  @override
  State<SplashScreen> createState() => _SplashScreenState();
}

class _SplashScreenState extends State<SplashScreen> {
  @override
  void initState() {
    super.initState();
    _initialize();
  }

  Future<void> _initialize() async {
    if (widget.onInit != null) {
      await widget.onInit!();
    }
    if (mounted && widget.redirectTo != null) {
      context.go(widget.redirectTo!);
    }
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      body: Center(
        child: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            Icon(Icons.flutter_dash, size: 96, color: Theme.of(context).colorScheme.primary),
            const SizedBox(height: 24),
            Text('My App', style: Theme.of(context).textTheme.headlineMedium),
            const SizedBox(height: 32),
            const CircularProgressIndicator(),
          ],
        ),
      ),
    );
  }
}
