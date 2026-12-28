# Layanan CMS

Jalankan perintah berikut dari direktori `backend/` dengan Go 1.25 atau lebih baru. Artikel tersimpan di PostgreSQL 18. Driver pgx dapat dibangun dengan `CGO_ENABLED=0`.

## Siapkan basis data

`compose.dev.yaml` menjalankan PostgreSQL untuk pengembangan di `127.0.0.1:5433`. Sandinya hanya untuk komputer lokal.

```powershell
docker compose -f ../compose.dev.yaml up -d --wait
$env:CMS_DATABASE_URL = 'postgres://cms:cms@127.0.0.1:5433/cms'
```

Layanan membuat tabel yang belum ada saat dijalankan.

## Siapkan pemilik pertama

Contoh ini meminta sandi dengan masukan tersembunyi dan menghapus variabel sandi sesudah perintah selesai.

```powershell
$sandi = Read-Host 'Sandi pemilik' -AsSecureString
try {
    $env:CMS_OWNER_PASSWORD = [System.Net.NetworkCredential]::new('', $sandi).Password
    go run . init-owner
} finally {
    Remove-Item Env:CMS_OWNER_PASSWORD -ErrorAction SilentlyContinue
    $sandi.Dispose()
}
```

`init-owner` membuat satu pemilik dengan ID 1. Gunakan sandi sepanjang 1–72 byte UTF-8. PostgreSQL menyimpan hash bcrypt. Menjalankan inisialisasi lagi menghasilkan kesalahan dan mempertahankan sandi semula. Sebelum pemilik dibuat, layanan tetap berjalan tetapi semua percobaan masuk ditolak.

## Jalankan dan bangun

```powershell
go run .
```

Layanan mendengarkan di `127.0.0.1:8080`. Periksa layanan dengan `curl.exe http://127.0.0.1:8080/api/articles`. Basis data baru mengembalikan `[]`. Untuk membangun dan menjalankan biner di Windows, gunakan perintah berikut.

```powershell
go build -o cms.exe .
.\cms.exe
```

| Variabel | Nilai bawaan | Kegunaan |
|---|---|---|
| `CMS_DATABASE_URL` | — | URL PostgreSQL. Jika kosong, layanan membaca `PGHOST`, `PGUSER`, `PGPASSWORD`, dan `PGDATABASE`. |
| `CMS_ADDR` | `127.0.0.1:8080` | Alamat dan port untuk HTTP. |
| `CMS_COOKIE_SECURE` | `false` | Setel ke `true` saat proxy melayani panel melalui HTTPS agar peramban hanya mengirim cookie melalui HTTPS. |
| `CMS_PANEL_DIR` | — | Direktori hasil build panel. Jika diisi, layanan juga menyajikan panel di `/`. |
| `CMS_OWNER_PASSWORD` | — | Sandi khusus perintah `init-owner`. |

`GET /healthz` memeriksa layanan dan basis data. Panduan container, cadangan, dan CI/CD ada di [docs/DEPLOYMENT.md](../docs/DEPLOYMENT.md).

Jalankan satu instans layanan karena sesi pemilik tersimpan di memorinya. Arahkan proxy `/api` pada origin panel Vue ke layanan ini. Cookie sesi berlaku selama 12 jam dengan atribut `HttpOnly`, `SameSite=Strict`, dan path `/api/owner`. Keluar mencabut sesi tersebut. Restart layanan mengakhiri semua sesi. Pemilik dapat masuk kembali dan membuka artikel yang sudah tersimpan.

## Kontrak HTTP

Kirim badan permintaan sebagai `application/json`. ID artikel adalah bilangan bulat. Semua respons menggunakan `Cache-Control: no-store`.

| Rute | Masukan | Respons sukses |
|---|---|---|
| `POST /api/owner/session` | `{"password":"…"}` | `204` dengan cookie sesi |
| `DELETE /api/owner/session` | Cookie sesi | `204` dan cookie kedaluwarsa |
| `GET /api/owner/articles` | Cookie sesi | `200`, array semua artikel dengan `status` dan detail portofolio |
| `GET /api/owner/articles/{id}` | Cookie sesi | `200`, isi yang sama ditambah `body_md` |
| `POST /api/owner/articles` | Cookie sesi, `title`, `body_md`, `status` opsional | `201`, detail tersimpan dan header `Location`. Status awal `draft`. |
| `PUT /api/owner/articles/{id}` | Cookie sesi, `title`, `body_md`, `status` opsional | `200`, detail dengan ID semula. Menghilangkan properti `status` mempertahankan status tersimpan. |
| `DELETE /api/owner/articles/{id}` | Cookie sesi | `204`. Artikel dan sampulnya terhapus permanen. ID tidak dipakai lagi. |
| `GET /api/articles` | — | `200`, array artikel `publish`, dengan tanggal terbit terbaru lebih dulu |
| `GET /api/articles/{id atau slug}` | — | `200`, objek yang sama ditambah `body_md` |

Contoh isi daftar publik:

```json
[{"id":1,"slug":"belajar-go","title":"Belajar Go","summary":"Catatan singkat.","tags":["Go"],
  "cover":"/api/articles/1/cover","published_at":"2026-06-10","updated_at":"2026-06-10T03:00:00Z","reading_minutes":4}]
```

`cover` dan `published_at` tidak disertakan jika kosong. URL sampul relatif terhadap origin layanan ini.

