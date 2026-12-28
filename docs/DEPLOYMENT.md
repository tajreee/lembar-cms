# CI/CD dan deployment

Satu image berisi layanan Go dan panel Vue. Artikel tersimpan di volume Docker `lembar-cms-data`. Workflow ada di `.github/workflows/ci.yml`.

## Alur GitHub Actions

| Job | Berjalan pada | Isi |
| --- | --- | --- |
| Go service | Semua push ke `main` dan pull request | Format, `go vet`, dan uji dengan race detector |
| Vue panel | Sama | Uji unit dan build |
| Browser | Sama | Playwright untuk desktop dan ponsel, berjalan paralel |
| Image (amd64 dan arm64) | Sama, setelah semua uji lulus | Build dan `deploy/smoke-test.sh` pada mesin dengan arsitektur yang sama |
| Publish | `main` | Menggabungkan kedua image di `ghcr.io/PEMILIK/REPO`. Docker memilih arsitektur yang sesuai dengan server. |
| Deploy | `main`, jika variabel `DEPLOY_HOST` terisi | Mengirim image ke server melalui SSH |

Mengirim image memakai `GITHUB_TOKEN` bawaan, jadi tidak perlu secret tambahan. Job Deploy dilewati sampai server disiapkan.

## Coba di komputer lokal

```sh
docker build -t lembar-cms:local .
bash deploy/smoke-test.sh lembar-cms:local
```

Untuk menjalankannya, buat volume dan pemilik sekali, lalu buka `http://127.0.0.1:8082`.

```sh
docker volume create lembar-cms-data
read -rs CMS_OWNER_PASSWORD && export CMS_OWNER_PASSWORD
docker run --rm -e CMS_OWNER_PASSWORD -v lembar-cms-data:/data lembar-cms:local init-owner
unset CMS_OWNER_PASSWORD
docker compose up -d --wait
```

## Siapkan server

Server Linux memerlukan Docker Engine, Compose v2.20 atau lebih baru, Bash, dan `flock`. Pengguna deploy harus dapat menjalankan Docker. Akses itu setara dengan akses root.

1. Buat direktori khusus, misalnya `/srv/lembar-cms`, yang dimiliki pengguna deploy.
2. Jika paket GHCR privat, jalankan `docker login ghcr.io` sebagai pengguna deploy dengan token yang hanya memiliki izin `read:packages`.
3. Buat volume dan pemilik dengan perintah di atas. Ganti `lembar-cms:local` dengan image dari ringkasan workflow.
4. Pasang reverse proxy HTTPS di depan `127.0.0.1:8082`. Cookie sesi hanya dikirim melalui HTTPS. Izinkan badan permintaan hingga 32 MB agar artikel bergambar dapat disimpan.

Layanan belum membatasi percobaan masuk. Batasi `POST /api/owner/session` di reverse proxy sebelum membuka panel ke internet, dan gunakan sandi yang panjang.

## Aktifkan deploy

Buka **Settings → Secrets and variables → Actions** di GitHub.

| Jenis | Nama | Isi |
| --- | --- | --- |
| Variable | `DEPLOY_HOST` | Nama host atau alamat server |
| Variable | `DEPLOY_USER` | Pengguna deploy |
| Variable | `DEPLOY_PATH` | Opsional, bawaan `/srv/lembar-cms` |
| Variable | `DEPLOY_SSH_PORT` | Opsional, bawaan `22` |
| Variable | `BIND_ADDRESS`, `HTTP_PORT` | Opsional, bawaan `127.0.0.1` dan `8082` |
| Secret | `DEPLOY_SSH_KEY` | Private key khusus deploy |
| Secret | `DEPLOY_KNOWN_HOSTS` | Baris `known_hosts` server yang sidik jarinya sudah diperiksa |

Isi `DEPLOY_HOST` paling akhir karena variabel itu mengaktifkan job Deploy. Untuk meminta persetujuan sebelum setiap deploy, tambahkan reviewer pada environment `production`.

## Yang terjadi saat deploy

`deploy/deploy.sh` mengunduh image berdasarkan digest, membuat cadangan, lalu menjalankan image baru dan menunggu pemeriksaan kesehatannya. Jika gagal, image sebelumnya dijalankan kembali dan job berstatus gagal. Ada jeda singkat saat container diganti.

## Cadangan

Setiap deploy menyimpan salinan di `/data/backups` dalam volume, dan sepuluh salinan terbaru dipertahankan. Buat cadangan manual dan salin ke luar server secara berkala, karena cadangan di volume yang sama ikut hilang jika servernya rusak.

```sh
cd /srv/lembar-cms
docker compose --env-file current.env exec -T cms cms backup
docker compose --env-file current.env cp cms:/data/backups ./backups
```

Untuk memulihkan, hentikan layanan, ganti `/data/cms.sqlite` dengan salah satu cadangan yang dimiliki UID 10001, lalu jalankan layanan lagi.

## Hubungkan portofolio

Isi `CMS_ORIGIN` pada deployment portofolio dengan origin HTTPS layanan ini, misalnya `https://cms.contoh.id`. Portofolio meneruskan `/api/articles` ke alamat tersebut.
