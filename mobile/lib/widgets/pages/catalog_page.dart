import 'dart:async';

import 'package:flutter/material.dart';
import 'package:strela/data/api_client.dart';
import 'package:strela/widgets/components/category.dart';
import 'package:strela/widgets/components/product_card.dart';
import 'package:strela/widgets/components/search_bar.dart';
import 'package:strela/widgets/data/category_data.dart';
import 'package:strela/widgets/pages/product_details_page.dart';

class CatalogPage extends StatefulWidget {
  const CatalogPage({super.key});

  @override
  State<CatalogPage> createState() => _CatalogPageState();
}

class _CatalogPageState extends State<CatalogPage> {
  final ScrollController _scrollController = ScrollController();

  ApiClient? _api;
  Timer? _searchDebounce;
  String _query = '';
  String _selectedCategory = categories.first['name'] as String;
  List<ProductDto> _products = [];
  bool _loading = true;
  bool _loadingMore = false;
  bool _hasMore = true;
  int _offset = 0;
  static const int _limit = 20;

  @override
  void initState() {
    super.initState();
    _initApi();
    _scrollController.addListener(_onScroll);
  }

  @override
  void dispose() {
    _scrollController.dispose();
    _searchDebounce?.cancel();
    super.dispose();
  }

  Future<void> _initApi() async {
    _api = await ApiClient.create();
    if (!mounted) return;
    await _reloadProducts();
  }

  void _onScroll() {
    if (_scrollController.position.pixels >=
        _scrollController.position.maxScrollExtent - 240) {
      _loadProducts();
    }
  }

  Future<void> _reloadProducts() async {
    setState(() {
      _products = [];
      _offset = 0;
      _hasMore = true;
      _loading = true;
    });
    await _loadProducts(resetLoadingFlag: true);
  }

  Future<void> _loadProducts({bool resetLoadingFlag = false}) async {
    if (_api == null || !_hasMore) return;
    if (!resetLoadingFlag && (_loadingMore || _loading)) return;

    setState(() {
      if (!resetLoadingFlag) {
        _loadingMore = true;
      }
    });

    try {
      final items = await _api!.getProducts(
        limit: _limit,
        offset: _offset,
        category: _selectedCategory,
        search: _query,
      );

      if (!mounted) return;
      setState(() {
        _products.addAll(items);
        _offset += items.length;
        _hasMore = items.length == _limit;
      });
    } catch (e) {
      if (!mounted) return;
      ScaffoldMessenger.of(context).showSnackBar(
        SnackBar(content: Text('Не удалось загрузить товары: $e')),
      );
    } finally {
      if (mounted) {
        setState(() {
          _loading = false;
          _loadingMore = false;
        });
      }
    }
  }

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context).copyWith(
      colorScheme: ColorScheme.fromSeed(
        seedColor: const Color(0xFFFF8C00),
        brightness: Brightness.dark,
      ),
      cardTheme: CardThemeData(
        color: const Color(0xFF1A1C1E),
        shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(20)),
        elevation: 0,
      ),
    );

    return Theme(
      data: theme,
      child: Scaffold(
        body: SafeArea(
          child: RefreshIndicator(
            onRefresh: _reloadProducts,
            child: CustomScrollView(
              controller: _scrollController,
              slivers: [
                SliverToBoxAdapter(
                  child: Padding(
                    padding: const EdgeInsets.fromLTRB(16, 8, 16, 4),
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        Text(
                          'Каталог',
                          style: theme.textTheme.headlineMedium?.copyWith(
                            fontWeight: FontWeight.w700,
                          ),
                        ),
                        const SizedBox(height: 8),
                        Text(
                          'Подборка товаров по категории с быстрым поиском.',
                          style: theme.textTheme.bodyMedium?.copyWith(
                            color: Colors.white60,
                          ),
                        ),
                      ],
                    ),
                  ),
                ),
                SliverToBoxAdapter(
                  child: SearchBarField(
                    hint: 'Поиск по категории',
                    onChanged: (v) {
                      _searchDebounce?.cancel();
                      _searchDebounce = Timer(
                        const Duration(milliseconds: 350),
                        () {
                          if (!mounted) return;
                          setState(() => _query = v);
                          _reloadProducts();
                        },
                      );
                    },
                  ),
                ),
                SliverToBoxAdapter(
                  child: SizedBox(
                    height: 168,
                    child: ListView.separated(
                      padding: const EdgeInsets.fromLTRB(16, 12, 16, 16),
                      scrollDirection: Axis.horizontal,
                      itemBuilder: (context, index) {
                        final category = categories[index];
                        final name = category['name'] as String;
                        return SizedBox(
                          width: 154,
                          child: CategoryTile(
                            name: name,
                            icon: category['icon'] as IconData,
                            active: _selectedCategory == name,
                            onTap: () {
                              if (_selectedCategory == name) return;
                              setState(() => _selectedCategory = name);
                              _reloadProducts();
                            },
                          ),
                        );
                      },
                      separatorBuilder: (_, __) => const SizedBox(width: 12),
                      itemCount: categories.length,
                    ),
                  ),
                ),
                SliverToBoxAdapter(
                  child: Padding(
                    padding: const EdgeInsets.fromLTRB(16, 0, 16, 12),
                    child: Row(
                      children: [
                        Text(
                          _selectedCategory,
                          style: theme.textTheme.titleLarge?.copyWith(
                            fontWeight: FontWeight.w700,
                          ),
                        ),
                        const Spacer(),
                        Text(
                          '${_products.length} товаров',
                          style: theme.textTheme.bodySmall?.copyWith(
                            color: Colors.white54,
                          ),
                        ),
                      ],
                    ),
                  ),
                ),
                if (_loading)
                  const SliverFillRemaining(
                    hasScrollBody: false,
                    child: Center(child: CircularProgressIndicator()),
                  )
                else if (_products.isEmpty)
                  SliverFillRemaining(
                    hasScrollBody: false,
                    child: Center(
                      child: Padding(
                        padding: const EdgeInsets.all(24),
                        child: Text(
                          'В этой категории пока нет товаров по текущему запросу.',
                          textAlign: TextAlign.center,
                          style: theme.textTheme.bodyLarge?.copyWith(
                            color: Colors.white60,
                          ),
                        ),
                      ),
                    ),
                  )
                else
                  SliverPadding(
                    padding: const EdgeInsets.fromLTRB(12, 0, 12, 16),
                    sliver: SliverGrid(
                      gridDelegate:
                          const SliverGridDelegateWithFixedCrossAxisCount(
                            crossAxisCount: 2,
                            mainAxisSpacing: 12,
                            crossAxisSpacing: 12,
                            childAspectRatio: .78,
                          ),
                      delegate: SliverChildBuilderDelegate((context, index) {
                        if (index >= _products.length) {
                          return const Center(
                            child: CircularProgressIndicator(strokeWidth: 2),
                          );
                        }

                        final product = _products[index];
                        return ProductCard(
                          product: product,
                          price: product.requiresPrescription
                              ? 'По рецепту'
                              : '69',
                          onTap: () {
                            if (product.id == null) return;
                            Navigator.of(context).push(
                              MaterialPageRoute(
                                builder: (_) => ProductDetailsPage(
                                  productId: product.id!,
                                  initialProduct: product,
                                ),
                              ),
                            );
                          },
                        );
                      }, childCount: _products.length + (_loadingMore ? 2 : 0)),
                    ),
                  ),
              ],
            ),
          ),
        ),
      ),
    );
  }
}
