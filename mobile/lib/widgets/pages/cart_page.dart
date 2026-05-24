import 'package:flutter/material.dart';
import 'package:strela/core/cart_scope.dart';
import 'package:strela/core/pharmacy_scope.dart';
import 'package:strela/data/api_client.dart';
import 'package:strela/widgets/pages/identity_verification_page.dart';
import 'package:strela/widgets/pages/order_details_page.dart';

class CartPage extends StatefulWidget {
  const CartPage({super.key});

  @override
  State<CartPage> createState() => _CartPageState();
}

class _CartPageState extends State<CartPage> {
  bool _submitting = false;

  @override
  Widget build(BuildContext context) {
    final cart = CartScope.watch(context);
    final theme = Theme.of(context);
    final entries = cart?.items ?? const <CartEntry>[];

    return Scaffold(
      appBar: AppBar(title: const Text('Корзина')),
      body: entries.isEmpty
          ? _emptyState(context)
          : ListView.separated(
              padding: EdgeInsets.fromLTRB(
                16,
                16,
                16,
                160 + MediaQuery.of(context).padding.bottom,
              ),
              itemCount: entries.length,
              separatorBuilder: (_, __) => const SizedBox(height: 12),
              itemBuilder: (context, index) => _cartItem(theme, entries[index]),
            ),
      bottomNavigationBar: entries.isEmpty ? null : _checkoutBar(context),
    );
  }

  Widget _emptyState(BuildContext context) {
    final theme = Theme.of(context);
    return ListView(
      padding: const EdgeInsets.all(24),
      children: [
        const SizedBox(height: 96),
        Icon(
          Icons.shopping_cart_outlined,
          size: 64,
          color: Colors.white.withValues(alpha: .45),
        ),
        const SizedBox(height: 16),
        Text(
          'Корзина пуста',
          textAlign: TextAlign.center,
          style: theme.textTheme.titleMedium,
        ),
        const SizedBox(height: 8),
        Text(
          'Добавьте препараты из каталога, чтобы оформить один заказ с несколькими позициями.',
          textAlign: TextAlign.center,
          style: theme.textTheme.bodyMedium?.copyWith(color: Colors.white60),
        ),
      ],
    );
  }

