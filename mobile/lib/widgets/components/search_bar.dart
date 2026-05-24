import 'package:flutter/material.dart';

class SearchBarField extends StatelessWidget {
  final ValueChanged<String> onChanged;
  final String hint;
  final Widget? trailing;

  const SearchBarField({
    super.key,
    required this.onChanged,
    this.hint = 'Найти в каталоге',
    this.trailing,
  });

  @override
  Widget build(BuildContext context) {
    final field = TextField(
      onChanged: onChanged,
      decoration: InputDecoration(
        hintText: hint,
        prefixIcon: const Icon(Icons.search),
        filled: true,
        fillColor: const Color(0xFF1A1C1E),
        border: OutlineInputBorder(
          borderRadius: BorderRadius.circular(14),
          borderSide: BorderSide.none,
        ),
        contentPadding: const EdgeInsets.symmetric(vertical: 14),
      ),
    );

    return Padding(
      padding: const EdgeInsets.fromLTRB(16, 8, 16, 8),
      child: trailing == null
          ? field
          : Row(
              children: [
                Expanded(child: field),
                const SizedBox(width: 10),
                trailing!,
              ],
            ),
    );
  }
}
