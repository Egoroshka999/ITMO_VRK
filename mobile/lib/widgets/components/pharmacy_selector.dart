import 'dart:async';
import 'dart:convert';

import 'package:crypto/crypto.dart';
import 'package:flutter/material.dart';
import 'package:flutter_map/flutter_map.dart';
import 'package:geocoding/geocoding.dart';
import 'package:geolocator/geolocator.dart';
import 'package:latlong2/latlong.dart';
import 'package:shared_preferences/shared_preferences.dart';

import '../../data/api_client.dart';

enum _PharmacyViewMode { list, map }

class _ResolvedPharmacy {
  const _ResolvedPharmacy({
    required this.pharmacy,
    required this.query,
    this.point,
  });

  final PharmacyDto pharmacy;
  final String query;
  final LatLng? point;
}

class PharmacySelector extends StatefulWidget {
  const PharmacySelector({
    super.key,
    required this.onSelected,
    this.initialSelection,
  });

  final void Function(PharmacyDto pharmacy) onSelected;
  final PharmacyDto? initialSelection;

  @override
  State<PharmacySelector> createState() => _PharmacySelectorState();
}

class _PharmacySelectorState extends State<PharmacySelector> {
  static const _defaultCenter = LatLng(55.751244, 37.618423);
  static const _cachePrefix = 'pharmacy_geo_';

  late final Future<ApiClient> _apiFuture;
  final MapController _mapController = MapController();
  final TextEditingController _searchController = TextEditingController();

  List<PharmacyDto> _all = [];
  List<PharmacyDto> _filtered = [];
  List<_ResolvedPharmacy> _resolved = [];
  bool _loading = true;
  bool _resolving = false;
  String _error = '';
  String _query = '';
  _PharmacyViewMode _mode = _PharmacyViewMode.map;
  LatLng _mapCenter = _defaultCenter;
  double _mapZoom = 11;
  LatLng? _userPoint;
  PharmacyDto? _selected;

  @override
  void initState() {
    super.initState();
    _apiFuture = ApiClient.create();
    _load();
  }

  @override
  void dispose() {
    _searchController.dispose();
    super.dispose();
  }

  Future<void> _load() async {
    setState(() {
      _loading = true;
      _error = '';
    });

    try {
      final api = await _apiFuture;
      final items = await api.listPharmacies();

      if (!mounted) return;
      setState(() {
        _all = items;
        _selected = _resolveInitialSelection(items);
        _applyFilter();
      });

      unawaited(_prepareMapData(items));
    } catch (e) {
      if (!mounted) return;
      setState(() => _error = 'Не удалось загрузить аптеки: $e');
    } finally {
      if (mounted) {
        setState(() => _loading = false);
      }
    }
  }

  Future<void> _prepareMapData(List<PharmacyDto> pharmacies) async {
    setState(() => _resolving = true);
    final resolved = await _resolvePharmacies(pharmacies);
    final initialFocus = await _resolveInitialFocus(resolved);

    if (!mounted) return;
    setState(() {
      _resolved = resolved;
      _mapCenter = initialFocus.center;
      _mapZoom = initialFocus.zoom;
      _userPoint = initialFocus.userPoint;
      _resolving = false;
    });

    _moveMap(_mapCenter, _mapZoom);
  }

  void _applyFilter() {
    final q = _query.trim().toLowerCase();
    if (q.isEmpty) {
      _filtered = List.of(_all);
      return;
    }

    _filtered = _all.where((p) {
      final name = p.name.toLowerCase();
      final city = p.city.toLowerCase();
      final addr = p.address.toLowerCase();
      return name.contains(q) ||
          city.contains(q) ||
          addr.contains(q) ||
          '${p.id ?? ''}'.contains(q);
    }).toList();
  }

  Future<List<_ResolvedPharmacy>> _resolvePharmacies(
    List<PharmacyDto> pharmacies,
  ) async {
    final resolved = <_ResolvedPharmacy>[];
    for (final pharmacy in pharmacies) {
      final query = _buildAddressQuery(pharmacy);
      final point = await _resolveAddress(query);
      resolved.add(
        _ResolvedPharmacy(pharmacy: pharmacy, query: query, point: point),
      );
    }
    return resolved;
  }

