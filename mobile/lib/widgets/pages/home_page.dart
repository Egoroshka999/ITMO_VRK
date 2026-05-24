import 'package:flutter/material.dart';
import 'package:strela/widgets/components/product_card.dart';
import 'package:strela/widgets/pages/pharmacy_picker_page.dart';
import 'package:strela/widgets/pages/product_details_page.dart';

import '../../core/pharmacy_scope.dart';
import '../../data/api_client.dart';
import '../components/search_bar.dart'; // Импортируем компонент выбора города

class HomePage extends StatefulWidget {
  const HomePage({super.key});
  @override
  State<HomePage> createState() => _HomePageState();
}

class _HomePageState extends State<HomePage> {
  ApiClient? _api;

  final _scrollController = ScrollController();
  String _q = '';
  final List<ProductDto> _products = [];
  bool _isLoading = false;
  bool _hasMore = true;
  int _offset = 0;
  final int _limit = 10;

  @override
  void initState() {
    super.initState();
    _initApi();
    _scrollController.addListener(_onScroll);
  }

  Future<void> _initApi() async {
    _api = await ApiClient.create(); // дожидаемся создания
    if (mounted) {
      await _loadProducts();
    }
  }

  @override
  void dispose() {
    _scrollController.dispose();
    super.dispose();
  }

  Future<void> _openPharmacyPicker() async {
    // Покажем полноэкранный выбор через твой PharmacySelector
    final selected = await Navigator.of(context).push<PharmacyDto>(
      MaterialPageRoute(builder: (_) => const PharmacyPickerPage()),
    );
    if (!mounted) return;
    if (selected != null) {
      await PharmacyScope.select(
        context,
        PharmacySelection(
          id: selected.id,
          name: selected.name,
          city: selected.city,
          address: selected.address,
        ),
      );
      setState(() {}); // чтоб заголовок обновился
    }
  }

  Future<void> _loadProducts() async {
    if (_api == null || _isLoading || !_hasMore) return;
    setState(() => _isLoading = true);

    try {
      final newProducts = await _api!.getProducts(
        limit: _limit,
        offset: _offset,
      );
      setState(() {
        _products.addAll(newProducts);
        _offset += newProducts.length;
        _hasMore = newProducts.length == _limit;
      });
    } catch (e) {
      debugPrint('Ошибка загрузки продуктов: $e');
      if (mounted) {
        ScaffoldMessenger.of(context).showSnackBar(
          SnackBar(content: Text('Ошибка загрузки: $e')),
        );
      }
    } finally {
      if (mounted) setState(() => _isLoading = false);
    }
  }

  void _onScroll() {
    if (_scrollController.position.pixels >=
        _scrollController.position.maxScrollExtent - 200) {
      _loadProducts();
    }
  }

  @override
  Widget build(BuildContext context) {
    final sel = PharmacyScope.watch(context);
    final city = sel?.city ?? 'Город не выбран';
    final addr = sel?.address ?? 'Выберите аптеку';

    final theme = Theme.of(context).copyWith(
      colorScheme: ColorScheme.fromSeed(
        seedColor: const Color(0xFFFF8C00),
        brightness: Brightness.dark,
      ),
      cardTheme: CardThemeData(
        color: const Color(0xFF1A1C1E),
        shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(16)),
        elevation: 0,
      ),
    );

