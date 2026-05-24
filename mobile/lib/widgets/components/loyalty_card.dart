import 'package:flutter/material.dart';
import 'package:barcode_widget/barcode_widget.dart';

class LoyaltyCard extends StatelessWidget {
  final String cardNumber;
  final int balance;
  final String qrData; // 🔥 токен для QR-кода

  const LoyaltyCard({
    required this.cardNumber,
    required this.balance,
    required this.qrData,
    Key? key,
  }) : super(key: key);

  @override
  Widget build(BuildContext context) {
    return Container(
      width: 350,
      height: 200,
      decoration: BoxDecoration(
        borderRadius: BorderRadius.circular(16),
        gradient: const LinearGradient(
          colors: [Colors.green, Colors.lightGreen],
          begin: Alignment.topLeft,
          end: Alignment.bottomRight,
        ),
        boxShadow: [
          BoxShadow(
            color: Colors.grey.withOpacity(0.5),
            spreadRadius: 2,
            blurRadius: 8,
            offset: const Offset(0, 4),
          ),
        ],
      ),
      child: Padding(
        padding: const EdgeInsets.all(16.0),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            // 🔝 Верхняя строка: название и баланс
            Row(
              mainAxisAlignment: MainAxisAlignment.spaceBetween,
              children: [
                const Text(
                  'Лояльность+',
                  style: TextStyle(
                    color: Colors.white,
                    fontSize: 20,
                    fontWeight: FontWeight.bold,
                  ),
                ),
                Container(
                  padding: const EdgeInsets.symmetric(
                    vertical: 4,
                    horizontal: 12,
                  ),
                  decoration: BoxDecoration(
                    color: Colors.white,
                    borderRadius: BorderRadius.circular(20),
                    border: Border.all(color: Colors.green, width: 2),
                  ),
                  child: Row(
                    mainAxisSize: MainAxisSize.min,
                    children: [
                      Text(
                        balance.toString(),
                        style: const TextStyle(
                          color: Colors.green,
                          fontSize: 14,
                          fontWeight: FontWeight.bold,
                        ),
                      ),
                      const SizedBox(width: 4),
                      const Icon(
                        Icons.account_balance_wallet,
                        color: Colors.green,
                        size: 18,
                      ),
                    ],
                  ),
                ),
              ],
            ),
            const Spacer(),
            // 🔻 Нижняя часть: QR слева, номер карты справа
            Row(
              crossAxisAlignment: CrossAxisAlignment.end,
              children: [
                BarcodeWidget(
                  barcode: Barcode.qrCode(),
                  data: qrData,
                  width: 110,
                  height: 110,
                  color: Colors.white,
                ),
                const Spacer(),
                Text(
                  cardNumber,
                  style: const TextStyle(
                    color: Colors.white,
                    fontSize: 14,
                    fontWeight: FontWeight.w500,
                    letterSpacing: 1.5,
                  ),
                ),
              ],
            ),
          ],
        ),
      ),
    );
  }
}
