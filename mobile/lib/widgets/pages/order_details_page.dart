import 'package:flutter/material.dart';
import 'package:strela/data/api_client.dart';

class OrderDetailsPage extends StatelessWidget {
  const OrderDetailsPage({super.key, required this.order});

  final OrderDto order;

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    final statusColor = _statusColor(order.status);

    return Scaffold(
      appBar: AppBar(title: Text('Заказ №${order.id}')),
      body: ListView(
        padding: const EdgeInsets.all(16),
        children: [
          Card(
            child: Padding(
              padding: const EdgeInsets.all(16),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Row(
                    children: [
                      Expanded(
                        child: Text(
                          'Статус заказа',
                          style: theme.textTheme.titleMedium?.copyWith(
                            fontWeight: FontWeight.w700,
                          ),
                        ),
                      ),
                      _statusPill(order.status, statusColor),
                    ],
                  ),
                  const SizedBox(height: 14),
                  _infoRow(
                    Icons.local_pharmacy_outlined,
                    order.pharmacyName,
                    order.pharmacyAddress,
                  ),
                  const SizedBox(height: 12),
                  _infoRow(
                    Icons.calendar_today_outlined,
                    'Создан',
                    _formatDate(order.createdAt),
                  ),
                  const SizedBox(height: 12),
                  _infoRow(
                    Icons.payments_outlined,
                    'Сумма',
                    _formatMoney(order.totalAmount),
                  ),
                ],
              ),
            ),
          ),
          const SizedBox(height: 12),
          Text('Состав заказа', style: theme.textTheme.titleMedium),
          const SizedBox(height: 8),
          ...order.items.map(
            (item) => Padding(
              padding: const EdgeInsets.only(bottom: 10),
              child: _orderItem(context, item),
            ),
          ),
        ],
      ),
    );
  }

  Widget _orderItem(BuildContext context, OrderItemDto item) {
    final theme = Theme.of(context);
    return Card(
      child: Padding(
        padding: const EdgeInsets.all(14),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Row(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Expanded(
                  child: Text(
                    item.productName,
                    style: theme.textTheme.titleSmall?.copyWith(
                      fontWeight: FontWeight.w700,
                    ),
                  ),
                ),
                Text('x${item.quantity}', style: theme.textTheme.titleSmall),
              ],
            ),
            const SizedBox(height: 6),
            Text(
              item.requiresPrescription
                  ? 'Рецептурный препарат'
                  : 'Без рецепта',
              style: theme.textTheme.bodySmall?.copyWith(color: Colors.white60),
            ),
            if (item.prescriptionComment.isNotEmpty) ...[
              const SizedBox(height: 6),
              Text(
                item.prescriptionComment,
                style: theme.textTheme.bodySmall?.copyWith(
                  color: Colors.white60,
                ),
              ),
            ],
            const SizedBox(height: 10),
            Row(
              children: [
                Text(
                  _formatMoney(item.unitAmount),
                  style: theme.textTheme.bodySmall,
                ),
                const Spacer(),
                Text(
                  _formatMoney(item.lineAmount),
                  style: theme.textTheme.titleSmall?.copyWith(
                    fontWeight: FontWeight.w800,
                  ),
                ),
              ],
            ),
          ],
        ),
      ),
    );
  }

  Widget _infoRow(IconData icon, String title, String subtitle) {
    return Row(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Icon(icon, size: 18, color: Colors.white70),
        const SizedBox(width: 10),
        Expanded(
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Text(title),
              const SizedBox(height: 2),
              Text(subtitle, style: const TextStyle(color: Colors.white60)),
            ],
          ),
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

  static Color _statusColor(String status) {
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

  static String _statusLabel(String status) {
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

  static String _formatMoney(int amount) {
    final rubles = amount / 100;
    return '${rubles.toStringAsFixed(2)} ₽';
  }

  static String _formatDate(DateTime value) {
    String two(int n) => n.toString().padLeft(2, '0');
    return '${two(value.day)}.${two(value.month)}.${value.year}';
  }
}
