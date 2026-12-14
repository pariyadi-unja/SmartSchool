# Deployment

`compose.yaml` pada root dipakai untuk development dan pilot awal. Konfigurasi production akan
ditambahkan terpisah agar secret, TLS reverse proxy, backup, resource limit, dan observability tidak
tercampur dengan default development.

Prinsip deployment:

- Hanya reverse proxy yang membuka akses publik di production.
- PostgreSQL, Redis, dan MinIO berada pada network privat.
- Backup disimpan di lokasi yang berbeda dari host aplikasi.
- Image production memakai tag versi immutable. MinIO development dibangun dari binary resmi
  karena image Docker Hub lama tidak lagi tersedia; checksum/version binary wajib dipin sebelum production.
