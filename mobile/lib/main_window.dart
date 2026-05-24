import 'package:flutter/material.dart';
import 'package:strela/core/cart_scope.dart';
import 'package:strela/widgets/pages/cart_page.dart';
import 'package:strela/widgets/pages/catalog_page.dart';
import 'package:strela/widgets/pages/home_page.dart';
import 'package:strela/widgets/pages/profile_page.dart';
import 'package:strela/widgets/pages/purchase_history_page.dart';

class MainWindow extends StatefulWidget {
  const MainWindow({super.key});

  @override
  State<MainWindow> createState() => _MainWindowState();
}

class _MainWindowState extends State<MainWindow> {
  int _currentIndex = 0;

  final List<Widget> _pages = const [
    HomePage(),
    CatalogPage(),
    CartPage(),
    PurchaseHistoryPage(),
    ProfilePage(),
  ];

  @override
  Widget build(BuildContext context) {
    final cart = CartScope.watch(context);
    final cartCount = cart?.totalQuantity ?? 0;

    return Scaffold(
      body: _pages[_currentIndex],
      bottomNavigationBar: BottomNavigationBar(
        currentIndex: _currentIndex,
        onTap: (index) => setState(() => _currentIndex = index),
        items: [
          const BottomNavigationBarItem(
            icon: Icon(Icons.home),
            label: 'Главная',
          ),
          const BottomNavigationBarItem(
            icon: Icon(Icons.manage_search),
            label: 'Каталог',
          ),
          BottomNavigationBarItem(
            icon: _CartIcon(count: cartCount),
            label: 'Корзина',
          ),
          const BottomNavigationBarItem(
            icon: Icon(Icons.shopping_bag_outlined),
            label: 'Заказы',
          ),
          const BottomNavigationBarItem(
            icon: Icon(Icons.person),
            label: 'Профиль',
          ),
        ],
        selectedItemColor: Colors.green,
        unselectedItemColor: Colors.grey,
        type: BottomNavigationBarType.fixed,
      ),
    );
  }
}

class _CartIcon extends StatelessWidget {
  const _CartIcon({required this.count});

  final int count;

  @override
  Widget build(BuildContext context) {
    return Stack(
      clipBehavior: Clip.none,
      children: [
        const Icon(Icons.shopping_cart_outlined),
        if (count > 0)
          Positioned(
            right: -8,
            top: -6,
            child: Container(
              padding: const EdgeInsets.symmetric(horizontal: 5, vertical: 1),
              decoration: BoxDecoration(
                color: Colors.green,
                borderRadius: BorderRadius.circular(999),
              ),
              child: Text(
                count > 99 ? '99+' : '$count',
                style: const TextStyle(
                  fontSize: 10,
                  color: Colors.black,
                  fontWeight: FontWeight.w700,
                ),
              ),
            ),
          ),
      ],
    );
  }
}