`POST` dan `PUT` juga menerima `slug`, `summary`, `tags` (array), dan `published_at` (`YYYY-MM-DD`). Properti yang dihilangkan mempertahankan nilai tersimpan. Slug kosong dibuat dari judul dan diberi akhiran angka jika sudah dipakai. Slug pilihan pemilik yang sudah dipakai menghasilkan `422`. Tanggal terbit diisi otomatis saat artikel pertama kali terbit. Badan permintaan dibatasi hingga 32 MiB dan menghasilkan `413` jika melebihinya.

## Membaca dari situs portofolio

Rute publik mengirim `Access-Control-Allow-Origin: *`, sehingga situs statis dapat membacanya dari peramban. Rute pemilik tidak mengirim header ini.

```js
const cms = 'https://cms.contoh.id'
const articles = await fetch(cms + '/api/articles').then(response => response.json())
const article = await fetch(cms + '/api/articles/' + slug).then(response => response.json())
```

`body_md` adalah Markdown dan dapat memuat gambar data URL. Situs perlu merendernya dengan HTML mentah dinonaktifkan.

## Akses AI

`/mcp` adalah server MCP (Streamable HTTP) untuk asisten AI. Setiap permintaan memerlukan `Authorization: Bearer TOKEN`. Pemilik membuat dan mencabut token di halaman **Akses AI**. Basis data hanya menyimpan hash SHA-256, sehingga token tampil sekali saat dibuat.

| Rute pemilik | Masukan | Respons sukses |
|---|---|---|
| `GET /api/owner/tokens` | Cookie sesi | `200`, array token aktif tanpa rahasianya |
| `POST /api/owner/tokens` | Cookie sesi, `name` (1–60 karakter) | `201`, dengan `token` yang hanya dikirim sekali |
| `DELETE /api/owner/tokens/{id}` | Cookie sesi | `204`. Akses berhenti seketika. |

| Alat MCP | Kegunaan |
|---|---|
| `list_articles` | Daftar semua artikel dan draf |
| `read_article` | Satu artikel beserta isinya. Gambar tertanam diganti dengan `(gambar-tersimpan:N)`. |
| `create_draft` | Artikel baru, selalu berstatus `draft` |
| `update_draft` | Mengubah draf yang dibuat dengan token yang sama. `updated_at` dari pembacaan terakhir wajib dikirim agar suntingan pemilik tidak tertimpa. |

Tidak ada alat untuk menerbitkan, menarik, atau menghapus. Panduan menulis untuk AI ada di `writingGuide` pada `mcp.go`. Rute pemilik menyertakan `author`, yaitu nama token pembuat artikel. Rute publik tidak mengirimnya.

## Batas percobaan masuk

Lima kegagalan dari satu alamat dalam 15 menit menghasilkan `429` dengan `Retry-After`. Batas untuk semua alamat adalah 50 kegagalan. Sesi yang sudah terbuka tidak terpengaruh. Alamat klien diambil dari entri terakhir `X-Forwarded-For`, dan hanya jika permintaan datang dari alamat privat seperti reverse proxy di server yang sama.

## Migrasi

`schema.sql` membuat tabel yang belum ada dan menambahkan kolom baru dengan `ADD COLUMN IF NOT EXISTS`. Perubahan lain pada tabel yang sudah ada memerlukan langkah migrasi tersendiri. Versi awal memakai SQLite. Berkas `backend/data/cms.sqlite` dari versi itu tidak dibaca lagi dan tidak dipindahkan otomatis.

## Penyimpanan

Judul disimpan setelah spasi tepinya dipangkas. Markdown tersimpan persis seperti teks yang dikirim, termasuk spasi tepi, indentasi, dan akhir baris. Setiap artikel dapat berstatus `draft` atau `publish`. Status baru, sampul, dan revisi berlaku bersama setelah commit PostgreSQL berhasil. Penyimpanan berjalan satu per satu agar slug tetap unik, sedangkan pembacaan tidak menunggu. Teks yang memuat karakter NUL ditolak dengan `422`.

Saat membuat atau menyunting artikel, `cover` menerima data URL JPG, PNG, atau WebP dengan data gambar hingga 2 MiB. Hilangkan kolom untuk mempertahankan sampul dan kirim string kosong untuk menghapusnya. PostgreSQL menyimpan satu berkas biner per sampul. Daftar dan detail pemilik menyertakan URL `/api/owner/articles/{id}/cover` jika ada sampul. Detail publik menyertakan `/api/articles/{id}/cover` hanya saat artikel terbit. Setelah penarikan, berkas publik mengembalikan 404.

Validasi mengembalikan `422` dengan nama kolom yang perlu diperbaiki, misalnya `{"error":"Periksa kolom artikel.","fields":{"body_md":"Isi artikel wajib diisi."}}`. Sesi tidak sah menghasilkan `401`. Detail publik untuk artikel draf dan ID yang tidak ada sama-sama mengembalikan `404` dengan badan identik.

## Uji

```powershell
$env:CMS_TEST_DATABASE_URL = 'postgres://cms:cms@127.0.0.1:5433/cms'
go test -v -count=1 ./...
go vet ./...
```

Setiap uji membuat skema PostgreSQL sendiri dan menghapusnya setelah selesai, sehingga artikel di basis data pengembangan tidak tersentuh. Pengujian mencakup pembukaan ulang koneksi, constraint skema, penyimpanan bersamaan, penolakan sesi tidak sah, validasi artikel, dan visibilitas dari dua klien HTTP. Uji penarikan memicu kegagalan **saat commit** dengan foreign key tertunda pada skema uji, lalu membandingkan ketiga nilai artikel sebelum dan sesudah percobaan ulang.
