import 'package:flutter/material.dart';
import 'package:strela/data/api_client.dart';

class FavoritesScope extends StatefulWidget {
  const FavoritesScope({super.key, required this.child});
  final Widget child;

  static FavoritesController? watch(BuildContext context) =>
      context.dependOnInheritedWidgetOfExactType<_FavoritesInherited>()?.notifier;

  static FavoritesController? read(BuildContext context) =>
      (context.getElementForInheritedWidgetOfExactType<_FavoritesInherited>()?.widget
              as _FavoritesInherited?)
          ?.notifier;

  @override
  State<FavoritesScope> createState() => _FavoritesScopeState();
}

class _FavoritesScopeState extends State<FavoritesScope> {
  final FavoritesController _controller = FavoritesController();

  @override
  void initState() {
    super.initState();
    _controller.load();
  }

  @override
  Widget build(BuildContext context) =>
      _FavoritesInherited(notifier: _controller, child: widget.child);
}

class _FavoritesInherited extends InheritedNotifier<FavoritesController> {
  const _FavoritesInherited({required super.notifier, required super.child, super.key});
}

class FavoritesController extends ChangeNotifier {
  final Map<int, ProductDto> _items = {};
  bool _loading = false;
  bool _loaded = false;
  String? _error;
  Future<ApiClient>? _apiFuture;

  bool get isLoading => _loading;
  bool get isLoaded => _loaded;
  String? get error => _error;
  List<ProductDto> get favorites => _items.values.toList(growable: false);

  bool isFavorite(int? id) => id != null && _items.containsKey(id);

  Future<ApiClient> _api() async {
    _apiFuture ??= ApiClient.create();
    return _apiFuture!;
  }

  Future<void> load() async {
    if (_loading || _loaded) return;
    _loading = true;
    _error = null;
    notifyListeners();

    try {
      final api = await _api();
      final list = await api.getFavoriteProducts();
      _items
        ..clear()
        ..addEntries(list.where((p) => p.id != null).map((p) => MapEntry(p.id!, p)));
      _loaded = true;
    } catch (e) {
      _error = e.toString();
    } finally {
      _loading = false;
      notifyListeners();
    }
  }

  Future<void> add(ProductDto product) async {
    final id = product.id;
    if (id == null) throw Exception('Нет ID продукта');
    if (_items.containsKey(id)) return;

    _items[id] = product;
    notifyListeners();

    try {
      final api = await _api();
      await api.addToFavorites(id);
    } catch (e) {
      _items.remove(id);
      _error = e.toString();
      notifyListeners();
      rethrow;
    }
  }

  Future<void> remove(int id) async {
    final prev = _items.remove(id);
    if (prev == null) return;
    notifyListeners();

    try {
      final api = await _api();
      await api.removeFromFavorites(id);
    } catch (e) {
      _items[id] = prev;
      _error = e.toString();
      notifyListeners();
      rethrow;
    }
  }

  Future<void> toggle(ProductDto product) async {
    final id = product.id;
    if (id == null) throw Exception('Нет ID продукта');
    if (isFavorite(id)) {
      await remove(id);
    } else {
      await add(product);
    }
  }
}
