import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import 'core/providers.dart';
import 'core/session_store.dart';
import 'features/home_screen.dart';
import 'features/login_screen.dart';

Future<void> main() async {
  WidgetsFlutterBinding.ensureInitialized();
  final session = await SessionStore.load();
  runApp(
    ProviderScope(
      overrides: [
        initialSessionProvider.overrideWithValue(session),
      ],
      child: const SmartSchoolApp(),
    ),
  );
}

class SmartSchoolApp extends StatelessWidget {
  const SmartSchoolApp({super.key});

  @override
  Widget build(BuildContext context) {
    return MaterialApp(
      title: 'Smart School',
      debugShowCheckedModeBanner: false,
      theme: ThemeData(
        colorScheme: ColorScheme.fromSeed(
          seedColor: const Color(0xFFE0A62B),
          brightness: Brightness.dark,
        ),
        useMaterial3: true,
      ),
      home: Consumer(
        builder: (context, ref, _) {
          final session = ref.watch(sessionProvider);
          return session == null ? const LoginScreen() : const HomeScreen();
        },
      ),
    );
  }
}
