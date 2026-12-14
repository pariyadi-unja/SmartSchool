# Smart School Mobile

Aplikasi Flutter Android-first untuk presensi GPS+foto offline-first.

## Fitur

- **Login** JWT (refresh token otomatis saat 401).
- **Presensi GPS+foto**: foto dari kamera in-app (`image_picker`, kamera depan), lokasi via
  `geolocator` (akurasi + deteksi `isMocked`), semua submission dibuat `client_submission_id`
  UUID di perangkat.
- **Offline-first**: submission masuk antrean **Drift** (SQLite) *sebelum* ada panggilan jaringan.
  Sinkronisasi idempoten — retry tidak pernah menggandakan presensi (server dedup per
  `client_submission_id`).
- **Riwayat**: daftar presensi sendiri via `/attendance/submissions/mine` + badge hasil
  (diterima / perlu verifikasi / ditolak).

## Menjalankan

```bash
flutter pub get
dart run build_runner build --delete-conflicting-outputs   # codegen Drift
flutter run                                                # perangkat/emulator Android
```

URL API default `http://10.0.2.2:8080/api/v1` (emulator Android → host). Ubah dengan
`--dart-define=API_URL=http://<host>:8080/api/v1`.

## Pengujian

```bash
flutter analyze
flutter test
```

Membangun APK memerlukan Android SDK; `flutter build apk` pada mesin dengan toolchain Android.

## Catatan Produksi

- Token disimpan di `shared_preferences` (MVP); pindah ke `flutter_secure_storage` sebelum rilis.
- `image_picker` memakai kamera sistem (tanpa izin CAMERA eksplisit di manifest).
- Izin lokasi (fine/coarse) sudah dideklarasikan di `AndroidManifest.xml`.
