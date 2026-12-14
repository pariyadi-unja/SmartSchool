import 'dart:io';

import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:geolocator/geolocator.dart';
import 'package:image_picker/image_picker.dart';
import 'package:path/path.dart' as p;
import 'package:path_provider/path_provider.dart';
import 'package:uuid/uuid.dart';

import '../core/providers.dart';
import '../data/submission_repository.dart';

class AttendanceScreen extends ConsumerStatefulWidget {
  const AttendanceScreen({super.key});

  @override
  ConsumerState<AttendanceScreen> createState() => _AttendanceScreenState();
}

class _AttendanceScreenState extends ConsumerState<AttendanceScreen> {
  String? _photoPath;
  Position? _position;
  String? _error;
  bool _busy = false;
  String _stepText = 'Ambil foto selfie untuk memulai.';

  Future<void> _capture() async {
    setState(() {
      _busy = true;
      _error = null;
    });
    try {
      final picker = ImagePicker();
      final picked = await picker.pickImage(
        source: ImageSource.camera,
        preferredCameraDevice: CameraDevice.front,
        maxWidth: 1280,
        imageQuality: 80,
      );
      if (picked == null) {
        setState(() => _busy = false);
        return;
      }

      // Persist the capture outside the temp cache so offline retries survive.
      final dir = await getApplicationDocumentsDirectory();
      final saved = await File(picked.path).copy(
        p.join(dir.path, 'presensi_${const Uuid().v4()}.jpg'),
      );

      _stepText = 'Mengambil lokasi GPS…';
      final position = await Geolocator.getCurrentPosition(
        locationSettings: const LocationSettings(accuracy: LocationAccuracy.high),
      );

      setState(() {
        _photoPath = saved.path;
        _position = position;
        _stepText = 'Foto + lokasi siap. Kirim sekarang.';
      });
    } catch (e) {
      setState(() => _error = e.toString().replaceFirst('Exception: ', ''));
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  Future<void> _submit() async {
    final photo = _photoPath;
    final position = _position;
    if (photo == null || position == null) return;

    setState(() {
      _busy = true;
      _error = null;
      _stepText = 'Mengirim presensi…';
    });

    try {
      final clientSubmissionId = const Uuid().v4();
      final repo = ref.read(submissionRepositoryProvider);
      await repo.enqueue(
        clientSubmissionId: clientSubmissionId,
        latitude: position.latitude,
        longitude: position.longitude,
        accuracyM: position.accuracy,
        mockLocation: position.isMocked,
        photoPath: photo,
      );
      final outcomes = await repo.syncAll();
      final outcome = outcomes.firstWhere(
        (o) => o.clientSubmissionId == clientSubmissionId,
        orElse: () => SyncOutcome(clientSubmissionId: clientSubmissionId, error: 'tidak ada hasil'),
      );

      if (!mounted) return;
      if (!outcome.ok) {
        setState(() {
          _stepText = 'Presensi tersimpan di antrian; akan dikirim ulang saat online.';
        });
        ScaffoldMessenger.of(context).showSnackBar(
          const SnackBar(content: Text('Offline: presensi masuk antrian, terkirim otomatis nanti.')),
        );
        Navigator.pop(context);
        return;
      }

      final message = switch (outcome.result) {
        'accepted' => 'Presensi diterima. Terima kasih!',
        'needs_review' => 'Perlu verifikasi: ${outcome.reason ?? 'lokasi mencurigakan'}',
        'rejected' => 'Ditolak: ${outcome.reason ?? 'di luar radius sekolah'}',
        _ => 'Status: ${outcome.result}',
      };
      ScaffoldMessenger.of(context).showSnackBar(SnackBar(content: Text(message)));
      Navigator.pop(context);
    } catch (e) {
      setState(() {
        _error = e.toString().replaceFirst('Exception: ', '');
        _stepText = 'Gagal mengirim. Coba lagi.';
      });
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    final position = _position;

    return Scaffold(
      appBar: AppBar(title: const Text('Presensi GPS + Foto')),
      body: ListView(
        padding: const EdgeInsets.all(16),
        children: [
          if (_photoPath != null)
            ClipRRect(
              borderRadius: BorderRadius.circular(16),
              child: Image.file(File(_photoPath!), height: 300, fit: BoxFit.cover),
            )
          else
            Container(
              height: 300,
              alignment: Alignment.center,
              decoration: BoxDecoration(
                border: Border.all(color: theme.colorScheme.outline),
                borderRadius: BorderRadius.circular(16),
              ),
              child: const Text('Foto belum diambil'),
            ),
          const SizedBox(height: 16),
          Text(_stepText, style: theme.textTheme.bodyLarge),
          if (position != null) ...[
            const SizedBox(height: 8),
            Text(
              'Koordinat: ${position.latitude.toStringAsFixed(6)}, ${position.longitude.toStringAsFixed(6)}'
              ' · akurasi ±${position.accuracy.round()} m',
              style: theme.textTheme.bodySmall,
            ),
            if (position.isMocked)
              Text(
                'Lokasi palsu terdeteksi — presensi akan ditandai perlu verifikasi.',
                style: TextStyle(color: Colors.orange[300]),
              ),
          ],
          if (_error != null) ...[
            const SizedBox(height: 8),
            Text(_error!, style: TextStyle(color: theme.colorScheme.error)),
          ],
          const SizedBox(height: 16),
          OutlinedButton.icon(
            icon: const Icon(Icons.photo_camera),
            label: Text(_photoPath == null ? 'Ambil Foto Selfie' : 'Ambil Ulang Foto'),
            onPressed: _busy ? null : _capture,
          ),
          const SizedBox(height: 8),
          FilledButton.icon(
            icon: const Icon(Icons.send),
            label: const Text('Kirim Presensi'),
            onPressed: _busy || _photoPath == null ? null : _submit,
          ),
        ],
      ),
    );
  }
}