  Future<_InitialFocus> _resolveInitialFocus(
    List<_ResolvedPharmacy> resolved,
  ) async {
    final userPosition = await _determineUserPosition();
    if (userPosition != null) {
      return _InitialFocus(
        center: userPosition,
        zoom: 12.5,
        userPoint: userPosition,
      );
    }

    final firstResolved = _firstResolvedWithPoint(resolved);
    if (firstResolved != null && firstResolved.point != null) {
      return _InitialFocus(center: firstResolved.point!, zoom: 11.5);
    }

    final firstCity = _all.isNotEmpty ? _all.first.city.trim() : '';
    if (firstCity.isNotEmpty) {
      final cityPoint = await _resolveAddress(firstCity);
      if (cityPoint != null) {
        return _InitialFocus(center: cityPoint, zoom: 10.5);
      }
    }

    return const _InitialFocus(center: _defaultCenter, zoom: 10.5);
  }

  Future<LatLng?> _determineUserPosition() async {
    try {
      final serviceEnabled = await Geolocator.isLocationServiceEnabled();
      if (!serviceEnabled) return null;

      var permission = await Geolocator.checkPermission();
      if (permission == LocationPermission.denied) {
        permission = await Geolocator.requestPermission();
      }
      if (permission == LocationPermission.denied ||
          permission == LocationPermission.deniedForever) {
        return null;
      }

      final position = await Geolocator.getCurrentPosition();
      return LatLng(position.latitude, position.longitude);
    } catch (_) {
      return null;
    }
  }

  Future<LatLng?> _resolveAddress(String query) async {
    final trimmed = query.trim();
    if (trimmed.isEmpty) return null;

    final prefs = await SharedPreferences.getInstance();
    final cacheKey =
        '$_cachePrefix${sha1.convert(utf8.encode(trimmed)).toString()}';
    final cached = prefs.getString(cacheKey);
    if (cached != null) {
      try {
        final map = jsonDecode(cached) as Map<String, dynamic>;
        return LatLng(
          (map['lat'] as num).toDouble(),
          (map['lng'] as num).toDouble(),
        );
      } catch (_) {}
    }

    try {
      final locations = await locationFromAddress(trimmed);
      if (locations.isEmpty) return null;
      final point = LatLng(locations.first.latitude, locations.first.longitude);
      await prefs.setString(
        cacheKey,
        jsonEncode({'lat': point.latitude, 'lng': point.longitude}),
      );
      return point;
    } catch (_) {
      return null;
    }
  }

  String _buildAddressQuery(PharmacyDto pharmacy) {
    final parts = [pharmacy.address.trim(), pharmacy.city.trim(), 'Россия'];
    return parts.where((e) => e.isNotEmpty).join(', ');
  }

  void _moveMap(LatLng center, double zoom) {
    WidgetsBinding.instance.addPostFrameCallback((_) {
      if (!mounted) return;
      _mapController.move(center, zoom);
    });
  }

  Future<void> _searchOnMap() async {
    final raw = _searchController.text.trim();
    if (raw.isEmpty) return;

    setState(() {
      _query = raw;
      _applyFilter();
      _mode = _PharmacyViewMode.map;
    });

    _ResolvedPharmacy? localMatch;
    for (final item in _resolved) {
      final p = item.pharmacy;
      final haystack = '${p.name} ${p.city} ${p.address}'.toLowerCase();
      if (haystack.contains(raw.toLowerCase()) && item.point != null) {
        localMatch = item;
        break;
      }
    }

    if (localMatch != null && localMatch.point != null) {
      final match = localMatch;
      setState(() => _selected = match.pharmacy);
      _moveMap(match.point!, 14);
      return;
    }

    final geocoded = await _resolveAddress(raw);
    if (geocoded != null) {
      _moveMap(geocoded, 13);
      return;
    }

    if (!mounted) return;
    ScaffoldMessenger.of(context).showSnackBar(
      const SnackBar(content: Text('Не удалось найти город или адрес')),
    );
  }