    return Theme(
      data: theme,
      child: Scaffold(
        body: NestedScrollView(
          headerSliverBuilder: (context, _) => [
            // Шапка с адресом: прячется при скролле вниз, возвращается при скролле вверх
            SliverAppBar(
              backgroundColor: const Color(0xFF111113),
              surfaceTintColor: Colors.transparent,
              elevation: 0,
              shadowColor: Colors.transparent,
              floating: true,
              snap: true,
              centerTitle: false,
              titleSpacing: 16,
              title: GestureDetector(
                onTap: _openPharmacyPicker,
                child: Row(
                  children: [
                    const Icon(Icons.location_on_outlined, size: 20),
                    const SizedBox(width: 6),
                    Expanded(
                      child: Column(
                        crossAxisAlignment: CrossAxisAlignment.start,
                        children: [
                          Text(
                            city,
                            maxLines: 1,
                            overflow: TextOverflow.ellipsis,
                            style: const TextStyle(
                              fontSize: 14,
                              fontWeight: FontWeight.w600,
                            ),
                          ),
                          Text(
                            addr,
                            maxLines: 1,
                            overflow: TextOverflow.ellipsis,
                            style: const TextStyle(
                              fontSize: 12,
                              color: Colors.grey,
                            ),
                          ),
                        ],
                      ),
                    ),
                    const SizedBox(width: 6),
                    const Icon(Icons.keyboard_arrow_down_rounded),
                  ],
                ),
              ),
              actions: [
                // IconButton(onPressed: () {}, icon: const Icon(Icons.local_fire_department_outlined)), // "Скидки 🔥"
                // IconButton(onPressed: () {}, icon: const Icon(Icons.notifications_none_rounded)),
              ],
            ),

            // Поисковая строка — закрепляем под аппбаром
            // ПОИСК — всегда под статус-баром и pinned
            SliverAppBar(
              pinned: true,
              automaticallyImplyLeading: false,
              backgroundColor: const Color(0xFF111113),
              toolbarHeight: 64,
              flexibleSpace: SafeArea(
                bottom: false,
                child: SearchBarField(onChanged: (v) => setState(() => _q = v)),
              ),
            ),

            // // Категории — горизонтальные чипы
            // SliverToBoxAdapter(
            //   child: SizedBox(
            //     height: 46,
            //     child: ListView.separated(
            //       padding: const EdgeInsets.symmetric(horizontal: 12),
            //       scrollDirection: Axis.horizontal,
            //       itemBuilder: (_, i) {
            //         final c = _cats[i];
            //         final active = _cat == c;
            //         return ChoiceChip(
            //           label: Text(c),
            //           selected: active,
            //           onSelected: (_) => setState(() => _cat = c),
            //           shape: StadiumBorder(
            //             side: BorderSide(color: active ? theme.colorScheme.primary : const Color(0xFF2A2C2E)),
            //           ),
            //           selectedColor: theme.colorScheme.primary.withOpacity(.15),
            //           backgroundColor: const Color(0xFF1A1C1E),
            //           labelStyle: TextStyle(color: active ? theme.colorScheme.primary : Colors.white),
            //         );
            //       },
            //       separatorBuilder: (_, __) => const SizedBox(width: 8),
            //       itemCount: _cats.length,
            //     ),
            //   ),
            // ),
            // const SliverToBoxAdapter(child: SizedBox(height: 8)),
          ],

          // Каталог
          body: RefreshIndicator(
            onRefresh: () async {
              setState(() {
                _products.clear();
                _offset = 0;
                _hasMore = true;
              });
              await _loadProducts();
            },
            child: GridView.builder(
              controller: _scrollController,
              padding: const EdgeInsets.fromLTRB(12, 8, 12, 12),
              gridDelegate: const SliverGridDelegateWithFixedCrossAxisCount(
                crossAxisCount: 2,
                mainAxisSpacing: 12,
                crossAxisSpacing: 12,
                childAspectRatio: .78,
              ),
              itemCount: _products.length + (_isLoading ? 2 : 0),
              itemBuilder: (_, i) {
                if (i >= _products.length) {
                  return const Center(
                    child: CircularProgressIndicator(strokeWidth: 2),
                  );
                }
                final p = _products[i];
                final matchesQuery = p.name.toLowerCase().contains(
                  _q.toLowerCase(),
                );
                if (_q.isNotEmpty && !matchesQuery) {
                  return const SizedBox.shrink();
                }

                return ProductCard(
                  product: p,
                  price: '69 ₽',
                  onTap: () {
                    if (p.id == null) {
                      ScaffoldMessenger.of(context).showSnackBar(
                        const SnackBar(
                          content: Text(
                            'Не удалось открыть товар: нет ID',
                          ),
                        ),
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
            ),
          ),
        ),
      ),
    );
  }
}
