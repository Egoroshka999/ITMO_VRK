import 'package:flutter/material.dart';
import 'package:flutter_dotenv/flutter_dotenv.dart';
import 'package:strela/core/auth_gate.dart';
import 'package:strela/core/cart_scope.dart';
import 'package:strela/core/favorites_scope.dart';
import 'package:strela/core/pharmacy_scope.dart';

Future<void> main() async {
  WidgetsFlutterBinding.ensureInitialized();
  await dotenv.load(fileName: ".env");
  runApp(const MyApp());
}

class MyApp extends StatelessWidget {
  const MyApp({super.key});

  @override
  Widget build(BuildContext context) {
    return PharmacyScope(
      child: FavoritesScope(
        child: CartScope(
          child: MaterialApp(
            debugShowCheckedModeBanner: false,
            theme: ThemeData(
              useMaterial3: true,
              brightness: Brightness.dark,
              scaffoldBackgroundColor: const Color(0xFF111113),
              appBarTheme: const AppBarTheme(
                backgroundColor: Color(0xFF111113),
                elevation: 0,
              ),
            ),
            builder: (context, child) {
              final data = MediaQuery.of(context);
              return MediaQuery(
                data: data.copyWith(textScaler: const TextScaler.linear(1)),
                child: child!,
              );
            },
            home: const AuthGate(),
          ),
        ),
      ),
    );
  }
}
