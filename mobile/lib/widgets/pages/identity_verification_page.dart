import 'package:flutter/material.dart';
import 'package:image_picker/image_picker.dart';
import 'package:strela/data/api_client.dart';

class IdentityVerificationPage extends StatefulWidget {
  const IdentityVerificationPage({super.key});

  @override
  State<IdentityVerificationPage> createState() =>
      _IdentityVerificationPageState();
}

class _IdentityVerificationPageState extends State<IdentityVerificationPage> {
  IdentityStatusDto? _status;
  XFile? _passportPhoto;
  XFile? _facePhoto;
  bool _loading = true;
  bool _submitting = false;
  String? _error;

  bool get _isApproved => _status?.isVerified == true;

  @override
  void initState() {
    super.initState();
    _loadStatus();
  }

  Future<void> _loadStatus() async {
    setState(() {
      _loading = true;
      _error = null;
    });
    try {
      final api = await ApiClient.create();
      final status = await api.getIdentityStatus();
      if (!mounted) return;
      setState(() => _status = status);
    } catch (e) {
      if (!mounted) return;
      setState(() => _error = e.toString());
    } finally {
      if (mounted) setState(() => _loading = false);
    }
  }

  Future<void> _pickPassport() async {
    final image = await ImagePicker().pickImage(
      source: ImageSource.camera,
      imageQuality: 88,
      maxWidth: 1800,
    );
    if (image != null && mounted) setState(() => _passportPhoto = image);
  }

  Future<void> _pickFace() async {
    final image = await ImagePicker().pickImage(
      source: ImageSource.camera,
      preferredCameraDevice: CameraDevice.front,
      imageQuality: 88,
      maxWidth: 1600,
    );
    if (image != null && mounted) setState(() => _facePhoto = image);
  }

  Future<void> _submit() async {
    if (_passportPhoto == null || _facePhoto == null) {
      setState(() => _error = 'Добавьте фото паспорта и фотографию лица');
      return;
    }

    setState(() {
      _submitting = true;
      _error = null;
    });

    try {
      final api = await ApiClient.create();
      final status = await api.submitIdentity(
        passportPhotoPath: _passportPhoto!.path,
        facePhotoPath: _facePhoto!.path,
      );
      if (!mounted) return;
      setState(() => _status = status);
      ScaffoldMessenger.of(
        context,
      ).showSnackBar(const SnackBar(content: Text('Идентификация успешна')));
    } catch (e) {
      if (!mounted) return;
      setState(() => _error = e.toString());
    } finally {
      if (mounted) setState(() => _submitting = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    final status = _status?.status ?? 'not_submitted';

    return Scaffold(
      appBar: AppBar(title: const Text('Идентификация')),
      body: _loading
          ? const Center(child: CircularProgressIndicator())
          : RefreshIndicator(
              onRefresh: _loadStatus,
              child: ListView(
                padding: const EdgeInsets.all(16),
                children: [
                  _statusCard(theme, status),
                  const SizedBox(height: 12),
                  _securityNote(theme),
                  if (!_isApproved) ...[
                    const SizedBox(height: 12),
                    _photoButton(
                      icon: Icons.badge_outlined,
                      title: _passportPhoto == null
                          ? 'Сфотографировать паспорт'
                          : 'Фото паспорта добавлено',
                      subtitle: 'Разворот с фотографией и паспортными данными',
                      onTap: _pickPassport,
                    ),
                    const SizedBox(height: 8),
                    _photoButton(
                      icon: Icons.face_retouching_natural,
                      title: _facePhoto == null
                          ? 'Сделать фотографию лица'
                          : 'Фотография лица добавлена',
                      subtitle:
                          'Лицо должно быть хорошо освещено и смотреть в камеру',
                      onTap: _pickFace,
                    ),
                    if (_error != null) ...[
                      const SizedBox(height: 12),
                      Text(
                        _error!,
                        style: const TextStyle(color: Colors.redAccent),
                      ),
                    ],
                    const SizedBox(height: 16),
                    FilledButton.icon(
                      onPressed: _submitting ? null : _submit,
                      icon: _submitting
                          ? const SizedBox(
                              width: 18,
                              height: 18,
                              child: CircularProgressIndicator(strokeWidth: 2),
                            )
                          : const Icon(Icons.send_outlined),
                      label: const Text('Отправить на проверку'),
                    ),
                  ],
                ],
              ),
            ),
    );
  }

  Widget _statusCard(ThemeData theme, String status) {
    final color = status == 'approved'
        ? const Color(0xFF9FE870)
        : status == 'rejected'
        ? Colors.redAccent
        : Colors.orangeAccent;

    return Card(
      child: Padding(
        padding: const EdgeInsets.all(16),
        child: Row(
          children: [
            Icon(_statusIcon(status), color: color),
            const SizedBox(width: 12),
            Expanded(
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Text(
                    _statusTitle(status),
                    style: theme.textTheme.titleMedium,
                  ),
                  const SizedBox(height: 4),
                  Text(
                    _statusSubtitle(status),
                    style: theme.textTheme.bodyMedium?.copyWith(
                      color: Colors.white70,
                    ),
                  ),
                ],
              ),
            ),
          ],
        ),
      ),
    );
  }

  Widget _securityNote(ThemeData theme) {
    return Card(
      child: Padding(
        padding: const EdgeInsets.all(16),
        child: Text(
          'Система распознает паспортные данные по фотографии, регистрирует фотографию лица и сохраняет данные в защищенном виде.',
          style: theme.textTheme.bodyMedium?.copyWith(color: Colors.white70),
        ),
      ),
    );
  }

  Widget _photoButton({
    required IconData icon,
    required String title,
    required String subtitle,
    required VoidCallback onTap,
  }) {
    return OutlinedButton(
      onPressed: onTap,
      style: OutlinedButton.styleFrom(
        padding: const EdgeInsets.all(16),
        alignment: Alignment.centerLeft,
      ),
      child: Row(
        children: [
          Icon(icon),
          const SizedBox(width: 12),
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(title),
                const SizedBox(height: 4),
                Text(
                  subtitle,
                  style: const TextStyle(color: Colors.white60, fontSize: 12),
                ),
              ],
            ),
          ),
        ],
      ),
    );
  }

  IconData _statusIcon(String status) {
    return switch (status) {
      'approved' => Icons.verified_user_outlined,
      'rejected' => Icons.error_outline,
      _ => Icons.assignment_ind_outlined,
    };
  }

  String _statusTitle(String status) {
    return switch (status) {
      'approved' => 'Идентификация успешна',
      'rejected' => 'Проверка не пройдена',
      _ => 'Идентификация не пройдена',
    };
  }

  String _statusSubtitle(String status) {
    return switch (status) {
      'approved' => 'Можно оформлять заказы на рецептурные препараты.',
      'rejected' => 'Повторите проверку с четкими фотографиями документов.',
      _ => 'Добавьте фото паспорта и фотографию лица.',
    };
  }
}
