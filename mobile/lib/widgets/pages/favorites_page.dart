import 'package:flutter/material.dart';
import 'package:strela/core/favorites_scope.dart';
import 'package:strela/widgets/components/product_card.dart';
import 'package:strela/widgets/pages/product_details_page.dart';

class FavoritesPage extends StatefulWidget {
  const FavoritesPage({super.key});

  @override
  State<FavoritesPage> createState() => _FavoritesPageState();
}

class _FavoritesPageState extends State<FavoritesPage> {
  FavoritesController? _controller;

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    final c = FavoritesScope.watch(context);
    if (c != _controller) {
      _controller = c;
      _controller?.load();
    }
  }

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context).copyWith(
      colorScheme: ColorScheme.fromSeed(
        seedColor: const Color(0xFFFF8C00),
        brightness: Brightness.dark,
      ),
      scaffoldBackgroundColor: const Color(0xFF111113),
      cardTheme: CardThemeData(
        color: const Color(0xFF1A1C1E),
        shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(16)),
        elevation: 0,
      ),
    );

    final controller = _controller;

    return Theme(
      data: theme,
      child: Scaffold(
        appBar: AppBar(
          title: const Text('Избранное'),
          backgroundColor: const Color(0xFF111113),
          elevation: 0,
        ),
        body: controller == null
            ? const Center(child: Text('Избранное недоступно', style: TextStyle(color: Colors.grey)))
            : AnimatedBuilder(
                animation: controller,
                builder: (_, __) {
                  if (controller.isLoading && !controller.isLoaded) {
                    return const Center(child: CircularProgressIndicator());
                  }

                  final items = controller.favorites;
                  if (items.isEmpty) {
                    return const Center(
                      child: Text('Нет избранных товаров', style: TextStyle(color: Colors.grey)),
                    );
                  }

                  return GridView.builder(
                    padding: const EdgeInsets.all(12),
                    gridDelegate: const SliverGridDelegateWithFixedCrossAxisCount(
                      crossAxisCount: 2,
                      mainAxisSpacing: 12,
                      crossAxisSpacing: 12,
                      childAspectRatio: .78,
                    ),
                    itemCount: items.length,
                    itemBuilder: (_, i) {
                      final p = items[i];
                      return ProductCard(
                        product: p,
                        price: '— ₽',
                        onTap: () {
                          if (p.id == null) {
                            ScaffoldMessenger.of(context).showSnackBar(
                              const SnackBar(content: Text('Не удалось открыть товар: нет ID')),
                            );
                            return;
                          }
                          Navigator.of(context).push(
                            MaterialPageRoute(
                              builder: (_) => ProductDetailsPage(
                                productId: p.id!,
                                initialProduct: p,
                              ),
                            ),
                          );
                        },
                      );
                    },
                  );
                },
              ),
      ),
    );
  }
}
