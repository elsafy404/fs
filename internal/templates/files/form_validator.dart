import 'package:flutter/material.dart';

mixin FormValidator<T extends StatefulWidget> on State<T> {
  final formKey = GlobalKey<FormState>();

  bool validate() => formKey.currentState?.validate() ?? false;

  void save() => formKey.currentState?.save();

  String? required(String? value, [String field = 'This field']) {
    if (value == null || value.trim().isEmpty) return '$field is required';
    return null;
  }

  String? email(String? value) {
    if (value == null || value.trim().isEmpty) return 'Email is required';
    final regex = RegExp(r'^[\w-\.]+@([\w-]+\.)+[\w-]{2,4}$');
    if (!regex.hasMatch(value)) return 'Invalid email address';
    return null;
  }

  String? password(String? value, {int minLength = 8}) {
    if (value == null || value.isEmpty) return 'Password is required';
    if (value.length < minLength) return 'Password must be at least $minLength characters';
    return null;
  }

  String? phone(String? value) {
    if (value == null || value.trim().isEmpty) return 'Phone number is required';
    final regex = RegExp(r'^\+?[\d\s\-()]{7,15}$');
    if (!regex.hasMatch(value)) return 'Invalid phone number';
    return null;
  }

  String? minLength(String? value, int min, [String field = 'This field']) {
    if (value == null || value.length < min) return '$field must be at least $min characters';
    return null;
  }

  String? match(String? value, String other, [String field = 'Fields']) {
    if (value != other) return '$field do not match';
    return null;
  }
}
