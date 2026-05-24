import 'package:flutter/material.dart';
import 'package:strela/data/api_client.dart';

class CartScope extends StatefulWidget {
  const CartScope({super.key, required this.child});

  final Widget child;

  static CartController? watch(BuildContext context) =>
      context.dependOnInheritedWidgetOfExactType<_CartInherited>()?.notifier;

  static CartController? read(BuildContext context) =>
      (context.getElementForInheritedWidgetOfExactType<_CartInherited>()?.widget
              as _CartInherited?)
          ?.notifier;

  @override
  State<CartScope> createState() => _CartScopeState();
}

class _CartScopeState extends State<CartScope> {
  final CartController _controller = CartController();

  @override
  Widget build(BuildContext context) =>
      _CartInherited(notifier: _controller, child: widget.child);
}

class _CartInherited extends InheritedNotifier<CartController> {
  const _CartInherited({required super.notifier, required super.child});
}

class CartController extends ChangeNotifier {
  final Map<int, CartEntry> _items = {};

  List<CartEntry> get items => _items.values.toList(growable: false);
  bool get isEmpty => _items.isEmpty;
  int get lineCount => _items.length;
  int get totalQuantity =>
      _items.values.fold(0, (sum, entry) => sum + entry.quantity);
  int get totalAmount =>
      _items.values.fold(0, (sum, entry) => sum + entry.lineAmount);

  int quantityOf(int? productId) {
    if (productId == null) return 0;
    return _items[productId]?.quantity ?? 0;
  }

  void add(ProductDto product, {int quantity = 1}) {
    final id = product.id;
    if (id == null) return;
    final current = _items[id];
    if (current == null) {
      _items[id] = CartEntry(product: product, quantity: quantity.clamp(1, 99));
    } else {
      _items[id] = current.copyWith(
        quantity: (current.quantity + quantity).clamp(1, 99),
      );
    }
    notifyListeners();
  }

  void increment(int productId) {
    final current = _items[productId];
    if (current == null) return;
    _items[productId] = current.copyWith(
      quantity: (current.quantity + 1).clamp(1, 99),
    );
    notifyListeners();
  }

  void decrement(int productId) {
    final current = _items[productId];
    if (current == null) return;
    if (current.quantity <= 1) {
      _items.remove(productId);
    } else {
      _items[productId] = current.copyWith(quantity: current.quantity - 1);
    }
    notifyListeners();
  }

  void remove(int productId) {
    _items.remove(productId);
    notifyListeners();
  }

  void clear() {
    _items.clear();
    notifyListeners();
  }
}

class CartEntry {
  static const int defaultUnitAmount = 6900;

  final ProductDto product;
  final int quantity;

  const CartEntry({required this.product, required this.quantity});

  int get unitAmount => defaultUnitAmount;
  int get lineAmount => unitAmount * quantity;
  bool get requiresPrescription => product.requiresPrescription;

  CartEntry copyWith({int? quantity}) =>
      CartEntry(product: product, quantity: quantity ?? this.quantity);

  OrderCreateItemDto toOrderItem() =>
      OrderCreateItemDto(productId: product.id!, quantity: quantity);
}
