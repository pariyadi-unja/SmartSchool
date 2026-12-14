import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../core/providers.dart';

class HistoryScreen extends ConsumerStatefulWidget {
  const HistoryScreen({super.key});

  @override
  ConsumerState<HistoryScreen> createState() => _HistoryScreenState();
}

class _HistoryScreenState extends ConsumerState<HistoryScreen> {
  List<Map<String, dynamic>> _items = [];
  bool _loading = true;
  String? _error;

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    setState(() {
      _loading = true;
      _error = null;
    });
    try {
      final api = ref.read(apiClientProvider);
      final data = await api.getWithRetry('/attendance/submissions/mine?limit=50');
      setState(() {
        _items = (data['items'] as List).cast<Map<String, dynamic>>();
      });
    } catch (e) {
      setState(() => _error = e.toString().replaceFirst('Exception: ', ''));
    } finally {
      if (mounted) setState(() => _loading = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(title: const Text('Riwayat Presensi')),
      body: _loading
          ? const Center(child: CircularProgressIndicator())
          : _error != null
              ? Center(child: Text(_error!))
              : _items.isEmpty
                  ? const Center(child: Text('Belum ada riwayat presensi.'))
                  : RefreshIndicator(
                      onRefresh: _load,
                      child: ListView.separated(
                        padding: const EdgeInsets.all(12),
                        itemCount: _items.length,
                        separatorBuilder: (context, index) => const SizedBox(height: 4),
                        itemBuilder: (context, index) {
                          final item = _items[index];
                          final result = item['result'] as String? ?? '';
                          final receivedAt = item['server_received_at'] as String? ?? '';
                          final distance = item['distance_m'];

                          return Card(
                            child: ListTile(
                              leading: Icon(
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
                              title: Text(switch (result) {
                                'accepted' => 'Diterima',
                                'needs_review' => 'Perlu verifikasi',
                                'rejected' => 'Ditolak',
                                _ => result,
                              }),
                              subtitle: Text(
                                '${DateTime.tryParse(receivedAt)?.toLocal().toString().substring(0, 16) ?? receivedAt}'
                                '${distance != null ? ' · ${((distance as num).round())} m dari sekolah' : ''}'
                                ' · foto: ${item['photo_status'] ?? '-'}',
                              ),
                              trailing: (item['mock_location'] as bool? ?? false)
                                  ? const Icon(Icons.location_off, color: Colors.orange)
                                  : null,
                            ),
                          );
                        },
                      ),
            ),
    );
  }
}
