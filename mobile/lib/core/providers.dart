import 'package:flutter_riverpod/flutter_riverpod.dart';

import 'api_client.dart';
import 'session_store.dart';
import '../data/database.dart';
import '../data/submission_repository.dart';

/// Set once in main() with the persisted session (may be null).
final initialSessionProvider = Provider<Session?>((ref) => null);

final sessionProvider = NotifierProvider<SessionController, Session?>(SessionController.new);

class SessionController extends Notifier<Session?> {
  @override
  Session? build() => ref.watch(initialSessionProvider);

  Future<void> login(String username, String password) async {
    final api = ref.read(apiClientProvider);
    final user = await api.login(username, password);
    final session = Session(
      accessToken: api.accessToken!,
      refreshToken: api.refreshToken!,
      user: User.fromJson(user),
    );
    await SessionStore.save(session);
    state = session;
  }

  Future<void> logout() async {
    try {
      await ref.read(apiClientProvider).logout();
    } finally {
      await SessionStore.clear();
      state = null;
    }
  }
}

final apiClientProvider = Provider<ApiClient>((ref) {
  final session = ref.watch(sessionProvider);
  return ApiClient()..accessToken = session?.accessToken..refreshToken = session?.refreshToken;
});

final databaseProvider = Provider<AppDatabase>((ref) {
  final db = AppDatabase();
  ref.onDispose(db.close);
  return db;
});

final submissionRepositoryProvider = Provider<SubmissionRepository>((ref) {
  return SubmissionRepository(db: ref.watch(databaseProvider), api: ref.watch(apiClientProvider));
});
