import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../core/providers.dart';
import 'attendance_screen.dart';
import 'history_screen.dart';

class HomeScreen extends ConsumerStatefulWidget {
  const HomeScreen({super.key});

  @override
  ConsumerState<HomeScreen> createState() => _HomeScreenState();
}

class _HomeScreenState extends ConsumerState<HomeScreen> {
  int _pending = 0;
  Map<String, dynamic>? _todayAttendance;

  @override
  void initState() {
    super.initState();
    _refresh();
  }

  Future<void> _refresh() async {
    final repo = ref.read(submissionRepositoryProvider);
    // Re-try any queued submissions first (offline-first).
    await repo.syncAll();

    final api = ref.read(apiClientProvider);
    Map<String, dynamic>? today;
    try {
      final data = await api.getWithRetry('/attendance/submissions/mine?limit=5');
      final items = (data['items'] as List).cast<Map<String, dynamic>>();
      today = items.isEmpty ? null : items.first;
    } catch (_) {
      today = null;
    }

    if (!mounted) return;
    setState(() {
      _todayAttendance = today;
      _pending = 0;
    });
    ref.read(databaseProvider).pendingCount().then((count) {
      if (mounted) setState(() => _pending = count);
    });
  }

  Future<void> _logout() async {
    await ref.read(sessionProvider.notifier).logout();
  }

  @override
  Widget build(BuildContext context) {
    final session = ref.watch(sessionProvider);
    final result = _todayAttendance?['result'] as String?;
    final theme = Theme.of(context);

    return Scaffold(
      appBar: AppBar(
        title: Text('Halo, ${session?.user.displayName ?? ''}'),
        actions: [
          IconButton(icon: const Icon(Icons.logout), onPressed: _logout),
        ],
      ),
      body: RefreshIndicator(
        onRefresh: _refresh,
        child: ListView(
          padding: const EdgeInsets.all(16),
          children: [
            Card(
              child: Padding(
                padding: const EdgeInsets.all(20),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Text('Presensi hari ini', style: theme.textTheme.titleMedium),
                    const SizedBox(height: 8),
                    if (_todayAttendance == null)
                      const Text('Belum ada presensi tercatat hari ini.')
                    else ...[
                      Row(
                        children: [
                          Icon(
                            result == 'accepted'
                                ? Icons.check_circle
                                : result == 'needs_review'
                                    ? Icons.pending
                                    : Icons.cancel,
                            color: result == 'accepted'
                                ? Colors.green
                                : result == 'needs_review'
                                    ? Colors.orange
                                    : Colors.red,
                          ),
                          const SizedBox(width: 8),
                          Expanded(
                            child: Text(
                              switch (result) {
                                'accepted' => 'Presensi diterima',
                                'needs_review' => 'Perlu verifikasi (lokasi palsu?)',
                                'rejected' =>
                                  'Ditolak: ${_todayAttendance?['reject_reason'] ?? '-'}',
                                _ => 'Status: $result',
                              },
                            ),
                          ),
                        ],
                      ),
                    ],
                    if (_pending > 0) ...[
                      const SizedBox(height: 8),
                      Text(
                        '$_pending submission menunggu sinkronisasi',
                        style: TextStyle(color: Colors.orange[300]),
                      ),
                    ],
                  ],
                ),
              ),
            ),
            const SizedBox(height: 16),
            FilledButton.icon(
              icon: const Icon(Icons.photo_camera_front),
              label: const Text('Presensi Sekarang'),
              onPressed: () async {
                await Navigator.push(
                  context,
                  MaterialPageRoute(builder: (_) => const AttendanceScreen()),
                );
                _refresh();
              },
            ),
            const SizedBox(height: 8),
            OutlinedButton.icon(
              icon: const Icon(Icons.history),
              label: const Text('Riwayat Presensi'),
              onPressed: () => Navigator.push(
                context,
                MaterialPageRoute(builder: (_) => const HistoryScreen()),
              ),
            ),
          ],
        ),
      ),
    );
  }
}
