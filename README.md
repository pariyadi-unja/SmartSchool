# Smart School

Smart School adalah sistem informasi sekolah terintegrasi dengan backend Go, web Next.js,
aplikasi mobile Flutter, PostgreSQL, Redis, MinIO, dan Docker.

## Status

Tahap 1: fondasi arsitektur dan lingkungan pengembangan.

## Struktur Repositori

```text
backend/          API modular monolith Go
web/              dashboard Next.js
mobile/           aplikasi Flutter (Android-first)
deploy/           konfigurasi deployment dan container
docs/             kebutuhan, arsitektur, ERD, dan keputusan teknis
```

## Menjalankan Lingkungan Development

1. Salin konfigurasi: `cp .env.example .env`
2. Jalankan layanan: `docker compose up --build`
3. Buka web: `http://localhost:3000`
4. Periksa API: `http://localhost:8080/health/live`
5. Buka MinIO Console: `http://localhost:9001`

Hentikan layanan dengan `docker compose down`. Untuk menghapus data development gunakan
`docker compose down -v` (perintah ini destruktif).

## Deployment Staging

Stack produksi/staging berjalan di VPS (`deploy/compose.prod.yaml`, port host 8090/8091
di depan gateway Nginx bersama). Deployment otomatis memakai poller di VPS (cron 5
menit) — commit ke `main` akan ter-deploy sendiri; revisi build terlihat di
`GET /api/v1`. Detail operasional ada di `DEPLOYMENT.md` pada VPS.
`/.github/workflows/deploy.yml` menyediakan jalur GitHub Actions (opsional) setelah
repository secrets `DEPLOY_HOST`, `DEPLOY_USER`, `DEPLOY_SSH_KEY` diisi.

## Akun Seed (Development)

Saat pertama dijalankan, API membuat tenant `sekolah-demo` beserta katalog peran dan akun
superadmin: username `superadmin`, password dari `SUPERADMIN_PASSWORD` (default `admin123`).
Ganti password ini untuk deployment nyata.

## Dokumentasi

- Visi dan scope: `docs/00-vision.md`, `docs/01-scope-mvp.md`
- Kebutuhan: `docs/02-requirements.md`
- Arsitektur: `docs/06-architecture.md`
- Model data: `docs/07-data-model.md`
- Keputusan teknis: `docs/adr/`
