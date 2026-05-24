import 'package:flutter/material.dart';
import 'package:strela/core/pharmacy_scope.dart';
import 'package:strela/widgets/components/pharmacy_selector.dart';

import '../../data/api_client.dart';

class PharmacyPickerPage extends StatelessWidget {
  const PharmacyPickerPage({super.key});

  @override
  Widget build(BuildContext context) {
    final selected = PharmacyScope.read(context);

    return Scaffold(
      appBar: AppBar(title: const Text('Выберите аптеку')),
      body: PharmacySelector(
        initialSelection: selected == null
            ? null
            : PharmacyDto(
                id: selected.id,
                name: selected.name,
                city: selected.city,
                address: selected.address,
              ),
        onSelected: (PharmacyDto p) {
          Navigator.of(context).pop(p);
        },
      ),
    );
  }
}
