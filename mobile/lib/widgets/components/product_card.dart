import 'package:flutter/material.dart';

import '../../core/cart_scope.dart';
import '../../core/favorites_scope.dart';
import '../../data/api_client.dart';

class ProductCard extends StatefulWidget {
  final ProductDto product;
  final String price;
  final VoidCallback? onTap;

  const ProductCard({
    Key? key,
    required this.product,
    required this.price,
    this.onTap,
  }) : super(key: key);

  @override
  State<ProductCard> createState() => _ProductCardState();
}

class _ProductCardState extends State<ProductCard> {
  bool _loading = false;

  Future<void> _toggleFavorite() async {
    final controller = FavoritesScope.read(context);
    final product = widget.product;
    if (controller == null || product.id == null) {
      ScaffoldMessenger.of(context).showSnackBar(
        const SnackBar(content: Text('Не удалось изменить избранное')),
      );
      return;
    }

    setState(() => _loading = true);

    try {
      await controller.toggle(product);
    } catch (e) {
      debugPrint('Ошибка при изменении избранного: $e');
      if (mounted) {
        ScaffoldMessenger.of(
          context,
        ).showSnackBar(SnackBar(content: Text('Ошибка: $e')));
      }
    } finally {
      if (mounted) setState(() => _loading = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    final controller = FavoritesScope.watch(context);
    final isFavorite = controller?.isFavorite(widget.product.id) ?? false;
    final cartQuantity =
        CartScope.watch(context)?.quantityOf(widget.product.id) ?? 0;

    return Card(
      child: InkWell(
        borderRadius: BorderRadius.circular(16),
        onTap: widget.onTap,
        child: Padding(
          padding: const EdgeInsets.all(12),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Expanded(
                child: Stack(
                  children: [
                    Container(
                      alignment: Alignment.center,
                      decoration: BoxDecoration(
                        color: const Color(0xFF232428),
                        borderRadius: BorderRadius.circular(12),
                      ),
                      child: const Icon(
                        Icons.medical_services_outlined,
                        size: 40,
                      ),
                    ),

                    Positioned(
                      top: 6,
                      left: 6,
                      child: IconButton(
                        tooltip: 'Добавить в корзину',
                        icon: Badge(
                          isLabelVisible: cartQuantity > 0,
                          label: Text('$cartQuantity'),
                          child: const Icon(Icons.add_shopping_cart_outlined),
                        ),
                        onPressed: () {
                          CartScope.read(context)?.add(widget.product);
                          ScaffoldMessenger.of(context).showSnackBar(
                            SnackBar(
                              content: Text(
                                '${widget.product.name} добавлен в корзину',
                              ),
                            ),
                          );
                        },
                      ),
                    ),

                    Positioned(
                      top: 6,
                      right: 6,
                      child: _loading
                          ? const SizedBox(
                              height: 24,
                              width: 24,
                              child: CircularProgressIndicator(strokeWidth: 2),
                            )
                          : IconButton(
                              icon: Icon(
                                isFavorite
                                    ? Icons.favorite
                                    : Icons.favorite_border,
                                color: isFavorite ? Colors.red : Colors.white,
                              ),
                              onPressed: _toggleFavorite,
                            ),
                    ),
                  ],
                ),
              ),
              const SizedBox(height: 10),
              Text(
                widget.product.name,
                maxLines: 2,
                overflow: TextOverflow.ellipsis,
                style: theme.textTheme.bodyMedium?.copyWith(
                  fontWeight: FontWeight.w600,
                ),
              ),
              const SizedBox(height: 6),
              Text(
                widget.product.category,
                style: theme.textTheme.labelSmall?.copyWith(color: Colors.grey),
              ),
              const SizedBox(height: 6),
              Text(
                widget.price,
                style: theme.textTheme.titleMedium?.copyWith(
                  color: theme.colorScheme.primary,
                ),
              ),
            ],
          ),
        ),
      ),
    );
  }
}