  Widget _cartItem(ThemeData theme, CartEntry entry) {
    final cart = CartScope.read(context);
    final productId = entry.product.id;

    return Card(
      child: Padding(
        padding: const EdgeInsets.all(14),
        child: Row(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Container(
              width: 56,
              height: 56,
              decoration: BoxDecoration(
                color: const Color(0xFF232428),
                borderRadius: BorderRadius.circular(12),
              ),
              child: const Icon(Icons.medical_services_outlined),
            ),
            const SizedBox(width: 12),
            Expanded(
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Text(entry.product.name, style: theme.textTheme.titleSmall),
                  const SizedBox(height: 4),
                  Text(
                    entry.requiresPrescription
                        ? 'Рецептурный препарат'
                        : 'Без рецепта',
                    style: theme.textTheme.bodySmall?.copyWith(
                      color: Colors.white60,
                    ),
                  ),
                  const SizedBox(height: 10),
                  Row(
                    children: [
                      _qtyButton(Icons.remove, () {
                        if (productId != null) cart?.decrement(productId);
                      }),
                      SizedBox(
                        width: 44,
                        child: Text(
                          '${entry.quantity}',
                          textAlign: TextAlign.center,
                          style: theme.textTheme.titleMedium,
                        ),
                      ),
                      _qtyButton(Icons.add, () {
                        if (productId != null) cart?.increment(productId);
                      }),
                      const Spacer(),
                      Text(
                        _formatMoney(entry.lineAmount),
                        style: theme.textTheme.titleSmall?.copyWith(
                          fontWeight: FontWeight.w800,
                        ),
                      ),
                    ],
                  ),
                ],
              ),
            ),
            IconButton(
              tooltip: 'Удалить',
              onPressed: productId == null
                  ? null
                  : () => cart?.remove(productId),
              icon: const Icon(Icons.delete_outline),
            ),
          ],
        ),
      ),
    );
  }

  Widget _qtyButton(IconData icon, VoidCallback onPressed) {
    return SizedBox.square(
      dimension: 36,
      child: IconButton.filledTonal(
        padding: EdgeInsets.zero,
        onPressed: onPressed,
        icon: Icon(icon, size: 18),
      ),
    );
  }

  Widget _checkoutBar(BuildContext context) {
    final cart = CartScope.watch(context)!;
    final pharmacy = PharmacyScope.watch(context);

    return SafeArea(
      top: false,
      child: Container(
        padding: const EdgeInsets.fromLTRB(16, 12, 16, 16),
        decoration: const BoxDecoration(
          color: Color(0xFF1A1C1E),
          border: Border(top: BorderSide(color: Color(0xFF2B2D31))),
        ),
        child: Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text(
              pharmacy == null
                  ? 'Выберите аптеку на главном экране'
                  : '${pharmacy.name}\n${pharmacy.address}',
              maxLines: 2,
              overflow: TextOverflow.ellipsis,
              style: Theme.of(
                context,
              ).textTheme.bodySmall?.copyWith(color: Colors.white70),
            ),
            const SizedBox(height: 10),
            Row(
              children: [
                Expanded(
                  child: Text(
                    '${cart.totalQuantity} шт.  ${_formatMoney(cart.totalAmount)}',
                    style: Theme.of(context).textTheme.titleMedium?.copyWith(
                      fontWeight: FontWeight.w800,
                    ),
                  ),
                ),
                FilledButton.icon(
                  onPressed: _submitting ? null : _submit,
                  icon: _submitting
                      ? const SizedBox(
                          width: 18,
                          height: 18,
                          child: CircularProgressIndicator(strokeWidth: 2),
                        )
                      : const Icon(Icons.shopping_bag_outlined),
                  label: const Text('Оформить'),
                ),
              ],
            ),
          ],
        ),
      ),
    );
  }

  Future<void> _submit() async {
    final cart = CartScope.read(context);
    final pharmacy = PharmacyScope.read(context);
    if (cart == null || cart.isEmpty) return;
    if (pharmacy == null) {
      ScaffoldMessenger.of(
        context,
      ).showSnackBar(const SnackBar(content: Text('Сначала выберите аптеку')));
      return;
    }

    setState(() => _submitting = true);
    try {
      final api = await ApiClient.create();
      final order = await api.createOrder(
        items: cart.items.map((entry) => entry.toOrderItem()).toList(),
        pharmacyId: pharmacy.id,
        pharmacyName: pharmacy.name,
        pharmacyAddress: pharmacy.address,
      );
      if (!mounted) return;

      if (order.status == 'rejected') {
        final goVerify = await showDialog<bool>(
          context: context,
          builder: (context) => AlertDialog(
            title: const Text('Нужна идентификация'),
            content: const Text(
              'В заказе есть рецептурный препарат. Для оформления необходимо подтвердить личность.',
            ),
            actions: [
              TextButton(
                onPressed: () => Navigator.pop(context, false),
                child: const Text('Позже'),
              ),
              FilledButton(
                onPressed: () => Navigator.pop(context, true),
                child: const Text('Пройти'),
              ),
            ],
          ),
        );
        if (goVerify == true && mounted) {
          Navigator.of(context).push(
            MaterialPageRoute(builder: (_) => const IdentityVerificationPage()),
          );
        }
        return;
      }

      cart.clear();
      ScaffoldMessenger.of(
        context,
      ).showSnackBar(const SnackBar(content: Text('Заказ создан')));
      Navigator.of(
        context,
      ).push(MaterialPageRoute(builder: (_) => OrderDetailsPage(order: order)));
    } catch (e) {
      if (mounted) {
        ScaffoldMessenger.of(context).showSnackBar(
          SnackBar(content: Text('Не удалось оформить заказ: $e')),
        );
      }
    } finally {
      if (mounted) setState(() => _submitting = false);
    }
  }

  String _formatMoney(int amount) {
    final rubles = amount / 100;
    return '${rubles.toStringAsFixed(2)} ₽';
  }
}
