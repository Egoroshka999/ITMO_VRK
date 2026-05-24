import 'package:flutter/material.dart';
import '../../data/api_client.dart';
import '../../data/utils/jwt_utils.dart';
import '../components/loyalty_card.dart';

class LoyaltyCardPage extends StatefulWidget {
  const LoyaltyCardPage({super.key});

  @override
  State<LoyaltyCardPage> createState() => _LoyaltyCardPageState();
}

class _LoyaltyCardPageState extends State<LoyaltyCardPage> {
  late Future<ApiClient> _apiFuture;
  String? _cardNumber;
  int? _balance;
  String? _token;
  bool _loading = true;
  String _error = '';

  @override
  void initState() {
    super.initState();
    _apiFuture = ApiClient.create();
    _load();
  }

  Future<void> _load() async {
    setState(() {
      _loading = true;
      _error = '';
    });
    try {
      final api = await _apiFuture;
      final token = await api.generateQr();
      final payload = parseJwtPayload(token);

      int _toInt(dynamic v) {
        if (v == null) return 0;
        if (v is int) return v;
        if (v is double) return v.toInt();
        return int.tryParse(v.toString()) ?? 0;
      }

      final userId = _toInt(payload['userId'] ?? payload['ID'] ?? payload['id']);
      final cardNumber = cardNumberFromUserId(userId);
      final balance = _toInt(payload['points'] ?? payload['balance'] ?? 0);

      setState(() {
        _token = token; // QR-код будем строить из токена
        _cardNumber = cardNumber;
        _balance = balance;
      });
    } catch (e) {
      setState(() => _error = e.toString());
    } finally {
      if (mounted) setState(() => _loading = false);
    }
  }

  Future<void> _onRefresh() async => _load();

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(title: const Text('Моя карта лояльности')),
      body: RefreshIndicator(
        onRefresh: _onRefresh,
        child: ListView(
          padding: const EdgeInsets.all(16),
          children: [
            if (_loading)
              const Center(child: CircularProgressIndicator())
            else if (_error.isNotEmpty)
              Center(child: Text('Ошибка: $_error'))
            else if (_cardNumber != null && _balance != null && _token != null)
                LoyaltyCard(
                  cardNumber: _cardNumber!,
                  balance: _balance!,
                  qrData: _token!, // 🔥 теперь QR код снова на месте
                )
              else
                const Center(child: Text('Нет данных')),
            const SizedBox(height: 600), // нужно для скролла RefreshIndicator
          ],
        ),
      ),
    );
  }
}
