import 'package:flutter/material.dart';
import 'package:flutter_secure_storage/flutter_secure_storage.dart';

import '../../data/api_client.dart';
import 'favorites_page.dart';
import 'identity_verification_page.dart';
import 'login_page.dart';
import 'purchase_history_page.dart';
import 'settings_page.dart';
import 'support_page.dart';
import 'user_data_page.dart';

class ProfilePage extends StatefulWidget {
  const ProfilePage({super.key});

  @override
  State<ProfilePage> createState() => _ProfilePageState();
}

class _ProfilePageState extends State<ProfilePage> {
  final _storage = const FlutterSecureStorage();

  bool _loading = true;
  bool _isAuth = false;
  bool _syncedOnce = false;
  bool _apiSyncInProgress = false;

  String? _name;
  String? _phone;
  String? _email;

  @override
  void initState() {
    super.initState();
    _loadUser();
  }

  Future<void> _loadUser() async {
    final token = await _firstNonEmpty([
      await _storage.read(key: 'access_token'),
      await _storage.read(key: 'auth_token'),
    ]);

    final name = await _storage.read(key: 'user_name');
    final phone = await _storage.read(key: 'user_phone');
    final email = await _storage.read(key: 'user_email');

    setState(() {
      _isAuth = token != null && token.isNotEmpty;
      _name = _trimOrNull(name);
      _phone = _trimOrNull(phone);
      _email = _trimOrNull(email);
      _loading = false;
    });

    if (_isAuth && !_syncedOnce) {
      _syncedOnce = true;
      _fetchProfileAndReload();
    }
  }

  Future<void> _fetchProfileAndReload({bool force = false}) async {
    if (_apiSyncInProgress || !_isAuth) return;
    if (!force && _name != null && _phone != null && _email != null) return;

    _apiSyncInProgress = true;
    try {
      final api = await ApiClient.create();
      await api.getProfileAndCache();
    } catch (e) {
      if (mounted) {
        ScaffoldMessenger.of(context).showSnackBar(
          SnackBar(content: Text('Не удалось обновить профиль: $e')),
        );
      }
    } finally {
      _apiSyncInProgress = false;
      await _loadUser();
    }
  }