  List<Marker> _buildPharmacyMarkers() {
    return _resolved.where((item) => item.point != null).map((item) {
      final isSelected =
          _selected?.id == item.pharmacy.id &&
          _selected?.address == item.pharmacy.address &&
          _selected?.city == item.pharmacy.city;

      return Marker(
        point: item.point!,
        width: 58,
        height: 72,
        child: GestureDetector(
          onTap: () {
            setState(() => _selected = item.pharmacy);
            _moveMap(item.point!, 15);
          },
          child: Column(
            children: [
              Container(
                padding: const EdgeInsets.symmetric(
                  horizontal: 10,
                  vertical: 6,
                ),
                decoration: BoxDecoration(
                  color: isSelected
                      ? const Color(0xFF9FE870)
                      : const Color(0xFF16351F),
                  borderRadius: BorderRadius.circular(16),
                  border: Border.all(
                    color: isSelected ? Colors.white : Colors.white24,
                  ),
                ),
                child: Icon(
                  Icons.local_pharmacy,
                  size: 18,
                  color: isSelected ? Colors.black : Colors.white,
                ),
              ),
              Container(
                width: 2,
                height: 18,
                color: isSelected ? const Color(0xFF9FE870) : Colors.white70,
              ),
            ],
          ),
        ),
      );
    }).toList();
  }

  Widget _buildMap() {
    final pharmacyMarkers = _buildPharmacyMarkers();
    final selectedResolved = _selected == null
        ? null
        : _findResolvedForSelected(_selected!);

    return Column(
      children: [
        Expanded(
          child: ClipRRect(
            borderRadius: BorderRadius.circular(24),
            child: FlutterMap(
              mapController: _mapController,
              options: MapOptions(
                initialCenter: _mapCenter,
                initialZoom: _mapZoom,
                minZoom: 4,
                maxZoom: 18,
              ),
              children: [
                TileLayer(
                  urlTemplate: 'https://tile.openstreetmap.org/{z}/{x}/{y}.png',
                  userAgentPackageName: 'com.example.strela',
                ),
                MarkerLayer(markers: pharmacyMarkers),
                if (_userPoint != null)
                  MarkerLayer(
                    markers: [
                      Marker(
                        point: _userPoint!,
                        width: 24,
                        height: 24,
                        child: Container(
                          decoration: BoxDecoration(
                            color: const Color(0xFF4FC3F7),
                            shape: BoxShape.circle,
                            border: Border.all(color: Colors.white, width: 3),
                          ),
                        ),
                      ),
                    ],
                  ),
              ],
            ),
          ),
        ),
        const SizedBox(height: 12),
        SafeArea(
          top: false,
          minimum: const EdgeInsets.only(bottom: 8),
          child: Column(
            mainAxisSize: MainAxisSize.min,
            children: [
              Align(
                alignment: Alignment.centerRight,
                child: Padding(
                  padding: const EdgeInsets.only(bottom: 8),
                  child: Text(
                    '© OpenStreetMap',
                    style: Theme.of(context).textTheme.bodySmall?.copyWith(
                      color: Colors.white54,
                      fontSize: 11,
                    ),
                  ),
                ),
              ),
              if (_resolving)
                const LinearProgressIndicator(minHeight: 2)
              else if (selectedResolved?.point != null)
                Card(
                  margin: EdgeInsets.zero,
                  child: ListTile(
                    leading: const Icon(Icons.place_outlined),
                    title: Text(_selected?.address ?? ''),
                    subtitle: Text(_selected?.city ?? ''),
                    trailing: FilledButton(
                      onPressed: _selected == null
                          ? null
                          : () => widget.onSelected(_selected!),
                      child: const Text('Выбрать'),
                    ),
                  ),
                )
              else
                const Padding(
                  padding: EdgeInsets.symmetric(vertical: 12),
                  child: Text(
                    'Часть аптек ещё не получила координаты. Можно выбрать нужную аптеку из списка.',
                    textAlign: TextAlign.center,
                  ),
                ),
            ],
          ),
        ),
      ],
    );
  }

