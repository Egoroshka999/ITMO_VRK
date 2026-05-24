import 'package:flutter/material.dart';
import 'package:strela/data/api_client.dart';
import 'package:strela/widgets/pages/order_details_page.dart';

class PurchaseHistoryPage extends StatefulWidget {
  const PurchaseHistoryPage({super.key});

  @override
  State<PurchaseHistoryPage> createState() => _PurchaseHistoryPageState();
}

class _PurchaseHistoryPageState extends State<PurchaseHistoryPage> {
  late Future<List<OrderDto>> _future;

  @override
  void initState() {
    super.initState();
    _future = _load();
  }

  Future<List<OrderDto>> _load() async {
    final api = await ApiClient.create();
    return api.getOrders();
  }

  Future<void> _refresh() async {
    final next = _load();
    setState(() => _future = next);
    await next;
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(title: const Text('Заказы')),
      body: RefreshIndicator(
        onRefresh: _refresh,
        child: FutureBuilder<List<OrderDto>>(
          future: _future,
          builder: (context, snapshot) {
            if (snapshot.connectionState == ConnectionState.waiting) {
              return const Center(child: CircularProgressIndicator());
            }

            if (snapshot.hasError) {
              return _emptyState(
                context,
                icon: Icons.receipt_long_outlined,
                title: 'Не удалось загрузить заказы',
                subtitle: snapshot.error.toString(),
              );
            }

            final items = snapshot.data ?? const <OrderDto>[];
            if (items.isEmpty) {
              return _emptyState(
                context,
                icon: Icons.shopping_bag_outlined,
                title: 'Заказов пока нет',
                subtitle:
                    'Оформленные заказы и их статусы будут показаны здесь.',
              );
            }

            return ListView.separated(
              padding: const EdgeInsets.all(16),
              itemCount: items.length,
              separatorBuilder: (_, __) => const SizedBox(height: 12),
              itemBuilder: (context, index) =>
                  _orderCard(context, items[index]),
            );
          },
        ),
      ),
    );
  }

  Widget _orderCard(BuildContext context, OrderDto order) {
    final theme = Theme.of(context);
    final statusColor = _statusColor(order.status);
    final title = _orderTitle(order);

    return Card(
      child: InkWell(
        borderRadius: BorderRadius.circular(12),
        onTap: () {
          Navigator.of(context).push(
            MaterialPageRoute(builder: (_) => OrderDetailsPage(order: order)),
          );
        },
        child: Padding(
          padding: const EdgeInsets.all(16),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Row(
                children: [
                  Expanded(
                    child: Text(
                      'Заказ №${order.id}',
                      style: theme.textTheme.titleMedium?.copyWith(
                        fontWeight: FontWeight.w700,
                      ),
                    ),
                  ),
                  const SizedBox(width: 12),
                  _statusPill(order.status, statusColor),
                ],
              ),
              const SizedBox(height: 8),
              Text(
                title,
                maxLines: 2,
                overflow: TextOverflow.ellipsis,
                style: theme.textTheme.bodyLarge,
              ),
              const SizedBox(height: 10),
              Text(
                order.pharmacyName,
                style: theme.textTheme.bodyMedium?.copyWith(
                  fontWeight: FontWeight.w600,
                ),
              ),
              const SizedBox(height: 4),
              Text(
                order.pharmacyAddress,
                maxLines: 2,
                overflow: TextOverflow.ellipsis,
                style: theme.textTheme.bodyMedium?.copyWith(
                  color: Colors.white60,
                ),
              ),
              const SizedBox(height: 14),
              Row(
                children: [
                  Expanded(
                    child: _meta(
                      context,
                      icon: Icons.calendar_today_outlined,
                      label: _formatDate(order.createdAt),
                    ),
                  ),
                  const SizedBox(width: 12),
                  Expanded(
                    child: _meta(
                      context,
                      icon: Icons.inventory_2_outlined,
                      label: _itemsLabel(order),
                    ),
                  ),
                ],
              ),
              const SizedBox(height: 14),
              Row(
                children: [
                  Text(
                    _formatMoney(order.totalAmount),
                    style: theme.textTheme.titleLarge?.copyWith(
                      fontWeight: FontWeight.w800,
                    ),
                  ),
                  const Spacer(),
                  const Icon(Icons.chevron_right),
                ],
              ),
            ],
          ),
        ),
      ),
    );
  }

  Widget _emptyState(
    BuildContext context, {
    required IconData icon,
    required String title,
    required String subtitle,
  }) {
    final theme = Theme.of(context);
    return ListView(
      padding: const EdgeInsets.all(24),
      children: [
        const SizedBox(height: 80),
        Icon(icon, size: 56, color: Colors.white.withValues(alpha: .5)),
        const SizedBox(height: 16),
        Text(
          title,
          textAlign: TextAlign.center,
          style: theme.textTheme.titleMedium,
        ),
        const SizedBox(height: 8),
        Text(
          subtitle,
          textAlign: TextAlign.center,
          style: theme.textTheme.bodyMedium?.copyWith(color: Colors.white60),
        ),
      ],
    );
  }

  Widget _statusPill(String status, Color color) {
    return Container(
      padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 6),
      decoration: BoxDecoration(
        color: color.withValues(alpha: .14),
        borderRadius: BorderRadius.circular(999),
      ),
      child: Text(
        _statusLabel(status),
        style: TextStyle(color: color, fontWeight: FontWeight.w600),
      ),
    );
  }

  Widget _meta(
    BuildContext context, {
    required IconData icon,
    required String label,
  }) {
    return Row(
      children: [
        Icon(icon, size: 16, color: Colors.white54),
        const SizedBox(width: 6),
        Expanded(
          child: Text(
            label,
            style: Theme.of(
              context,
            ).textTheme.bodySmall?.copyWith(color: Colors.white70),
          ),
        ),
      ],
    );
  }

  String _orderTitle(OrderDto order) {
    if (order.items.isEmpty) return order.productName;
    final names = order.items.map((item) {
      if (item.quantity > 1) return '${item.productName} x${item.quantity}';
      return item.productName;
    }).toList();
    if (names.length <= 2) return names.join(', ');
    return '${names.take(2).join(', ')} и еще ${names.length - 2}';
  }

  String _itemsLabel(OrderDto order) {
    final count = order.items.fold<int>(0, (sum, item) => sum + item.quantity);
    if (count == 0) return '1 товар';
    return '$count шт.';
  }

  Color _statusColor(String status) {
    switch (status) {
      case 'completed':
      case 'reserved':
      case 'ready_for_pickup':
        return const Color(0xFF9FE870);
      case 'rejected':
      case 'cancelled':
        return Colors.redAccent;
      default:
        return Colors.orangeAccent;
    }
  }

  String _statusLabel(String status) {
    switch (status) {
      case 'reserved':
        return 'Зарезервирован';
      case 'ready_for_pickup':
        return 'Готов к выдаче';
      case 'identity_check':
        return 'Проверка';
      case 'completed':
        return 'Завершён';
      case 'rejected':
        return 'Отклонён';
      case 'cancelled':
        return 'Отменён';
      default:
        return status;
    }
  }

  String _formatMoney(int amount) {
    final rubles = amount / 100;
    return '${rubles.toStringAsFixed(2)} ₽';
  }

  String _formatDate(DateTime value) {
    String two(int n) => n.toString().padLeft(2, '0');
    return '${two(value.day)}.${two(value.month)}.${value.year}';
  }
}