  Future<void> _signOut() async {
    for (final k in [
      'access_token',
      'auth_token',
      'user_name',
      'user_phone',
      'user_email',
    ]) {
      await _storage.delete(key: k);
    }

    if (!mounted) return;
    setState(() {
      _isAuth = false;
      _name = null;
      _phone = null;
      _email = null;
    });
    ScaffoldMessenger.of(
      context,
    ).showSnackBar(const SnackBar(content: Text('Вы вышли из аккаунта')));
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(title: const Text('Профиль')),
      body: RefreshIndicator(
        onRefresh: () => _fetchProfileAndReload(force: true),
        child: _loading
            ? const Center(
                child: Padding(
                  padding: EdgeInsets.all(24),
                  child: CircularProgressIndicator(),
                ),
              )
            : ListView(
                padding: EdgeInsets.zero,
                children: [
                  Card(
                    margin: const EdgeInsets.fromLTRB(16, 16, 16, 8),
                    child: _isAuth
                        ? _authedHeader(context)
                        : _guestHeader(context),
                  ),
                  Card(
                    margin: const EdgeInsets.fromLTRB(16, 8, 16, 8),
                    child: Column(
                      mainAxisSize: MainAxisSize.min,
                      children: [
                        _menuTile(
                          context,
                          icon: Icons.shopping_bag_outlined,
                          title: 'Заказы',
                          onTap: () => Navigator.push(
                            context,
                            MaterialPageRoute(
                              builder: (_) => const PurchaseHistoryPage(),
                            ),
                          ),
                        ),
                        _divider(),
                        _menuTile(
                          context,
                          icon: Icons.favorite_border,
                          title: 'Избранное',
                          onTap: () => Navigator.push(
                            context,
                            MaterialPageRoute(
                              builder: (_) => const FavoritesPage(),
                            ),
                          ),
                        ),
                        if (_isAuth) ...[
                          _divider(),
                          _menuTile(
                            context,
                            icon: Icons.verified_user_outlined,
                            title: 'Идентификация',
                            subtitle:
                                'Паспорт и фотография лица для рецептурных заказов',
                            onTap: () => Navigator.push(
                              context,
                              MaterialPageRoute(
                                builder: (_) =>
                                    const IdentityVerificationPage(),
                              ),
                            ),
                          ),
                        ],
                        _divider(),
                        _menuTile(
                          context,
                          icon: Icons.support_agent_outlined,
                          title: 'Поддержка',
                          onTap: () => Navigator.push(
                            context,
                            MaterialPageRoute(builder: (_) => SupportPage()),
                          ),
                        ),
                        _divider(),
                        _menuTile(
                          context,
                          icon: Icons.settings,
                          title: 'Настройки',
                          onTap: () => Navigator.push(
                            context,
                            MaterialPageRoute(builder: (_) => SettingsPage()),
                          ),
                        ),
                      ],
                    ),
                  ),
                  if (_isAuth) ...[
                    const SizedBox(height: 12),
                    Padding(
                      padding: const EdgeInsets.symmetric(horizontal: 16),
                      child: OutlinedButton.icon(
                        icon: const Icon(Icons.logout),
                        label: const Text('Выйти'),
                        onPressed: _signOut,
                      ),
                    ),
                  ],
                  const SizedBox(height: 24),
                ],
              ),
      ),
    );
  }

  Widget _authedHeader(BuildContext context) {
    return ListTile(
      contentPadding: const EdgeInsets.symmetric(horizontal: 16, vertical: 12),
      title: Text(
        _name ?? 'Пользователь',
        style: const TextStyle(fontSize: 16, fontWeight: FontWeight.w600),
      ),
      subtitle: Text(
        _phone != null ? _formatPhone(_phone!) : 'Телефон не указан',
      ),
      trailing: const Icon(
        Icons.arrow_forward_ios,
        size: 16,
        color: Colors.grey,
      ),
      onTap: () async {
        final needReload = await Navigator.push<bool>(
          context,
          MaterialPageRoute(
            builder: (_) => UserDataPage(
              name: _name,
              phone: _phone,
              email: _email,
              isAuthorized: _isAuth,
            ),
          ),
        );
        if (needReload == true) {
          await _loadUser();
          await _fetchProfileAndReload(force: true);
        }
      },
    );
  }

  Widget _guestHeader(BuildContext context) {
    return Padding(
      padding: const EdgeInsets.all(16),
      child: Row(
        children: [
          const Icon(Icons.person_outline, size: 40),
          const SizedBox(width: 12),
          const Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(
                  'Гость',
                  style: TextStyle(fontSize: 16, fontWeight: FontWeight.w600),
                ),
                SizedBox(height: 4),
                Text(
                  'Войдите, чтобы оформлять заказы и видеть персональные данные',
                  style: TextStyle(fontSize: 13),
                ),
              ],
            ),
          ),
          const SizedBox(width: 8),
          ElevatedButton(
            onPressed: () async {
              await Navigator.push(
                context,
                MaterialPageRoute(builder: (_) => const LoginPage()),
              );
              await _loadUser();
              await _fetchProfileAndReload(force: true);
            },
            child: const Text('Войти'),
          ),
        ],
      ),
    );
  }

  Widget _divider() => const Divider(height: 0);

  Widget _menuTile(
    BuildContext context, {
    required IconData icon,
    required String title,
    String? subtitle,
    Widget? trailing,
    VoidCallback? onTap,
  }) {
    return ListTile(
      leading: Icon(icon),
      title: Text(title),
      subtitle: subtitle != null ? Text(subtitle) : null,
      trailing: trailing ?? const Icon(Icons.arrow_forward_ios, size: 16),
      onTap: onTap,
    );
  }

  String? _trimOrNull(String? v) {
    final s = v?.trim() ?? '';
    return s.isEmpty ? null : s;
  }

  Future<String?> _firstNonEmpty(List<String?> values) async {
    for (final v in values) {
      if (v != null && v.trim().isNotEmpty) return v.trim();
    }
    return null;
  }

  String _formatPhone(String phone) {
    final digits = phone.replaceAll(RegExp(r'\D'), '');
    if (digits.length == 11 && digits.startsWith('7')) {
      return '+7 ${digits.substring(1, 4)} '
          '${digits.substring(4, 7)}-'
          '${digits.substring(7, 9)}-'
          '${digits.substring(9)}';
    }
    return phone;
  }
}
