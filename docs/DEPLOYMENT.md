# CI/CD dan deployment

Satu image berisi layanan Go dan panel Vue. Artikel tersimpan di PostgreSQL 18 dalam container terpisah dengan volume Docker `lembar-cms-db`. Workflow ada di `.github/workflows/ci.yml`.

## Alur GitHub Actions

| Job | Berjalan pada | Isi |
| --- | --- | --- |
| Go service | Semua push ke `main` dan pull request | Format, `go vet`, dan uji dengan race detector terhadap PostgreSQL |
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

Untuk menjalankannya, siapkan volume, sandi basis data, dan pemilik sekali. Berkas `.env` diabaikan Git.

```sh
docker volume create lembar-cms-db
echo "POSTGRES_PASSWORD=$(openssl rand -hex 24)" > .env
docker compose up -d --wait
read -rs CMS_OWNER_PASSWORD && export CMS_OWNER_PASSWORD
docker exec -e CMS_OWNER_PASSWORD lembar-cms-cms-1 cms init-owner
unset CMS_OWNER_PASSWORD
```

Panel tersedia di `http://127.0.0.1:8082`. Untuk pengembangan harian, gunakan `compose.dev.yaml` seperti dijelaskan di [backend/README.md](../backend/README.md).

## Siapkan server

Server Linux memerlukan Docker Engine, Compose v2.20 atau lebih baru, Bash, dan `flock`. Pengguna deploy harus dapat menjalankan Docker. Akses itu setara dengan akses root.

1. Buat direktori khusus yang dimiliki pengguna deploy, misalnya `/srv/lembar-cms` atau `/home/PENGGUNA/lembar-cms`.
2. Jika paket GHCR privat, jalankan `docker login ghcr.io` sebagai pengguna deploy dengan token yang hanya memiliki izin `read:packages`.
3. Pasang reverse proxy HTTPS di depan `127.0.0.1:8082`. Cookie sesi hanya dikirim melalui HTTPS. Izinkan badan permintaan hingga 32 MB agar artikel bergambar dapat disimpan.

Layanan membatasi kegagalan masuk per alamat klien. Reverse proxy harus menambahkan alamat itu di `X-Forwarded-For`. Caddy melakukannya sendiri. Di nginx, tambahkan baris berikut pada blok `location`:

```nginx
proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
```

Tanpa baris itu, semua pengunjung dihitung sebagai satu alamat, sehingga tebakan orang lain dapat ikut mengunci pemilik selama 15 menit. Gunakan sandi yang panjang.

Deploy pertama membuat volume `lembar-cms-db` dan berkas `db.env` yang berisi sandi basis data acak. Simpan `db.env` bersama direktori itu. Port PostgreSQL tidak dibuka ke luar container.

Setelah deploy pertama berhasil, buat pemilik sekali di server. Sebelum itu, semua percobaan masuk ditolak.

```sh
read -rs CMS_OWNER_PASSWORD && export CMS_OWNER_PASSWORD
docker exec -e CMS_OWNER_PASSWORD lembar-cms-cms-1 cms init-owner
unset CMS_OWNER_PASSWORD
```

## Hubungkan AI

Teruskan juga `/mcp` ke layanan ini. Claude memanggil alamat tersebut dari server Anthropic, jadi rute itu harus dapat dicapai dari internet melalui HTTPS di port 443.

1. Di panel, buka **Akses AI** dan buat token.
2. Di [pengaturan konektor Claude](https://claude.ai/customize/connectors), pilih **Add**, lalu **Add custom connector**. Tempel alamat `https://DOMAIN/mcp` dan pilih **Continue**.
3. Pada **Request headers**, pilih `authorization` dan isi `Bearer TOKEN`. Pilih **Add**.

Header tidak dapat diubah setelah konektor dibuat. Untuk mengganti token, hapus konektor lalu tambahkan lagi. Untuk Claude Code, panel menampilkan perintah siap salin.

## Aktifkan deploy

Buka **Settings → Secrets and variables → Actions** di GitHub.

| Jenis | Nama | Isi |
| --- | --- | --- |
| Variable | `DEPLOY_HOST` | Nama host atau alamat server |
| Variable | `DEPLOY_USER` | Pengguna deploy |
| Variable | `DEPLOY_PATH` | Opsional, bawaan `/srv/lembar-cms`. Harus jalur lengkap, tanpa `~`. |
| Variable | `DEPLOY_SSH_PORT` | Opsional, bawaan `22` |
| Variable | `BIND_ADDRESS`, `HTTP_PORT` | Opsional, bawaan `127.0.0.1` dan `8082` |
| Secret | `DEPLOY_SSH_KEY` | Private key khusus deploy |
| Secret | `DEPLOY_KNOWN_HOSTS` | Baris `known_hosts` server yang sidik jarinya sudah diperiksa |

Isi `DEPLOY_HOST` paling akhir karena variabel itu mengaktifkan job Deploy. Untuk meminta persetujuan sebelum setiap deploy, tambahkan reviewer pada environment `production`.

## Yang terjadi saat deploy

`deploy/deploy.sh` mengunduh image berdasarkan digest, membuat cadangan, lalu menjalankan image baru dan menunggu pemeriksaan kesehatannya. Jika gagal, image sebelumnya dijalankan kembali dan job berstatus gagal. Ada jeda singkat saat container diganti.

## Cadangan

Setiap deploy menyimpan hasil `pg_dump` di direktori `backups/` di sebelah `deploy.sh`, dan sepuluh berkas terbaru dipertahankan. Buat cadangan manual dengan perintah berikut. Salin berkasnya ke luar server secara berkala, karena cadangan di server yang sama ikut hilang jika servernya rusak.

```sh
bash /srv/lembar-cms/backup.sh
```

Untuk memulihkan, jalankan perintah ini dari direktori deploy. Seluruh isi basis data diganti dengan isi cadangan.

```sh
alias lembar='docker compose --env-file db.env --env-file current.env'
lembar stop cms
lembar exec -T db pg_restore -U cms -d cms --clean --if-exists --single-transaction < backups/NAMA.dump
lembar start cms
```

Jika volume hilang, deploy sengaja berhenti agar CMS tidak diam-diam mulai dengan basis data kosong. Buat volumenya, jalankan basis datanya, lalu pulihkan cadangan.

```sh
docker volume create lembar-cms-db
lembar up -d --wait
```

Pembaruan minor PostgreSQL cukup dengan mengganti image di `compose.yaml`. Versi mayor baru tidak dapat membaca volume lama. Pindahkan datanya dengan cadangan dan pemulihan.

## Hubungkan portofolio

Isi `CMS_ORIGIN` pada deployment portofolio dengan origin HTTPS layanan ini, misalnya `https://cms.contoh.id`. Portofolio meneruskan `/api/articles` ke alamat tersebut.
