import 'dart:convert';
import 'dart:typed_data';
import 'package:crypto/crypto.dart';

Map<String, dynamic> parseJwtPayload(String token) {
  final parts = token.split('.');
  if (parts.length != 3) throw Exception('Некорректный JWT');
  String _normalize(String s) => s.padRight(s.length + (4 - s.length % 4) % 4, '=');
  final payload = base64Url.decode(_normalize(parts[1]));
  final map = json.decode(utf8.decode(payload));
  if (map is! Map<String, dynamic>) throw Exception('JWT payload не Map');
  return map;
}

/// Хеш от userId → 16-значная строка
String cardNumberFromUserId(int userId) {
  final bytes = utf8.encode('$userId');
  final digest = sha256.convert(bytes).bytes; // 32 байта
  // Возьмём первые 8 байт как беззнаковое 64-битное число
  final first8 = Uint8List.fromList(digest.take(8).toList());
  var n = BigInt.zero;
  for (final b in first8) {
    n = (n << 8) + BigInt.from(b);
  }
  // Модулим до 16 цифр
  final mod = n % BigInt.from(10).pow(16);
  return mod.toString().padLeft(16, '0');
}
