# Layanan CMS

Jalankan perintah berikut dari direktori `backend/` dengan Go 1.25 atau lebih baru. Driver SQLite disertakan dalam modul Go dan dapat dibangun dengan `CGO_ENABLED=0`.

## Siapkan pemilik pertama

Pilih lokasi berkas SQLite pada volume persisten. Contoh PowerShell ini memakai berkas di direktori kerja, meminta sandi dengan masukan tersembunyi, dan menghapus variabel sandi sesudah perintah selesai.

```powershell
$env:CMS_DB_PATH = Join-Path (Get-Location) 'data/cms.sqlite'
$sandi = Read-Host 'Sandi pemilik' -AsSecureString
try {
    $env:CMS_OWNER_PASSWORD = [System.Net.NetworkCredential]::new('', $sandi).Password
    go run . init-owner
} finally {
    Remove-Item Env:CMS_OWNER_PASSWORD -ErrorAction SilentlyContinue
    $sandi.Dispose()
}
```

`init-owner` membuat direktori, skema, dan satu pemilik dengan ID 1. Gunakan sandi sepanjang 1–72 byte UTF-8. SQLite menyimpan hash bcrypt. Menjalankan inisialisasi lagi pada basis data yang sudah memiliki pemilik menghasilkan kesalahan dan mempertahankan kredensial semula.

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
| `CMS_DB_PATH` | `data/cms.sqlite` | Jalur relatif terhadap direktori kerja atau jalur absolut. Gunakan lokasi yang sama saat inisialisasi dan setiap kali menjalankan layanan. |
| `CMS_ADDR` | `127.0.0.1:8080` | Alamat dan port untuk HTTP. |
| `CMS_COOKIE_SECURE` | `false` | Setel ke `true` saat proxy melayani panel melalui HTTPS agar peramban hanya mengirim cookie melalui HTTPS. |
| `CMS_OWNER_PASSWORD` | — | Sandi khusus perintah `init-owner`. |

Jalankan satu instans layanan per berkas SQLite. Arahkan proxy `/api` pada origin panel Vue ke layanan ini. Cookie sesi berlaku selama 12 jam dengan atribut `HttpOnly`, `SameSite=Strict`, dan path `/api/owner`. Keluar mencabut sesi tersebut. Restart layanan mengakhiri semua sesi. Pemilik dapat masuk kembali dan membuka artikel yang sudah tersimpan.

## Kontrak HTTP

Kirim badan permintaan sebagai `application/json`. ID artikel adalah bilangan bulat. Semua respons menggunakan `Cache-Control: no-store`.

| Rute | Masukan | Respons sukses |
|---|---|---|
| `POST /api/owner/session` | `{"password":"…"}` | `204` dengan cookie sesi |
| `DELETE /api/owner/session` | Cookie sesi | `204` dan cookie kedaluwarsa |
| `GET /api/owner/articles` | Cookie sesi | `200`, array berisi `id`, `title`, `status` untuk semua artikel |
| `GET /api/owner/articles/{id}` | Cookie sesi | `200`, objek berisi `id`, `title`, `body_md`, `status` |
| `POST /api/owner/articles` | Cookie sesi, `title`, `body_md`, `status` opsional | `201`, detail tersimpan dan header `Location`. Status awal `draft`. |
| `PUT /api/owner/articles/{id}` | Cookie sesi, `title`, `body_md`, `status` opsional | `200`, detail dengan ID semula. Menghilangkan properti `status` mempertahankan status tersimpan. |
| `GET /api/articles` | — | `200`, array berisi `id`, `title` untuk artikel `publish` |
| `GET /api/articles/{id}` | — | `200`, objek berisi `id`, `title`, `body_md` |

Judul disimpan setelah spasi tepinya dipangkas. Markdown tersimpan persis seperti teks yang dikirim, termasuk spasi tepi, indentasi, dan akhir baris. Setiap artikel dapat berstatus `draft` atau `publish`. Status baru, sampul, dan revisi berlaku bersama setelah commit SQLite berhasil.

Saat membuat atau menyunting artikel, `cover` menerima data URL JPG, PNG, atau WebP dengan data gambar hingga 2 MiB. Hilangkan kolom untuk mempertahankan sampul dan kirim string kosong untuk menghapusnya. SQLite menyimpan satu berkas biner per sampul. Daftar dan detail pemilik menyertakan URL `/api/owner/articles/{id}/cover` jika ada sampul. Detail publik menyertakan `/api/articles/{id}/cover` hanya saat artikel terbit. Setelah penarikan, berkas publik mengembalikan 404.

Validasi mengembalikan `422` dengan nama kolom yang perlu diperbaiki, misalnya `{"error":"Periksa kolom artikel.","fields":{"body_md":"Isi artikel wajib diisi."}}`. Sesi tidak sah menghasilkan `401`. Detail publik untuk artikel draf dan ID yang tidak ada sama-sama mengembalikan `404` dengan badan identik.

## Uji

```powershell
go test -v -count=1 ./...
go vet ./...
```

Setiap uji membuat basis data SQLite sendiri melalui `t.TempDir()`. Pengujian mencakup pembukaan ulang berkas, constraint skema pada koneksi berbeda, penolakan sesi tidak sah, validasi artikel, dan visibilitas dari dua klien HTTP. Uji penarikan memicu kegagalan **saat commit** dengan foreign key tertunda pada basis data uji, lalu membandingkan ketiga nilai artikel sebelum dan sesudah percobaan ulang.