  Widget _buildList() {
    if (_filtered.isEmpty) {
      return const Center(child: Text('Ничего не найдено'));
    }

    return RefreshIndicator(
      onRefresh: _load,
      child: ListView.separated(
        padding: const EdgeInsets.only(bottom: 16),
        itemCount: _filtered.length,
        separatorBuilder: (_, __) => const Divider(height: 1),
        itemBuilder: (context, i) {
          final p = _filtered[i];
          final isSelected =
              _selected?.id == p.id &&
              _selected?.address == p.address &&
              _selected?.city == p.city;
          return ListTile(
            title: Text(p.address),
            subtitle: Text(p.city),
            leading: Icon(
              isSelected ? Icons.check_circle : Icons.local_pharmacy,
              color: isSelected ? const Color(0xFF9FE870) : null,
            ),
            trailing: const Icon(Icons.chevron_right),
            onTap: () => widget.onSelected(p),
          );
        },
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    return Column(
      children: [
        Padding(
          padding: const EdgeInsets.fromLTRB(16, 12, 16, 8),
          child: TextField(
            controller: _searchController,
            textInputAction: TextInputAction.search,
            decoration: InputDecoration(
              prefixIcon: const Icon(Icons.search),
              hintText: 'Город, адрес или название аптеки',
              border: const OutlineInputBorder(),
              suffixIcon: IconButton(
                icon: const Icon(Icons.my_location_outlined),
                onPressed: _searchOnMap,
              ),
            ),
            onChanged: (v) {
              setState(() {
                _query = v;
                _applyFilter();
              });
            },
            onSubmitted: (_) => _searchOnMap(),
          ),
        ),
        Padding(
          padding: const EdgeInsets.symmetric(horizontal: 16),
          child: Row(
            children: [
              Expanded(
                child: SegmentedButton<_PharmacyViewMode>(
                  segments: const [
                    ButtonSegment(
                      value: _PharmacyViewMode.map,
                      icon: Icon(Icons.map_outlined),
                      label: Text('Карта'),
                    ),
                    ButtonSegment(
                      value: _PharmacyViewMode.list,
                      icon: Icon(Icons.view_list_outlined),
                      label: Text('Список'),
                    ),
                  ],
                  selected: {_mode},
                  onSelectionChanged: (value) {
                    setState(() => _mode = value.first);
                  },
                ),
              ),
            ],
          ),
        ),
        const SizedBox(height: 8),
        if (_loading)
          const Expanded(child: Center(child: CircularProgressIndicator()))
        else if (_error.isNotEmpty)
          Expanded(
            child: Center(
              child: Column(
                mainAxisSize: MainAxisSize.min,
                children: [
                  Text(_error, textAlign: TextAlign.center),
                  const SizedBox(height: 12),
                  FilledButton(
                    onPressed: _load,
                    child: const Text('Повторить'),
                  ),
                ],
              ),
            ),
          )
        else
          Expanded(
            child: Padding(
              padding: const EdgeInsets.fromLTRB(16, 8, 16, 16),
              child: _mode == _PharmacyViewMode.map
                  ? _buildMap()
                  : _buildList(),
            ),
          ),
      ],
    );
  }

  _ResolvedPharmacy? _firstResolvedWithPoint(List<_ResolvedPharmacy> items) {
    for (final item in items) {
      if (item.point != null) return item;
    }
    return null;
  }

  _ResolvedPharmacy? _findResolvedForSelected(PharmacyDto selected) {
    for (final item in _resolved) {
      if (item.pharmacy.id == selected.id &&
          item.pharmacy.address == selected.address &&
          item.pharmacy.city == selected.city) {
        return item;
      }
    }
    return null;
  }

  PharmacyDto? _resolveInitialSelection(List<PharmacyDto> items) {
    final selected = widget.initialSelection;
    if (selected == null) {
      return items.isNotEmpty ? items.first : null;
    }

    for (final item in items) {
      if (item.id == selected.id &&
          item.address == selected.address &&
          item.city == selected.city) {
        return item;
      }
    }

    return items.isNotEmpty ? items.first : null;
  }
}

class _InitialFocus {
  const _InitialFocus({
    required this.center,
    required this.zoom,
    this.userPoint,
  });

  final LatLng center;
  final double zoom;
  final LatLng? userPoint;
}
