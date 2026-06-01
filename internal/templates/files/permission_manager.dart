import 'package:flutter/material.dart';
import 'package:permission_handler/permission_handler.dart';

enum PermissionType { camera, microphone, notification, location, storage }

class AppPermission {
  final PermissionType type;
  final String title;
  final String description;
  final IconData icon;
  final bool isRequired;

  const AppPermission({
    required this.type,
    required this.title,
    required this.description,
    required this.icon,
    this.isRequired = false,
  });

  Permission get _handler {
    return switch (type) {
      PermissionType.camera => Permission.camera,
      PermissionType.microphone => Permission.microphone,
      PermissionType.notification => Permission.notification,
      PermissionType.location => Permission.locationWhenInUse,
      PermissionType.storage => Permission.storage,
    };
  }

  Future<bool> request() async {
    final status = await _handler.request();
    return status.isGranted;
  }

  Future<PermissionStatus> get status => _handler.status;

  static Future<void> openSettings() => openAppSettings();

  static const List<AppPermission> common = [
    AppPermission(
      type: PermissionType.camera,
      title: 'Camera',
      description: 'Take photos and record videos',
      icon: Icons.camera_alt,
    ),
    AppPermission(
      type: PermissionType.microphone,
      title: 'Microphone',
      description: 'Record audio and voice messages',
      icon: Icons.mic,
    ),
    AppPermission(
      type: PermissionType.notification,
      title: 'Notifications',
      description: 'Stay updated with important alerts',
      icon: Icons.notifications_outlined,
    ),
    AppPermission(
      type: PermissionType.location,
      title: 'Location',
      description: 'Access your location for better experience',
      icon: Icons.location_on_outlined,
    ),
    AppPermission(
      type: PermissionType.storage,
      title: 'Storage',
      description: 'Save and access files on your device',
      icon: Icons.folder_outlined,
    ),
  ];
}
