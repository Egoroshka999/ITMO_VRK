import 'dart:convert';
import 'package:flutter/material.dart';
import 'package:shared_preferences/shared_preferences.dart';

class PharmacySelection {
  final int? id;
  final String name;
  final String city;
  final String address;
  const PharmacySelection({this.id, required this.name, required this.city, required this.address});

  Map<String, dynamic> toMap() => {'id': id, 'name': name, 'city': city, 'address': address};
  String toJson() => jsonEncode(toMap());
  static PharmacySelection fromMap(Map<String, dynamic> m) =>
      PharmacySelection(id: m['id'] as int?, name: m['name'] as String, city: m['city'] as String, address: m['address'] as String);
  static PharmacySelection? fromJson(String s) {
    try { return fromMap(jsonDecode(s) as Map<String, dynamic>); } catch (_) { return null; }
  }
}

class PharmacyScope extends StatefulWidget {
  const PharmacyScope({super.key, required this.child});
  final Widget child;

  static PharmacySelection? watch(BuildContext context) =>
      context.dependOnInheritedWidgetOfExactType<_PharmacyInherited>()!.notifier?.value;

  static PharmacySelection? read(BuildContext context) =>
      (context.getElementForInheritedWidgetOfExactType<_PharmacyInherited>()!.widget as _PharmacyInherited)
          .notifier?.value;

  static Future<void> select(BuildContext context, PharmacySelection? v) async {
    final state = context.findAncestorStateOfType<_PharmacyScopeState>()!;
    await state._set(v);
  }

  @override
  State<PharmacyScope> createState() => _PharmacyScopeState();
}

class _PharmacyScopeState extends State<PharmacyScope> {
  static const _key = 'selected_pharmacy';
  final ValueNotifier<PharmacySelection?> _notifier = ValueNotifier(null);

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    final sp = await SharedPreferences.getInstance();
    final raw = sp.getString(_key);
    _notifier.value = raw == null ? null : PharmacySelection.fromJson(raw);
  }

  Future<void> _set(PharmacySelection? v) async {
    final sp = await SharedPreferences.getInstance();
    if (v == null) {
      await sp.remove(_key);
    } else {
      await sp.setString(_key, v.toJson());
    }
    _notifier.value = v;
  }

  @override
  Widget build(BuildContext context) => _PharmacyInherited(notifier: _notifier, child: widget.child);
}

class _PharmacyInherited extends InheritedNotifier<ValueNotifier<PharmacySelection?>> {
  const _PharmacyInherited({required super.notifier, required super.child, super.key});
}
